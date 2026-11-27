package api

import (
	"database/sql"
	"errors"
	"io/fs"
	"net/http"
	"strconv"
	"strings"

	"symphony-worklist/backend/mwl"
)

func (s *Server) handleDICOMInspection(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeOrderError(w, http.StatusBadRequest, "ID de procedimiento inválido", "")
		return
	}
	s.mwlMu.RLock()
	defer s.mwlMu.RUnlock()
	procedure, err := s.Store.GetProcedure(id)
	if errors.Is(err, sql.ErrNoRows) {
		writeOrderError(w, http.StatusNotFound, "No se encontró el procedimiento", "")
		return
	}
	if err != nil {
		writeOrderError(w, http.StatusInternalServerError, "No se pudo leer el procedimiento", "")
		return
	}
	config, err := s.Store.GetConfig()
	if err != nil {
		writeOrderError(w, http.StatusInternalServerError, "No se pudo leer la configuración DICOM", "")
		return
	}
	result, err := mwl.InspectProcedure(s.MWLDir, config.AETitle, procedure.AccessionNumber)
	if errors.Is(err, fs.ErrNotExist) {
		writeOrderError(w, http.StatusNotFound, "El archivo Worklist aún no está disponible", "")
		return
	}
	if err != nil {
		writeOrderError(w, http.StatusInternalServerError, "No se pudo leer el archivo Worklist", "")
		return
	}
	if accession := result.Text("accessionNumber"); accession != "" && accession != strings.TrimSpace(procedure.AccessionNumber) {
		writeOrderError(w, http.StatusConflict, "El archivo Worklist corresponde a otro Accession Number", "accessionNumber")
		return
	}
	if uid := result.Text("studyInstanceUID"); uid != "" && uid != strings.TrimSpace(procedure.StudyInstanceUID) {
		writeOrderError(w, http.StatusConflict, "El UID del estudio en el archivo Worklist no coincide con el procedimiento", "studyInstanceUID")
		return
	}
	writeJSON(w, http.StatusOK, result)
}
