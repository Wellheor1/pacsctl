package scanner

import "net/netip"

type HostResult struct {
	IP    netip.Addr
	Ports []PortResult
}

type PortResult struct {
	Port int
	Open bool
}
