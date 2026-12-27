package api

import (
	"log/slog"
	"net/http"

	"github.com/TheGuyDangerous/Syncy/engine/internal/logfile"
)

func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	before, limit, err := page(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	from := slog.LevelDebug
	if text := r.URL.Query().Get("level"); text != "" && from.UnmarshalText([]byte(text)) != nil {
		writeError(w, http.StatusBadRequest, "level has to be info, warn or error")
		return
	}
	if s.Log == nil {
		writeJSON(w, http.StatusOK, []logfile.Line{})
		return
	}
	lines, err := s.Log.Lines(from, before, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, lines)
}
