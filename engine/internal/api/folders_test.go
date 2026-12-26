package api

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func folderBody(t *testing.T, id, path string) string {
	t.Helper()
	body, err := json.Marshal(map[string]string{"id": id, "label": "Old name", "path": path})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	return string(body)
}

func newServerWithFolder(t *testing.T) (*Server, string) {
	t.Helper()
	s, path := newTestServer(t), t.TempDir()
	if rec := do(t, s, "POST", "/folders", folderBody(t, "docs", path), testToken); rec.Code != http.StatusCreated {
		t.Fatalf("POST /folders = %d %s", rec.Code, rec.Body)
	}
	return s, path
}

func TestEditFolderChangesOnlyWhatIsSent(t *testing.T) {
	s, path := newServerWithFolder(t)
	want := core.Folder{ID: "docs", Label: "Old name", Path: path, Direction: core.SendReceive}
	steps := []struct {
		body   string
		change func()
	}{
		{`{"paused":true}`, func() { want.Paused = true }},
		{`{"label":"New name"}`, func() { want.Label = "New name" }},
		{`{"direction":"receiveonly"}`, func() { want.Direction = core.ReceiveOnly }},
		{`{"label":"","direction":"sendonly","paused":false}`, func() {
			want.Label, want.Direction, want.Paused = "", core.SendOnly, false
		}},
		{`{}`, func() {}},
	}
	for _, step := range steps {
		step.change()
		rec := do(t, s, "PATCH", "/folders/docs", step.body, testToken)
		var answer core.Folder
		if err := json.Unmarshal(rec.Body.Bytes(), &answer); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("PATCH %s = %d %s", step.body, rec.Code, rec.Body)
		}
		stored, err := s.engine.GetFolder("docs")
		if err != nil || answer != want || stored != want {
			t.Fatalf("after %s: answer %+v, stored %+v (%v), want %+v", step.body, answer, stored, err, want)
		}
	}
}

func TestEditFolderRefusesWhatItCannotChange(t *testing.T) {
	s, _ := newServerWithFolder(t)
	before, _ := s.engine.GetFolder("docs")
	for _, tc := range []struct {
		id, body, token string
		code            int
	}{
		{"docs", `{"paused":true}`, "", http.StatusUnauthorized},
		{"docs", `not json`, testToken, http.StatusBadRequest},
		{"docs", `{"paused":true,"path":"/elsewhere"}`, testToken, http.StatusBadRequest},
		{"docs", `{"paused":true,"direction":"sideways"}`, testToken, http.StatusBadRequest},
		{"docs", `{"paused":true,"direction":""}`, testToken, http.StatusBadRequest},
		{"gone", `{"paused":true}`, testToken, http.StatusNotFound},
	} {
		if rec := do(t, s, "PATCH", "/folders/"+tc.id, tc.body, tc.token); rec.Code != tc.code {
			t.Errorf("PATCH %s %s = %d, want %d", tc.id, tc.body, rec.Code, tc.code)
		}
	}
	if after, _ := s.engine.GetFolder("docs"); after != before {
		t.Errorf("folder changed to %+v", after)
	}
}

func TestAddFolderSaysWhatIsWrongWithThePath(t *testing.T) {
	s, path := newServerWithFolder(t)
	rec := do(t, s, "POST", "/folders", folderBody(t, "gone", filepath.Join(path, "nope")), testToken)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "there is no folder at this path") {
		t.Errorf("POST /folders = %d %s", rec.Code, rec.Body)
	}
}
