package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/metadata"
	"github.com/TheGuyDangerous/Syncy/engine/internal/versioning"
)

func (s *Server) handleVersions(w http.ResponseWriter, r *http.Request) {
	id, path := r.PathValue("id"), r.URL.Query().Get("path")
	var answer any
	var err error
	if path == "" {
		answer, err = s.engine.FilesWithVersions(id)
	} else {
		answer, err = s.engine.FolderVersions(id, path)
	}
	if err != nil {
		writeError(w, versionsCode(err), fsafe.Reason(err))
		return
	}
	writeJSON(w, http.StatusOK, answer)
}

func (s *Server) handleRestoreVersion(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path  string `json:"path"`
		Stamp string `json:"stamp"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	kept, err := s.engine.RestoreVersion(r.PathValue("id"), body.Path, body.Stamp)
	if err != nil {
		writeError(w, versionsCode(err), fsafe.Reason(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"kept": kept})
}

func versionsCode(err error) int {
	switch {
	case errors.Is(err, fsafe.ErrUnsafePath):
		return http.StatusBadRequest
	case errors.Is(err, metadata.ErrNotFound), errors.Is(err, versioning.ErrNoVersion):
		return http.StatusNotFound
	}
	return http.StatusInternalServerError
}
