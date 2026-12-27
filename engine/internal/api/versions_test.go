package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/versioning"
)

const versionsRoute = "/folders/f/versions"

func ask[T any](t *testing.T, s *Server, method, path string, body any) T {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	rec := do(t, s, method, path, string(raw), testToken)
	if rec.Code >= http.StatusBadRequest {
		t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body)
	}
	var answer T
	if err := json.Unmarshal(rec.Body.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	return answer
}

func serverWithVersion(t *testing.T) (*Server, string) {
	t.Helper()
	s, dir := newTestServer(t), t.TempDir()
	ask[any](t, s, "POST", "/folders", map[string]string{"id": "f", "path": dir})
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("first"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := versioning.New(filepath.Join(dir, fsafe.VersionsDir), 0).Archive(dir, "a.txt"); err != nil {
		t.Fatal(err)
	}
	return s, dir
}

func TestRestoreRoute(t *testing.T) {
	s, dir := serverWithVersion(t)
	path := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(path, []byte("second"), 0o644); err != nil {
		t.Fatal(err)
	}
	files := ask[[]versioning.File](t, s, "GET", versionsRoute, nil)
	if len(files) != 1 || files[0] != (versioning.File{Path: "a.txt", Versions: 1}) {
		t.Fatalf("files = %+v", files)
	}
	list := ask[[]versioning.Version](t, s, "GET", versionsRoute+"?path=a.txt", nil)
	stamp := list[0].Stamp
	for _, want := range []string{"first", "second"} {
		answer := ask[map[string]string](t, s, "POST", versionsRoute+"/restore", map[string]string{"path": "a.txt", "stamp": stamp})
		if got, _ := os.ReadFile(path); string(got) != want {
			t.Errorf("a.txt = %q, want %q", got, want)
		}
		stamp = answer["kept"]
	}

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if files := ask[[]versioning.File](t, s, "GET", versionsRoute, nil); !files[0].Missing {
		t.Errorf("files = %+v, want a.txt to be missing", files)
	}
}

func TestVersionRoutesRefuse(t *testing.T) {
	s, dir := serverWithVersion(t)
	for _, c := range []struct {
		method, path, body string
		code               int
	}{
		{"GET", "/folders/other/versions", "", http.StatusNotFound},
		{"GET", versionsRoute + "?path=../a.txt", "", http.StatusBadRequest},
		{"POST", "/folders/other/versions/restore", `{"path":"a.txt","stamp":"x"}`, http.StatusNotFound},
		{"POST", versionsRoute + "/restore", `{"path":"a.txt","stamp":"20200101-000000-01"}`, http.StatusNotFound},
		{"POST", versionsRoute + "/restore", `{"path":"../a.txt","stamp":"x"}`, http.StatusBadRequest},
		{"POST", versionsRoute + "/restore", `{`, http.StatusBadRequest},
	} {
		if rec := do(t, s, c.method, c.path, c.body, testToken); rec.Code != c.code {
			t.Errorf("%s %s %s: %d %s, want %d", c.method, c.path, c.body, rec.Code, rec.Body, c.code)
		}
	}
	if list := ask[[]versioning.Version](t, s, "GET", versionsRoute+"?path=other.txt", nil); len(list) != 0 {
		t.Errorf("versions of an unknown file: %+v", list)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if rec := do(t, s, "GET", versionsRoute, "", testToken); rec.Code != http.StatusInternalServerError {
		t.Errorf("folder that is away: %d %s", rec.Code, rec.Body)
	}
}
