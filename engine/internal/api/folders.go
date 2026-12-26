package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/TheGuyDangerous/Syncy/engine/internal/metadata"
	"github.com/TheGuyDangerous/Syncy/engine/internal/syncengine"
)

func (s *Server) handleEditFolder(w http.ResponseWriter, r *http.Request) {
	var edit syncengine.FolderEdit
	body := json.NewDecoder(r.Body)
	body.DisallowUnknownFields()
	if err := body.Decode(&edit); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body, it can have label, direction and paused")
		return
	}
	if edit.Direction != nil && !edit.Direction.Valid() {
		writeError(w, http.StatusBadRequest, "direction has to be sendreceive, sendonly or receiveonly")
		return
	}
	folder, err := s.engine.EditFolder(r.PathValue("id"), edit)
	if errors.Is(err, metadata.ErrNotFound) {
		writeError(w, http.StatusNotFound, "this folder is not synced any more")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, folder)
}
