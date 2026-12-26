package discovery

import (
	"context"
	"net"
	"slices"
	"strconv"
	"strings"

	"github.com/grandcat/zeroconf"
)

const (
	service = "_syncy._udp"
	domain  = "local."
	txtKey  = "id="

	maxAddrs = 16
)

type Peer struct {
	DeviceID string
	Addrs    []string
}

type Announcer struct {
	server *zeroconf.Server
}

func Announce(deviceID string, port int) (*Announcer, error) {
	server, err := zeroconf.Register(deviceID, service, domain, port, []string{txtKey + deviceID}, nil)
	if err != nil {
		return nil, err
	}
	return &Announcer{server: server}, nil
}

func (a *Announcer) Close() {
	a.server.Shutdown()
}

func Browse(ctx context.Context) (<-chan Peer, error) {
	resolver, err := zeroconf.NewResolver(nil)
	if err != nil {
		return nil, err
	}
	entries := make(chan *zeroconf.ServiceEntry)
	peers := make(chan Peer)

	go func() {
		defer close(peers)
		for entry := range entries {
			peer := Peer{DeviceID: parseDeviceID(entry.Text), Addrs: addresses(entry)}
			if peer.DeviceID == "" || len(peer.Addrs) == 0 {
				continue
			}
			select {
			case peers <- peer:
			case <-ctx.Done():
			}
		}
	}()

	go func() { _ = resolver.Browse(ctx, service, domain, entries) }()
	return peers, nil
}

func parseDeviceID(text []string) string {
	for _, t := range text {
		if strings.HasPrefix(t, txtKey) {
			return strings.TrimPrefix(t, txtKey)
		}
	}
	return ""
}

func addresses(entry *zeroconf.ServiceEntry) []string {
	var out []string
	for _, ip := range slices.Concat(entry.AddrIPv4, entry.AddrIPv6) {
		if len(out) < maxAddrs && !ip.IsLinkLocalUnicast() {
			out = append(out, net.JoinHostPort(ip.String(), strconv.Itoa(entry.Port)))
		}
	}
	return out
}
