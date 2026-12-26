package discovery

import (
	"fmt"
	"log/slog"

	"github.com/TheGuyDangerous/Syncy/engine/internal/netif"
)

type announcement struct {
	deviceID  string
	port      int
	announcer *Announcer
	network   string
	failed    bool
}

func (a *announcement) renew() {
	network := currentNetwork()
	if a.announcer != nil && network == a.network {
		return
	}
	a.withdraw()
	announcer, err := Announce(a.deviceID, a.port)
	if err != nil {
		if !a.failed {
			slog.Warn("cannot announce this device on the local network; trying again", "error", err)
		}
		a.failed = true
		return
	}
	a.announcer, a.network, a.failed = announcer, network, false
}

func (a *announcement) withdraw() {
	if a.announcer != nil {
		a.announcer.Close()
		a.announcer = nil
	}
}

var currentNetwork = func() string {
	addrs, _ := netif.Addrs()
	return fmt.Sprint(addrs)
}
