package daemon

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/activity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func TestFirstStatusKnowsTheSyncPort(t *testing.T) {
	for range 5 {
		if port := firstStatus(t).SyncPort; !port.Open || port.Address == "" {
			t.Fatalf("sync port in the first answer = %+v, want it open", port)
		}
	}
}

func firstStatus(t *testing.T) activity.Status {
	t.Helper()
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := free.Addr().String()
	free.Close()
	d, err := New(Config{DataDir: t.TempDir(), ListenAddr: "127.0.0.1:0", APIAddr: addr})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer d.Close()
	if err := d.engine.SetDiscoverySettings(core.DiscoverySettings{}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- d.Run(ctx) }()
	defer func() { cancel(); <-done }()

	req, _ := http.NewRequest("GET", "http://"+addr+"/status", nil)
	req.Header.Set("Authorization", "Bearer "+d.Token())
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			continue
		}
		defer res.Body.Close()
		var status activity.Status
		if err := json.NewDecoder(res.Body).Decode(&status); err != nil {
			t.Fatal(err)
		}
		return status
	}
	t.Fatal("the control API did not answer")
	return activity.Status{}
}
