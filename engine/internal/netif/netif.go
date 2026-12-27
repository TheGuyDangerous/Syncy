//go:build !android

package netif

import "net"

func Addrs() ([]net.Addr, error) { return net.InterfaceAddrs() }
