package api

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func openEvents(t *testing.T, url string) *bufio.Scanner {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	req, _ := http.NewRequestWithContext(ctx, "GET", url+"/events", nil)
	req.Header.Set("Authorization", "Bearer "+testToken)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /events: %v", err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	if got := res.Header.Get("Content-Type"); res.StatusCode != http.StatusOK || got != "text/event-stream" {
		t.Fatalf("GET /events = %d %q", res.StatusCode, got)
	}
	return bufio.NewScanner(res.Body)
}

func expectEvent(t *testing.T, lines *bufio.Scanner, name, part string) {
	t.Helper()
	if !lines.Scan() || lines.Text() != "event: "+name {
		t.Fatalf("line = %q, want event %s", lines.Text(), name)
	}
	if !lines.Scan() || !strings.HasPrefix(lines.Text(), "data: ") || !strings.Contains(lines.Text(), part) {
		t.Fatalf("line = %q, want data with %s", lines.Text(), part)
	}
	lines.Scan()
}

func TestEventsStartWithTheStateAndSurviveAReconnect(t *testing.T) {
	s := newTestServer(t)
	if err := s.engine.AddFolder(core.Folder{ID: "docs", Path: "/data/docs"}); err != nil {
		t.Fatalf("AddFolder: %v", err)
	}
	if err := s.engine.AddDevice(core.Device{ID: "laptop", Trusted: true}); err != nil {
		t.Fatalf("AddDevice: %v", err)
	}
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)

	first := openEvents(t, srv.URL)
	expectEvent(t, first, "state", `"state":"idle"`)
	run := s.engine.Activity().Start("docs", "laptop")
	expectEvent(t, first, "sync_started", `"state":"syncing"`)
	run.Planned(1, 0)
	run.FileReceived("a.txt")
	expectEvent(t, first, "file_received", `"path":"a.txt"`)

	second := openEvents(t, srv.URL)
	expectEvent(t, second, "state", `"state":"syncing"`)
	run.Finish(nil)
	expectEvent(t, first, "sync_finished", `"state":"up_to_date"`)
	expectEvent(t, second, "sync_finished", `"state":"up_to_date"`)
}

func TestEventsRequireToken(t *testing.T) {
	if rec := do(t, newTestServer(t), "GET", "/events", "", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("no token: code = %d, want 401", rec.Code)
	}
}
