package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/logfile"
)

func TestHistoryAndLogsStartEmptyAndRefuseABadPage(t *testing.T) {
	s := newTestServer(t)
	for path, want := range map[string]int{
		"/history":               http.StatusOK,
		"/history?kind=conflict": http.StatusOK,
		"/history?limit=501":     http.StatusBadRequest,
		"/history?before=x":      http.StatusBadRequest,
		"/logs":                  http.StatusOK,
		"/logs?limit=0":          http.StatusBadRequest,
		"/logs?level=loud":       http.StatusBadRequest,
	} {
		rec := do(t, s, "GET", path, "", testToken)
		if rec.Code != want || want == http.StatusOK && rec.Body.String() != "[]\n" {
			t.Errorf("GET %s = %d %s", path, rec.Code, rec.Body)
		}
		if rec := do(t, s, "GET", path, "", ""); rec.Code != http.StatusUnauthorized {
			t.Errorf("GET %s without a token = %d", path, rec.Code)
		}
	}
}

func TestLogsGiveTheLinesOfTheFile(t *testing.T) {
	s := newTestServer(t)
	file, err := logfile.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s.Log = file
	log := slog.New(slog.NewTextHandler(file, nil))
	log.Info("started")
	log.Error("sync failed", "error", "disk full")

	var lines []struct {
		ID                     int64
		Level, Message, Detail string
	}
	rec := do(t, s, "GET", "/logs?level=warn", "", testToken)
	if err := json.Unmarshal(rec.Body.Bytes(), &lines); err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0].ID != 2 || lines[0].Level != "ERROR" || lines[0].Detail != `error="disk full"` {
		t.Errorf("lines = %+v", lines)
	}
}
