package daemon

import (
	"net"
	"slices"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/nat"
	"github.com/TheGuyDangerous/Syncy/engine/internal/netif"
)

func (c *contacts) reachableAt(dev core.Device) []string {
	addrs := c.peers.addresses(dev.ID)
	for _, addr := range dev.Endpoints {
		allowed := !dev.Trusted || c.settings.Internet || c.settings.Local && onOwnNetwork(addr)
		if allowed && !slices.Contains(addrs, addr) {
			addrs = append(addrs, addr)
		}
	}
	return addrs
}

func onOwnNetwork(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	own, err := netif.Addrs()
	return err == nil && slices.ContainsFunc(own, func(a net.Addr) bool {
		network, ok := a.(*net.IPNet)
		return ok && network.Contains(ip)
	})
}

func (d *Daemon) setListenAddr(addr net.Addr) {
	d.epMu.Lock()
	defer d.epMu.Unlock()
	if udp, ok := addr.(*net.UDPAddr); ok {
		d.listenIP, d.port = udp.IP, udp.Port
	}
}

func (d *Daemon) listenPort() int {
	d.epMu.Lock()
	defer d.epMu.Unlock()
	return d.port
}

func (d *Daemon) setExternal(ep string) {
	d.epMu.Lock()
	defer d.epMu.Unlock()
	d.external = ep
}

func (d *Daemon) endpoints() []string {
	d.epMu.Lock()
	defer d.epMu.Unlock()
	if d.port == 0 {
		return nil
	}
	ips := []string{d.listenIP.String()}
	if d.listenIP.IsUnspecified() {
		ips, _ = nat.LANIPs()
	}
	out := make([]string, 0, len(ips)+1)
	for _, ip := range ips {
		out = append(out, nat.Endpoint(ip, d.port))
	}
	if d.external != "" {
		out = append(out, d.external)
	}
	return out
}
