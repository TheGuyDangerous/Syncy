package api

import (
	"net/http"

	"github.com/TheGuyDangerous/Syncy/engine/internal/activity"
)

type statusResponse struct {
	DeviceID string `json:"device_id"`
	Folders  int    `json:"folders"`
	Devices  int    `json:"devices"`
	activity.Status
}

func (s *Server) status() (statusResponse, error) {
	folders, err := s.engine.Folders()
	if err != nil {
		return statusResponse{}, err
	}
	devices, err := s.engine.Devices()
	if err != nil {
		return statusResponse{}, err
	}
	return statusResponse{
		DeviceID: string(s.engine.ID()),
		Folders:  len(folders),
		Devices:  len(devices),
		Status:   s.engine.Activity().Status(folders, devices),
	}, nil
}

func (s *Server) handleStatus(w http.ResponseWriter, _ *http.Request) {
	status, err := s.status()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, status)
}
