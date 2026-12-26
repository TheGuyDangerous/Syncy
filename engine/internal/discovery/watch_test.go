package discovery

import (
	"context"
	"testing"
	"time"
)

func TestWatchReportsADeviceAgainInEveryRound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping mDNS round-trip in short mode")
	}
	const other = "TESTDEVICEOTHER"
	announcer, err := Announce(other, 22067)
	if err != nil {
		t.Skipf("cannot announce in this environment: %v", err)
	}
	defer announcer.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	sightings := 0
	for peer := range Watch(ctx, "TESTDEVICEOWN", 22067, 2*time.Second) {
		if peer.DeviceID != other {
			continue
		}
		if sightings++; sightings == 3 {
			cancel()
		}
	}
	if sightings == 0 {
		t.Skip("no device discovered; environment may not support multicast")
	}
	if sightings < 3 {
		t.Errorf("the device was reported %d times, want one report per round", sightings)
	}
}

func TestAnnouncementFollowsTheNetwork(t *testing.T) {
	network := "home"
	real := currentNetwork
	currentNetwork = func() string { return network }
	defer func() { currentNetwork = real }()

	own := announcement{deviceID: "TESTDEVICEOWN", port: 22067}
	own.renew()
	first := own.announcer
	if first == nil {
		t.Skip("cannot announce in this environment")
	}
	time.Sleep(200 * time.Millisecond)
	if own.renew(); own.announcer != first {
		t.Error("announced again although the network is the same")
	}
	network = "office"
	if own.renew(); own.announcer == first {
		t.Error("the announcement still has the addresses of the old network")
	}
	time.Sleep(200 * time.Millisecond)
	own.withdraw()
}
