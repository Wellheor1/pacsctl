package scanner

import "net/netip"

type HostResult struct {
	IP    netip.Addr
	Ports []int
}
