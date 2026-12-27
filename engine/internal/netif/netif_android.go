package netif

/*
#include <ifaddrs.h>
#include <net/if.h>
#include <netinet/in.h>
#include <sys/socket.h>
*/
import "C"

import (
	"net"
	"slices"
	"unsafe"
)

func Addrs() ([]net.Addr, error) {
	var out []net.Addr
	err := each(func(_ *C.char, network *net.IPNet) { out = append(out, network) })
	return out, err
}

func Interfaces() ([]net.Interface, error) {
	var out []net.Interface
	err := each(func(name *C.char, network *net.IPNet) {
		index := int(C.if_nametoindex(name))
		known := slices.ContainsFunc(out, func(i net.Interface) bool { return i.Index == index })
		if index != 0 && !known && !network.IP.IsLoopback() {
			out = append(out, net.Interface{Index: index, Name: C.GoString(name)})
		}
	})
	return out, err
}

func each(visit func(name *C.char, network *net.IPNet)) error {
	var list *C.struct_ifaddrs
	if res, err := C.getifaddrs(&list); res != 0 {
		return err
	}
	defer C.freeifaddrs(list)
	for entry := list; entry != nil; entry = entry.ifa_next {
		ip, mask := bytes(entry.ifa_addr), bytes(entry.ifa_netmask)
		if ip != nil && len(mask) == len(ip) {
			visit(entry.ifa_name, &net.IPNet{IP: ip, Mask: mask})
		}
	}
	return nil
}

func bytes(addr *C.struct_sockaddr) []byte {
	if addr == nil {
		return nil
	}
	switch addr.sa_family {
	case C.AF_INET:
		in := (*C.struct_sockaddr_in)(unsafe.Pointer(addr))
		return C.GoBytes(unsafe.Pointer(&in.sin_addr), C.int(net.IPv4len))
	case C.AF_INET6:
		in := (*C.struct_sockaddr_in6)(unsafe.Pointer(addr))
		return C.GoBytes(unsafe.Pointer(&in.sin6_addr), C.int(net.IPv6len))
	}
	return nil
}
