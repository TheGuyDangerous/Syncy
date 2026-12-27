//go:build !android

package discovery

import "github.com/grandcat/zeroconf"

func register(deviceID string, port int) (*zeroconf.Server, error) {
	return zeroconf.Register(deviceID, service, domain, port, []string{txtKey + deviceID}, nil)
}

func newResolver() (*zeroconf.Resolver, error) { return zeroconf.NewResolver(nil) }
