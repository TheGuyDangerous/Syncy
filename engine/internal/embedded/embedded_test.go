package embedded

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/invite"
)

func testOptions(t *testing.T) Options {
	t.Helper()
	t.Setenv("TMPDIR", os.Getenv("TMPDIR"))
	options := Options{DataDir: t.TempDir(), DeviceName: "Pixel", Token: "secret", ListenAddr: "127.0.0.1:0"}
	t.Cleanup(func() {
		if running != nil {
			running.stop()
			running = nil
		}
	})
	return options
}

func get(t *testing.T, api, token, path string, into any) int {
	t.Helper()
	req, _ := http.NewRequest("GET", "http://"+api+path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if into != nil {
		if err := json.NewDecoder(res.Body).Decode(into); err != nil {
			t.Fatal(err)
		}
	}
	return res.StatusCode
}

func TestStartAnswersOnThisDeviceOnlyWithTheGivenNameAndToken(t *testing.T) {
	options := testOptions(t)
	api, err := Start(options)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(api, "127.0.0.1:") {
		t.Errorf("api = %q, want an address on this device only", api)
	}
	var body struct{ Code string }
	if status := get(t, api, "secret", "/invite", &body); status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	code, err := invite.Decode(body.Code)
	if err != nil || code.Name != "Pixel" {
		t.Errorf("invite = %+v, %v, want the name of the phone", code, err)
	}
	if status := get(t, api, "wrong", "/status", nil); status != http.StatusUnauthorized {
		t.Errorf("wrong token answered with %d", status)
	}
	if _, err := os.Stat(filepath.Join(options.DataDir, "api-token")); !os.IsNotExist(err) {
		t.Errorf("the token must not be written to a file: %v", err)
	}
}

func TestStartAgainKeepsTheRunningEngine(t *testing.T) {
	options := testOptions(t)
	first, err := Start(options)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := Start(options); err != nil || again != first {
		t.Errorf("second start = %q, %v, want %q", again, err, first)
	}
	options.Token = "another"
	changed, err := Start(options)
	if err != nil {
		t.Fatal(err)
	}
	if status := get(t, changed, "another", "/status", nil); status != http.StatusOK {
		t.Errorf("status = %d after a start with another token", status)
	}
}

func TestStartNeedsATokenAndADataFolder(t *testing.T) {
	options := testOptions(t)
	options.Token = ""
	if _, err := Start(options); err == nil {
		t.Error("a start without a token must fail")
	}
	options = Options{DataDir: filepath.Join(options.DataDir, "file"), Token: "secret"}
	if err := os.WriteFile(options.DataDir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Start(options); err == nil {
		t.Error("a start without a usable data folder must fail")
	}
}
