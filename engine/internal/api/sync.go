package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/metadata"
	"github.com/TheGuyDangerous/Syncy/engine/internal/syncengine"
)

const syncAnswerTime = 15 * time.Second

func (s *Server) handleSync(w http.ResponseWriter, r *http.Request) {
	result, err := s.engine.SyncNow(r.Context(), r.PathValue("id"), syncAnswerTime)
	switch {
	case errors.Is(err, metadata.ErrNotFound):
		writeError(w, http.StatusNotFound, "this folder is not synced any more")
	case errors.Is(err, syncengine.ErrPaused):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, syncengine.ErrStopped):
		writeError(w, http.StatusServiceUnavailable, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, err.Error())
	default:
		writeJSON(w, http.StatusOK, result)
	}
}
