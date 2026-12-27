package api

import (
	"net/http"

	"github.com/TheGuyDangerous/Syncy/engine/internal/metadata"
)

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	before, limit, err := page(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	entries, err := s.engine.History(metadata.HistoryKind(r.URL.Query().Get("kind")), before, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, entries)
}
