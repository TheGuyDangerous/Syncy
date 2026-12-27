package nat

import (
	"context"
	"errors"
	"net"
	"strconv"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/netif"
	"github.com/huin/goupnp/dcps/internetgateway1"
	"github.com/huin/goupnp/dcps/internetgateway2"
	"github.com/jackpal/gateway"
	natpmp "github.com/jackpal/go-nat-pmp"
)

const (
	mappingName  = "syncy"
	LeaseSeconds = 3600
)

var ErrNoMapping = errors.New("nat: router offers no usable port mapping")

type igd interface {
	GetExternalIPAddressCtx(ctx context.Context) (string, error)
	AddPortMappingCtx(ctx context.Context, remoteHost string, externalPort uint16, protocol string, internalPort uint16, internalClient string, enabled bool, description string, lease uint32) error
	DeletePortMappingCtx(ctx context.Context, remoteHost string, externalPort uint16, protocol string) error
	LocalAddr() net.IP
}

type Mapping struct {
	Endpoint string
	Remove   func(ctx context.Context) error
}

type pmp interface {
	GetExternalAddress() (*natpmp.GetExternalAddressResult, error)
	AddPortMapping(protocol string, internalPort, externalPort, lifetime int) (*natpmp.AddPortMappingResult, error)
}

var discoverIGD = func(ctx context.Context) []igd {
	var out []igd
	if cs, _, err := internetgateway2.NewWANIPConnection2ClientsCtx(ctx); err == nil {
		out = appendClients(out, cs)
	}
	if cs, _, err := internetgateway2.NewWANIPConnection1ClientsCtx(ctx); err == nil {
		out = appendClients(out, cs)
	}
	if cs, _, err := internetgateway1.NewWANIPConnection1ClientsCtx(ctx); err == nil {
		out = appendClients(out, cs)
	}
	if cs, _, err := internetgateway1.NewWANPPPConnection1ClientsCtx(ctx); err == nil {
		out = appendClients(out, cs)
	}
	return out
}

var discoverPMP = func() (pmp, error) {
	gw, err := gateway.DiscoverGateway()
	if err != nil {
		return nil, err
	}
	return natpmp.NewClientWithTimeout(gw, 2*time.Second), nil
}

func appendClients[T igd](out []igd, clients []T) []igd {
	for _, c := range clients {
		out = append(out, c)
	}
	return out
}

func Map(ctx context.Context, localPort int) (Mapping, error) {
	if m, err := mapUPnP(ctx, localPort); err == nil {
		return m, nil
	}
	return mapPMP(localPort)
}

func mapUPnP(ctx context.Context, localPort int) (Mapping, error) {
	for _, c := range discoverIGD(ctx) {
		ext, err := c.GetExternalIPAddressCtx(ctx)
		if err != nil {
			continue
		}
		ip := net.ParseIP(ext)
		if !publicIP(ip) {
			continue
		}
		local := c.LocalAddr()
		if local == nil {
			continue
		}
		err = c.AddPortMappingCtx(ctx, "", uint16(localPort), "UDP", uint16(localPort), local.String(), true, mappingName, LeaseSeconds)
		if err != nil {
			continue
		}
		return Mapping{
			Endpoint: Endpoint(ip.String(), localPort),
			Remove: func(ctx context.Context) error {
				return c.DeletePortMappingCtx(ctx, "", uint16(localPort), "UDP")
			},
		}, nil
	}
	return Mapping{}, ErrNoMapping
}

func mapPMP(localPort int) (Mapping, error) {
	c, err := discoverPMP()
	if err != nil {
		return Mapping{}, ErrNoMapping
	}
	addr, err := c.GetExternalAddress()
	if err != nil {
		return Mapping{}, ErrNoMapping
	}
	ip := net.IP(addr.ExternalIPAddress[:])
	if !publicIP(ip) {
		return Mapping{}, ErrNoMapping
	}
	res, err := c.AddPortMapping("udp", localPort, localPort, LeaseSeconds)
	if err != nil {
		return Mapping{}, ErrNoMapping
	}
	return Mapping{
		Endpoint: Endpoint(ip.String(), int(res.MappedExternalPort)),
		Remove: func(context.Context) error {
			_, err := c.AddPortMapping("udp", localPort, 0, 0)
			return err
		},
	}, nil
}

func Endpoint(host string, port int) string {
	return net.JoinHostPort(host, strconv.Itoa(port))
}

func LANIPs() ([]string, error) {
	addrs, err := netif.Addrs()
	if err != nil {
		return nil, err
	}
	return filterLANIPs(addrs), nil
}

func filterLANIPs(addrs []net.Addr) []string {
	var out []string
	for _, a := range addrs {
		ipn, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		ip := ipn.IP
		if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
			continue
		}
		if v4 := ip.To4(); v4 != nil {
			out = append(out, v4.String())
			continue
		}
		if ip.IsGlobalUnicast() {
			out = append(out, ip.String())
		}
	}
	return out
}

func publicIP(ip net.IP) bool {
	if ip == nil || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
		return false
	}
	if v4 := ip.To4(); v4 != nil && v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 {
		return false
	}
	return true
}
