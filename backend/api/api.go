package api

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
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
}

func New(store *db.Store, mwlDir string, mwlServer *mwl.Server) *Server {
	return &Server{Store: store, MWLDir: mwlDir, MWLServer: mwlServer}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/procedures", s.handleProcedures)
	mux.HandleFunc("/api/orders", s.handleOrders)
	mux.HandleFunc("/api/procedures/", s.handleProcedureByID)
	mux.HandleFunc("/api/studies", s.handleStudies)
	mux.HandleFunc("/api/studies/", s.handleStudyByID)
	mux.HandleFunc("/api/projections", s.handleProjections)
mux.HandleFunc("/api/projections/", s.handleProjectionByID)
	mux.HandleFunc("/api/sync", s.handleSync)
	mux.HandleFunc("/api/config", s.handleConfig)
	mux.HandleFunc("/api/mwl/status", s.handleMWLStatus)
	return withCORS(mux)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-API-Key")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) refreshMWLFiles() error {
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
			writeJSON(w, 400, map[string]string{"error": "invalid json"})
			return
		}
		if err := db.Validate(p); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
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
			writeJSON(w, 400, map[string]string{"error": "invalid json"})
			return
		}
		p.ID = id
		if err := db.Validate(p); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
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
func (s *Server) handleStudies(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		studies, err := s.Store.ListStudies()
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, studies)
	case http.MethodPost:
		var item models.StudyCatalog
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid json"})
			return
		}
		if err := db.ValidateStudy(item); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		if err := s.Store.CreateStudy(&item); err != nil {
			if db.IsUniqueErr(err) {
				writeJSON(w, 409, map[string]string{"error": "duplicate study code"})
				return
			}
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 201, item)
	default:
		w.WriteHeader(405)
	}
}

func (s *Server) handleStudyByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/studies/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid id"})
		return
	}
	switch r.Method {
	case http.MethodPut:
		var item models.StudyCatalog
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid json"})
			return
		}
		item.ID = id
		if err := db.ValidateStudy(item); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		if err := s.Store.UpdateStudy(&item); err != nil {
			if err == sql.ErrNoRows {
				writeJSON(w, 404, map[string]string{"error": "study not found"})
				return
			}
			if db.IsUniqueErr(err) {
				writeJSON(w, 409, map[string]string{"error": "duplicate study code"})
				return
			}
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, item)
	case http.MethodDelete:
		if err := s.Store.DeleteStudy(id); err != nil {
			if err == sql.ErrNoRows {
				writeJSON(w, 404, map[string]string{"error": "study not found"})
				return
			}
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		w.WriteHeader(204)
	default:
		w.WriteHeader(405)
	}
}
func (s *Server) handleProjections(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := s.Store.ListProjections()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, items)

	case http.MethodPost:
		var proj models.Projection
		if err := json.NewDecoder(r.Body).Decode(&proj); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}
		if err := db.ValidateProjection(proj); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if err := s.Store.CreateProjection(&proj); err != nil {
			if db.IsUniqueErr(err) {
				writeJSON(w, http.StatusConflict, map[string]string{"error": "projection already exists"})
				return
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, proj)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleProjectionByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/projections/")
	id, err := strconv.ParseInt(strings.TrimSpace(idStr), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid projection id"})
		return
	}

	switch r.Method {
	case http.MethodPut:
		var proj models.Projection
		if err := json.NewDecoder(r.Body).Decode(&proj); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}
		proj.ID = id
		if err := db.ValidateProjection(proj); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if err := s.Store.UpdateProjection(proj); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, proj)

	case http.MethodDelete:
		if err := s.Store.DeleteProjection(id); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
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
	var procs []models.Procedure
	if cfg.UseSimulated || strings.TrimSpace(cfg.EMRURL) == "" {
		procs = emr.SimulatedProcedures()
	} else {
		procs, err = emr.Fetch(cfg.EMRURL)
		if err != nil {
			writeJSON(w, 502, map[string]string{"error": err.Error()})
			return
		}
	}
	count := 0
	for _, p := range procs {
		if p.AccessionNumber == "" || p.PatientID == "" || p.PatientName == "" {
			continue
		}
		if _, err := s.Store.UpsertByAccession(p); err == nil {
			count++
		}
	}
	if err := s.refreshMWLFiles(); err != nil {
		log.Printf("refresh mwl after sync: %v", err)
	}
	writeJSON(w, 200, map[string]interface{}{"synced": count, "sourceSimulated": cfg.UseSimulated || strings.TrimSpace(cfg.EMRURL) == ""})
}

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
		old, _ := s.Store.GetConfig()
		if err := s.Store.SaveConfig(cfg); err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		saved, _ := s.Store.GetConfig()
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
