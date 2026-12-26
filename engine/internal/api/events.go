package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const (
	keepAliveInterval = 15 * time.Second
	eventWriteTimeout = 10 * time.Second
)

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	events, cancel := s.engine.Activity().Subscribe()
	defer cancel()
	status, err := s.status()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	if sendEvent(w, "state", status) != nil {
		return
	}
	keepAlive := time.NewTicker(keepAliveInterval)
	defer keepAlive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-keepAlive.C:
			err = sendText(w, ": keep-alive\n\n")
		case ev, ok := <-events:
			if !ok {
				return
			}
			err = sendEvent(w, string(ev.Type), ev)
		}
		if err != nil {
			return
		}
	}
}

func sendEvent(w http.ResponseWriter, name string, body any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return sendText(w, fmt.Sprintf("event: %s\ndata: %s\n\n", name, data))
}

func sendText(w http.ResponseWriter, text string) error {
	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Now().Add(eventWriteTimeout))
	if _, err := w.Write([]byte(text)); err != nil {
		return err
	}
	return rc.Flush()
}
