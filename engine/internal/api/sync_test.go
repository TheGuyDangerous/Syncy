package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func TestSyncNow(t *testing.T) {
	s := newTestServer(t)
	for id, paused := range map[string]bool{"docs": false, "rests": true} {
		if err := s.engine.AddFolder(core.Folder{ID: id, Path: t.TempDir(), Paused: paused}); err != nil {
			t.Fatal(err)
		}
	}
	check := func(path string, code int, body string) {
		t.Helper()
		rec := do(t, s, "POST", path, "", testToken)
		if rec.Code != code || !strings.Contains(rec.Body.String(), body) {
			t.Errorf("POST %s = %d %s, want %d with %s", path, rec.Code, rec.Body, code, body)
		}
	}
	check("/sync", http.StatusServiceUnavailable, "sync port")
	var asked []string
	s.engine.SetSyncer(func(folderID string) []core.DeviceID {
		asked = append(asked, folderID)
		return []core.DeviceID{"NAS"}
	})
	check("/sync", http.StatusOK, `{"finished":true,"unreachable":["NAS"]}`)
	check("/folders/docs/sync", http.StatusOK, `"finished":true`)
	check("/folders/rests/sync", http.StatusConflict, "paused")
	check("/folders/gone/sync", http.StatusNotFound, "not synced")
	if len(asked) != 2 || asked[0] != "" || asked[1] != "docs" {
		t.Errorf("asked to sync %q", asked)
	}
}
