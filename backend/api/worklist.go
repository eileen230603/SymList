package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"os"

	"symphony-worklist/backend/models"
)

func matchesAPIKey(key string, r *http.Request) bool {
	expected := sha256.Sum256([]byte(key))
	actual := sha256.Sum256([]byte(r.Header.Get("X-API-Key")))
	return subtle.ConstantTimeCompare(expected[:], actual[:]) == 1
}

func (s *Server) handleWorklist(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	key := os.Getenv("SYMLIST_WORKLIST_API_KEY")
	if key == "" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "worklist integration unavailable"})
		return
	}
	if !matchesAPIKey(key, r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid API key"})
		return
	}
	procedures, err := s.Store.ListProcedures()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load worklist"})
		return
	}
	if procedures == nil {
		procedures = []models.Procedure{}
	}
	writeJSON(w, http.StatusOK, procedures)
}
