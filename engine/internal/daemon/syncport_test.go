package daemon

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestTakenSyncPortShowsAndOpenStreamDoesNotDelayShutdown(t *testing.T) {
	taken, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	apiAddr := free.Addr().String()
	free.Close()

	d, err := New(Config{DataDir: t.TempDir(), ListenAddr: taken.LocalAddr().String(), APIAddr: apiAddr})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer d.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- d.Run(ctx) }()

	deadline := time.Now().Add(10 * time.Second)
	for statusOf(t, d).SyncPort.Error == "" {
		if time.Now().After(deadline) {
			t.Fatal("a taken sync port should show up in the status")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if port := statusOf(t, d).SyncPort; port.Open || port.Address != taken.LocalAddr().String() {
		t.Errorf("sync port = %+v, want closed with its address", port)
	}

	req, _ := http.NewRequest("GET", "http://"+apiAddr+"/events", nil)
	req.Header.Set("Authorization", "Bearer "+d.Token())
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /events: %v", err)
	}
	defer res.Body.Close()
	stopped := time.Now()
	cancel()
	if err := <-done; err != nil || time.Since(stopped) > 3*time.Second {
		t.Errorf("Run ended after %v with %v; an open event stream must not hold it up", time.Since(stopped), err)
	}
}
