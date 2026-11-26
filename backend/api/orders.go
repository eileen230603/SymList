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
	"unicode"
	"unicode/utf8"

	"symphony-worklist/backend/db"
	"symphony-worklist/backend/models"
)

type orderInput struct {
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
	ScheduledStationAETitle string          `json:"scheduledStationAETitle"`
}

var modalityCode = regexp.MustCompile(`^[A-Z0-9_]{1,16}$`)
var accessionCode = regexp.MustCompile(`^[A-Za-z0-9]+$`)

type orderFieldError struct {
	field   string
	message string
}

func validText(value string, max int, delimiters string) bool {
	return value != "" && utf8.RuneCountInString(value) <= max &&
		!strings.ContainsAny(value, delimiters) && strings.IndexFunc(value, unicode.IsControl) == -1
}

func (in orderInput) procedure() (models.Procedure, *orderFieldError) {
	first, last := strings.TrimSpace(in.FirstNames), strings.TrimSpace(in.LastNames)
	name := last + "^" + first
	p := models.Procedure{
		PatientID: strings.TrimSpace(in.PatientID), PatientName: name,
		BirthDate: strings.TrimSpace(in.BirthDate), Sex: strings.ToUpper(strings.TrimSpace(in.Sex)),
		Modality: strings.ToUpper(strings.TrimSpace(in.Modality)), ScheduledDate: strings.TrimSpace(in.ScheduledDate),
		ScheduledTime: strings.TrimSpace(in.ScheduledTime), ProcedureDescription: strings.TrimSpace(in.ProcedureDescription),
		ScheduledStationAETitle: strings.TrimSpace(in.ScheduledStationAETitle),
	}
	if !validText(p.PatientID, 64, `\`) {
		return p, &orderFieldError{"patientId", "patientId is required and must be valid DICOM text of at most 64 characters"}
	}
	if !validText(first, 64, `^=\`) {
		return p, &orderFieldError{"firstNames", "firstNames is required and must not contain DICOM delimiters"}
	}
	if !validText(last, 64, `^=\`) {
		return p, &orderFieldError{"lastNames", "lastNames is required and must not contain DICOM delimiters"}
	}
	if utf8.RuneCountInString(name) > 64 {
		return p, &orderFieldError{"firstNames", "combined lastNames and firstNames must fit in 64 DICOM characters"}
	}
	if !modalityCode.MatchString(p.Modality) {
		return p, &orderFieldError{"modality", "invalid modality"}
	}
	for _, date := range []struct{ field, value string }{{"scheduledDate", p.ScheduledDate}, {"birthDate", p.BirthDate}} {
		if date.field == "birthDate" && date.value == "" {
			continue
		}
		if parsed, err := time.Parse("20060102", date.value); err != nil || parsed.Year() == 0 {
			return p, &orderFieldError{date.field, date.field + " must be a valid YYYYMMDD date"}
		}
	}
	if p.BirthDate != "" && p.BirthDate > p.ScheduledDate {
		return p, &orderFieldError{"birthDate", "birthDate must not be after scheduledDate"}
	}
	if _, err := time.Parse("150405", p.ScheduledTime); err != nil || len(p.ScheduledTime) != 6 {
		return p, &orderFieldError{"scheduledTime", "scheduledTime must be a valid HHMMSS time"}
	}
	if p.Sex != "" && p.Sex != "F" && p.Sex != "M" && p.Sex != "O" {
		return p, &orderFieldError{"sex", "sex must be F, M or O"}
	}
	if !validText(p.ProcedureDescription, 64, `\`) {
		return p, &orderFieldError{"procedureDescription", "invalid procedureDescription"}
	}
	aet := p.ScheduledStationAETitle
	if !validText(aet, 16, `\`) || strings.IndexFunc(aet, func(r rune) bool { return r < ' ' || r > '~' }) != -1 {
		return p, &orderFieldError{"scheduledStationAETitle", "invalid scheduledStationAETitle"}
	}
	return p, nil
}

func (s *Server) handleOrders(w http.ResponseWriter, r *http.Request) {
	fail := func(code int, message, field string) {
		response := map[string]string{"status": "failed", "error": message}
		if field != "" {
			response["field"] = field
		}
		writeJSON(w, code, response)
	}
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
		fail(http.StatusUnprocessableEntity, validation.message, validation.field)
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
	if err := db.Validate(p); err != nil {
		fail(http.StatusUnprocessableEntity, err.Error(), "")
		return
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
