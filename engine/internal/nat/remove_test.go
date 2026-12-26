package nat

import (
	"context"
	"errors"
	"net"
	"slices"
	"testing"
)

func mapAndRemove(t *testing.T) {
	t.Helper()
	m, err := Map(context.Background(), 22067)
	if err != nil {
		t.Fatalf("Map: %v", err)
	}
	if err := m.Remove(context.Background()); err != nil {
		t.Fatalf("Remove: %v", err)
	}
}

func TestRemoveUPnPMapping(t *testing.T) {
	router := &fakeIGD{external: "203.0.113.5", local: net.ParseIP("192.168.1.20")}
	stubDiscovery(t, []igd{router}, nil, errors.New("unused"))
	mapAndRemove(t)
	if want := []string{"UDP 22067"}; !slices.Equal(router.removed, want) {
		t.Errorf("removed = %q, want %q", router.removed, want)
	}
}

func TestRemoveNATPMPMapping(t *testing.T) {
	router := &fakePMP{external: [4]byte{203, 0, 113, 7}, extPort: 40123}
	stubDiscovery(t, nil, router, nil)
	mapAndRemove(t)
	if want := []string{"udp 22067 22067 3600", "udp 22067 0 0"}; !slices.Equal(router.asked, want) {
		t.Errorf("asked = %q, want %q", router.asked, want)
	}
}
