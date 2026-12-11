package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"symphony-worklist/backend/db"
	"symphony-worklist/backend/emr"
	"symphony-worklist/backend/models"
	"symphony-worklist/backend/mwl"
)

type Server struct {
	Store     *db.Store
	MWLDir    string
	MWLServer *mwl.Server
	ordersMu  sync.Mutex
	mwlMu     sync.RWMutex
}

func New(store *db.Store, mwlDir string, mwlServer *mwl.Server) *Server {
	return &Server{Store: store, MWLDir: mwlDir, MWLServer: mwlServer}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/procedures", s.handleProcedures)
	mux.HandleFunc("/api/orders", s.handleOrders)
	mux.HandleFunc("GET /api/worklist", s.handleWorklist)
	mux.HandleFunc("GET /api/api-keys", handleAPIKeyStatus)
	mux.HandleFunc("GET /api/api-keys/managed", s.listIntegrationKeys)
	mux.HandleFunc("POST /api/api-keys/managed", s.createIntegrationKey)
	mux.HandleFunc("DELETE /api/api-keys/managed/{id}", s.deleteIntegrationKey)
	mux.HandleFunc("GET /api/dicom/tags", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, models.DICOMTags)
	})
	mux.HandleFunc("/api/procedures/", s.handleProcedureByID)
	mux.HandleFunc("GET /api/procedures/{id}/dicom", s.handleDICOMInspection)
	mux.HandleFunc("/api/studies", s.handleStudies)
	mux.HandleFunc("/api/studies/", s.handleStudyByID)
	mux.HandleFunc("/api/projections", s.handleProjections)
	mux.HandleFunc("/api/projections/", s.handleProjectionByID)
	mux.HandleFunc("/api/sync", s.handleSync)
	mux.HandleFunc("/api/config", s.handleConfig)
	mux.HandleFunc("/api/mwl/status", s.handleMWLStatus)
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) refreshMWLFiles() error {
	s.mwlMu.Lock()
	defer s.mwlMu.Unlock()
	procs, err := s.Store.ListProcedures()
	if err != nil {
		return err
	}
	cfg, err := s.Store.GetConfig()
	if err != nil {
		return err
	}
	return mwl.GenerateAll(s.MWLDir, cfg.AETitle, procs)
}

func (s *Server) handleProcedures(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		procs, err := s.Store.ListProcedures()
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, procs)
	case http.MethodPost:
		var p models.Procedure
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeProcedureJSONError(w, err)
			return
		}
		if err := db.Validate(p, true); err != nil {
			writeProcedureValidationError(w, err)
			return
		}
		if err := s.Store.CreateProcedure(&p); err != nil {
			if db.IsUniqueErr(err) {
				writeJSON(w, 409, map[string]string{"error": "duplicate accessionNumber"})
				return
			}
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		_ = s.refreshMWLFiles()
		writeJSON(w, 201, p)
	default:
		w.WriteHeader(405)
	}
}

func (s *Server) handleProcedureByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/procedures/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid id"})
		return
	}
	switch r.Method {
	case http.MethodPut:
		var p models.Procedure
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeProcedureJSONError(w, err)
			return
		}
		p.ID = id
		if err := db.Validate(p, false); err != nil {
			writeProcedureValidationError(w, err)
			return
		}
		if err := s.Store.UpdateProcedure(&p); err != nil {
			if db.IsUniqueErr(err) {
				writeJSON(w, 409, map[string]string{"error": "duplicate accessionNumber"})
				return
			}
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		_ = s.refreshMWLFiles()
		writeJSON(w, 200, p)
	case http.MethodDelete:
		// need accession to remove file; fetch first
		existing, _ := s.Store.GetProcedure(id)
		if err := s.Store.DeleteProcedure(id); err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		if existing != nil {
			mwl.RemoveProcedure(s.MWLDir, existing.AccessionNumber)
		}
		_ = s.refreshMWLFiles()
		w.WriteHeader(204)
	default:
		w.WriteHeader(405)
	}
}

func writeProcedureValidationError(w http.ResponseWriter, err error) {
	if invalid, ok := err.(*models.FieldError); ok {
		writeOrderError(w, http.StatusBadRequest, invalid.Message, invalid.Field)
		return
	}
	writeOrderError(w, http.StatusBadRequest, err.Error(), "")
}

func writeProcedureJSONError(w http.ResponseWriter, err error) {
	var typeError *json.UnmarshalTypeError
	if errors.As(err, &typeError) && typeError.Field != "" {
		writeOrderError(w, http.StatusBadRequest, "invalid field type", typeError.Field)
		return
	}
	writeOrderError(w, http.StatusBadRequest, "invalid json", "")
}

func (s *Server) handleSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(405)
		return
	}
	cfg, err := s.Store.GetConfig()
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	url := strings.TrimSpace(cfg.EMRURL)
	if url == "" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Configura la URL del EMR/RIS antes de sincronizar"})
		return
	}
	procs, err := emr.Fetch(url)
	if err != nil {
		log.Printf("EMR/RIS sync request failed (%T)", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "No se pudo consultar el EMR/RIS"})
		return
	}
	count := 0
	for _, p := range procs {
		if db.Validate(p, false) != nil {
			continue
		}
		if _, err := s.Store.UpsertByAccession(p); err == nil {
			count++
		}
	}
	if err := s.refreshMWLFiles(); err != nil {
		log.Printf("refresh mwl after sync: %v", err)
	}
	writeJSON(w, 200, map[string]int{"synced": count})
}

var worklistAETitle = regexp.MustCompile(`^[A-Za-z0-9_-]{1,16}$`)

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		cfg, err := s.Store.GetConfig()
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, cfg)
	case http.MethodPut:
		var cfg models.Config
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid json"})
			return
		}
		cfg.EMRURL = strings.TrimSpace(cfg.EMRURL)
		if cfg.EMRURL != "" {
			endpoint, err := url.Parse(cfg.EMRURL)
			if err != nil || endpoint.Hostname() == "" || endpoint.User != nil || (endpoint.Scheme != "http" && endpoint.Scheme != "https") {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Ingresa una URL HTTP o HTTPS del EMR/RIS sin credenciales"})
				return
			}
		}
		if cfg.DICOMPort < 0 || cfg.DICOMPort > 65535 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Puerto DICOM fuera de rango"})
			return
		}
		cfg.AETitle = strings.TrimSpace(cfg.AETitle)
		if cfg.AETitle != "" && !worklistAETitle.MatchString(cfg.AETitle) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "El AE Title admite hasta 16 letras ASCII, dígitos, guiones o guiones bajos"})
			return
		}
		old, err := s.Store.GetConfig()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "No se pudo leer la configuración"})
			return
		}
		if err := s.Store.SaveConfig(cfg); err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		saved, err := s.Store.GetConfig()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "No se pudo leer la configuración guardada"})
			return
		}
		if old.AETitle != saved.AETitle || old.DICOMPort != saved.DICOMPort {
			if err := s.refreshMWLFiles(); err != nil {
				log.Printf("refresh mwl after config change: %v", err)
			}
			if err := s.MWLServer.Restart(saved.AETitle, saved.DICOMPort); err != nil {
				log.Printf("restart wlmscpfs: %v", err)
			}
		}
		writeJSON(w, 200, saved)
	default:
		w.WriteHeader(405)
	}
}

func (s *Server) handleMWLStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(405)
		return
	}
	writeJSON(w, 200, s.MWLServer.Status())
}
