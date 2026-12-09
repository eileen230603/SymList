package api

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"symphony-worklist/backend/db"
)

const (
	worklistKeyEnv = "SYMLIST_WORKLIST_API_KEY"
	ordersKeyEnv   = "SYMLIST_API_KEY"
	worklistScope  = "worklist"
	ordersScope    = "orders"
)

type apiKeyStatus struct {
	Integration string `json:"integration"`
	Environment string `json:"environment"`
	Permission  string `json:"permission"`
	Endpoint    string `json:"endpoint"`
	Configured  bool   `json:"configured"`
}

func (s *Server) listIntegrationKeys(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	keys, err := s.Store.ListIntegrationKeys(r.Context())
	if err != nil {
		writeKeyError(w, http.StatusInternalServerError, "No se pudieron consultar las claves.")
		return
	}
	writeJSON(w, http.StatusOK, keys)
}

func (s *Server) createIntegrationKey(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var input struct {
		Name  string `json:"name"`
		Scope string `json:"scope"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		writeKeyError(w, http.StatusBadRequest, "Solicitud inválida.")
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if utf8.RuneCountInString(input.Name) > 80 || (input.Scope != worklistScope && input.Scope != ordersScope) {
		writeKeyError(w, http.StatusBadRequest, "Usa un nombre de hasta 80 caracteres y un permiso válido.")
		return
	}
	if input.Name == "" {
		input.Name = "Worklist"
		if input.Scope == ordersScope {
			input.Name = "Órdenes"
		}
	}
	var randomBytes [32]byte
	rand.Read(randomBytes[:])
	secret := base64.RawURLEncoding.EncodeToString(randomBytes[:])
	digest := sha256.Sum256([]byte(secret))
	key := db.IntegrationKey{
		Name: input.Name, Scope: input.Scope, Prefix: secret[:8],
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.Store.CreateIntegrationKey(r.Context(), &key, digest[:]); err != nil {
		writeKeyError(w, http.StatusInternalServerError, "No se pudo generar la clave.")
		return
	}
	writeJSON(w, http.StatusCreated, struct {
		db.IntegrationKey
		Secret string `json:"secret"`
	}{key, secret})
}

func (s *Server) deleteIntegrationKey(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeKeyError(w, http.StatusBadRequest, "Identificador inválido.")
		return
	}
	deleted, err := s.Store.DeleteIntegrationKey(r.Context(), id)
	if err != nil {
		writeKeyError(w, http.StatusInternalServerError, "No se pudo eliminar la clave.")
		return
	}
	if !deleted {
		writeKeyError(w, http.StatusNotFound, "La clave ya no existe.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeKeyError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func (s *Server) integrationKeyStatus(r *http.Request, scope, environment string) int {
	legacy := os.Getenv(environment)
	if legacy != "" && matchesAPIKey(legacy, r) {
		return http.StatusOK
	}
	digest := sha256.Sum256([]byte(r.Header.Get("X-API-Key")))
	configured, matches, err := s.Store.CheckIntegrationKey(r.Context(), scope, digest[:])
	switch {
	case err != nil:
		return http.StatusInternalServerError
	case matches:
		return http.StatusOK
	case configured || legacy != "":
		return http.StatusUnauthorized
	default:
		return http.StatusServiceUnavailable
	}
}

func handleAPIKeyStatus(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, []apiKeyStatus{
		{"Worklist", worklistKeyEnv, "Consultar estudios programados", "GET /api/worklist", os.Getenv(worklistKeyEnv) != ""},
		{"Órdenes", ordersKeyEnv, "Registrar órdenes", "POST /api/orders", os.Getenv(ordersKeyEnv) != ""},
	})
}
