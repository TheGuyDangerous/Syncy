package daemon

import (
	"net"
	"slices"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/nat"
)

func TestOnlyReachableAddressesAreShared(t *testing.T) {
	d := &Daemon{}
	if got := d.endpoints(); got != nil {
		t.Errorf("before listening = %q, want none", got)
	}
	d.setListenAddr(&net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 7})
	if got := d.endpoints(); !slices.Equal(got, []string{"127.0.0.1:7"}) {
		t.Errorf("bound to one address = %q", got)
	}
	d.setListenAddr(&net.UDPAddr{IP: net.IPv6unspecified, Port: 7})
	ips, err := nat.LANIPs()
	if err != nil {
		t.Skipf("cannot list addresses: %v", err)
	}
	if got := d.endpoints(); len(got) != len(ips) {
		t.Errorf("bound to all = %q, want one for each of %q", got, ips)
	}
}

func TestSettingsDecideWhichAddressesAreDialed(t *testing.T) {
	const near, far = "127.0.0.1:7", "192.0.2.7:7"
	saved := core.Device{ID: "x", Trusted: true, Endpoints: []string{near, far}}
	invited := core.Device{ID: "x", PendingOutgoing: true, Endpoints: []string{near, far}}
	for _, c := range []struct {
		settings core.DiscoverySettings
		device   core.Device
		want     []string
	}{
		{core.DiscoverySettings{}, saved, nil},
		{core.DiscoverySettings{Local: true}, saved, []string{near}},
		{core.DiscoverySettings{Internet: true}, saved, []string{near, far}},
		{core.DiscoverySettings{}, invited, []string{near, far}},
	} {
		contacts := &contacts{Daemon: &Daemon{peers: newPeerTable()}, settings: c.settings}
		if got := contacts.reachableAt(c.device); !slices.Equal(got, c.want) {
			t.Errorf("%+v dials %q, want %q", c.settings, got, c.want)
		}
	}
}
