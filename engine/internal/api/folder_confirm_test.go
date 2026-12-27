package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestConfirmFolder(t *testing.T) {
	s, dir := newTestServer(t), filepath.Join(t.TempDir(), "photos")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]string{"id": "f", "path": dir})
	if err != nil {
		t.Fatal(err)
	}
	if rec := do(t, s, "POST", "/folders", string(body), testToken); rec.Code != http.StatusCreated {
		t.Fatalf("add: %d %s", rec.Code, rec.Body)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		id   string
		code int
	}{{"unknown", http.StatusNotFound}, {"f", http.StatusConflict}, {"f", http.StatusNoContent}} {
		if step.code == http.StatusNoContent {
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		if rec := do(t, s, "POST", "/folders/"+step.id+"/confirm", "", testToken); rec.Code != step.code {
			t.Errorf("%s: %d %s, want %d", step.id, rec.Code, rec.Body, step.code)
		}
	}
}
