package api

import (
	"errors"
	"net/http"

	"github.com/TheGuyDangerous/Syncy/engine/internal/metadata"
)

func (s *Server) handleConfirmFolder(w http.ResponseWriter, r *http.Request) {
	err := s.engine.ConfirmFolder(r.PathValue("id"))
	if errors.Is(err, metadata.ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
