package discovery

import (
	"github.com/TheGuyDangerous/Syncy/engine/internal/nat"
	"github.com/TheGuyDangerous/Syncy/engine/internal/netif"
	"github.com/grandcat/zeroconf"
)

func register(deviceID string, port int) (*zeroconf.Server, error) {
	ifaces, err := netif.Interfaces()
	if err != nil {
		return nil, err
	}
	ips, err := nat.LANIPs()
	if err != nil {
		return nil, err
	}
	return zeroconf.RegisterProxy(deviceID, service, domain, port, deviceID, ips, []string{txtKey + deviceID}, ifaces)
}

func newResolver() (*zeroconf.Resolver, error) {
	ifaces, err := netif.Interfaces()
	if err != nil {
		return nil, err
	}
	return zeroconf.NewResolver(zeroconf.SelectIfaces(ifaces))
}
