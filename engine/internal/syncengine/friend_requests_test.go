package syncengine

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/metadata"
)

func TestFriendRequestsExpire(t *testing.T) {
	e := newEngine(t)
	now := time.Now()
	for id, age := range map[core.DeviceID]time.Duration{
		"old": friendRequestLifetime + time.Hour, "recent": friendRequestLifetime - time.Hour,
	} {
		if err := e.store.PutFriendRequest(core.FriendRequest{FromID: id, CreatedAt: now.Add(-age)}); err != nil {
			t.Fatalf("PutFriendRequest: %v", err)
		}
	}
	if _, _, err := e.AcceptFriendRequest(context.Background(), "old"); !errors.Is(err, metadata.ErrNotFound) {
		t.Errorf("accepting an expired request = %v, want not found", err)
	}
	reqs, err := e.FriendRequests()
	if err != nil {
		t.Fatalf("FriendRequests: %v", err)
	}
	if len(reqs) != 1 || reqs[0].FromID != "recent" {
		t.Errorf("requests = %+v, want only the recent one", reqs)
	}
}

func TestAWaitingDeviceIsLoggedOnce(t *testing.T) {
	before := slog.Default()
	defer slog.SetDefault(before)
	var log bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))

	e := newEngine(t)
	for range 3 {
		if err := e.RecordFriendRequest("laptop", strings.Repeat("n", 10_000), nil); err != nil {
			t.Fatal(err)
		}
	}
	if lines := strings.Count(log.String(), "\n"); lines != 1 || log.Len() > 1000 {
		t.Errorf("%d lines with %d bytes, want one short line", lines, log.Len())
	}
}
