package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"symphony-worklist/backend/db"
	"symphony-worklist/backend/models"
)

type orderInput struct {
	*models.DICOMDetails
	StudyInstanceUID        string          `json:"studyInstanceUID"`
	AccessionNumber         json.RawMessage `json:"accessionNumber"`
	PatientID               string          `json:"patientId"`
	FirstNames              string          `json:"firstNames"`
	LastNames               string          `json:"lastNames"`
	BirthDate               string          `json:"birthDate"`
	Sex                     string          `json:"sex"`
	Modality                string          `json:"modality"`
	ScheduledDate           string          `json:"scheduledDate"`
	ScheduledTime           string          `json:"scheduledTime"`
	ProcedureDescription    string          `json:"procedureDescription"`
	ReferringPhysicianName  string          `json:"referringPhysicianName"`
	ScheduledStationAETitle string          `json:"scheduledStationAETitle"`
}

var accessionCode = regexp.MustCompile(`^[A-Za-z0-9]+$`)

func (in orderInput) procedure() (models.Procedure, *models.FieldError) {
	first, last := strings.TrimSpace(in.FirstNames), strings.TrimSpace(in.LastNames)
	p := models.Procedure{
		DICOMDetails: in.DICOMDetails, StudyInstanceUID: strings.TrimSpace(in.StudyInstanceUID),
		PatientID: strings.TrimSpace(in.PatientID), PatientName: last + "^" + first,
		BirthDate: strings.TrimSpace(in.BirthDate), Sex: strings.ToUpper(strings.TrimSpace(in.Sex)),
		Modality: strings.ToUpper(strings.TrimSpace(in.Modality)), ScheduledDate: strings.TrimSpace(in.ScheduledDate),
		ScheduledTime: strings.TrimSpace(in.ScheduledTime), ProcedureDescription: strings.TrimSpace(in.ProcedureDescription),
		ScheduledStationAETitle: strings.TrimSpace(in.ScheduledStationAETitle),
	}
	if err := models.ValidateValue("patientId", p.PatientID, true); err != nil {
		return p, err
	}
	for _, name := range []struct{ field, value string }{{"firstNames", first}, {"lastNames", last}} {
		if !models.ValidNameComponent(name.value) {
			return p, &models.FieldError{Field: name.field, Message: name.field + " is required and must be a valid PN component"}
		}
	}
	if physician := strings.TrimSpace(in.ReferringPhysicianName); physician != "" {
		p.ReferringPhysicianName = &physician
	}
	return p, models.ValidateDICOM(p, true)
}

func writeOrderError(w http.ResponseWriter, code int, message, field string) {
	response := map[string]string{"status": "failed", "error": message}
	if field != "" {
		response["field"] = field
		if tag, ok := models.TagForField(field); ok {
			response["tag"], response["vr"] = tag.String(), tag.VR
		}
	}
	writeJSON(w, code, response)
}

func (s *Server) handleOrders(w http.ResponseWriter, r *http.Request) {
	fail := func(code int, message, field string) { writeOrderError(w, code, message, field) }
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		fail(http.StatusMethodNotAllowed, "method not allowed", "")
		return
	}
	key := os.Getenv("SYMLIST_API_KEY")
	if key == "" {
		fail(http.StatusServiceUnavailable, "order integration unavailable", "")
		return
	}
	expected := sha256.Sum256([]byte(key))
	actual := sha256.Sum256([]byte(r.Header.Get("X-API-Key")))
	if subtle.ConstantTimeCompare(expected[:], actual[:]) != 1 {
		fail(http.StatusUnauthorized, "invalid API key", "")
		return
	}
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType != "application/json" {
		fail(http.StatusUnsupportedMediaType, "expected application/json", "")
		return
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	decoder.DisallowUnknownFields()
	var in orderInput
	if err := decoder.Decode(&in); err != nil {
		var typeError *json.UnmarshalTypeError
		if errors.As(err, &typeError) {
			fail(http.StatusUnprocessableEntity, "invalid order field type", typeError.Field)
			return
		}
		fail(http.StatusBadRequest, "invalid order JSON", "")
		return
	}
	if decoder.Decode(new(json.RawMessage)) != io.EOF {
		fail(http.StatusBadRequest, "invalid order JSON", "")
		return
	}
	p, validation := in.procedure()
	if validation != nil {
		fail(http.StatusUnprocessableEntity, validation.Message, validation.Field)
		return
	}
	maxAccessionLength := 10
	if configured := os.Getenv("SYMLIST_ACCESSION_MAX_LENGTH"); configured != "" {
		var err error
		maxAccessionLength, err = strconv.Atoi(configured)
		if err != nil || maxAccessionLength < 10 || maxAccessionLength > 16 {
			fail(http.StatusServiceUnavailable, "invalid accession length configuration", "")
			return
		}
	}
	if in.AccessionNumber != nil {
		if err := json.Unmarshal(in.AccessionNumber, &p.AccessionNumber); err != nil ||
			!accessionCode.MatchString(p.AccessionNumber) || len(p.AccessionNumber) > maxAccessionLength {
			fail(http.StatusUnprocessableEntity, "invalid accessionNumber", "accessionNumber")
			return
		}
	}

	s.ordersMu.Lock()
	defer s.ordersMu.Unlock()
	if in.AccessionNumber == nil {
		p.AccessionNumber = strconv.FormatInt(time.Now().Unix(), 10)
		if len(p.AccessionNumber) != 10 || !accessionCode.MatchString(p.AccessionNumber) {
			fail(http.StatusServiceUnavailable, "current Unix timestamp is not 10 digits", "")
			return
		}
	}
	if err := s.Store.CreateProcedure(&p); err != nil {
		if db.IsUniqueErr(err) {
			message := "accessionNumber already exists"
			if in.AccessionNumber == nil {
				w.Header().Set("Retry-After", "1")
				message = "accessionNumber already exists for this second; retry in one second"
			}
			fail(http.StatusConflict, message, "accessionNumber")
			return
		}
		log.Printf("persist received order: %v", err)
		fail(http.StatusInternalServerError, "could not persist order", "")
		return
	}
	if err := s.refreshMWLFiles(); err != nil {
		log.Printf("refresh mwl after receiving order: %v", err)
	}
	writeJSON(w, http.StatusCreated, struct {
		Status          string `json:"status"`
		ID              int64  `json:"id"`
		AccessionNumber string `json:"accessionNumber"`
	}{"success", p.ID, p.AccessionNumber})
}
