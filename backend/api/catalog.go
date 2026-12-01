package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"symphony-worklist/backend/db"
	"symphony-worklist/backend/models"
)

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
