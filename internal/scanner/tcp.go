package scanner

import (
	"context"
	"net"
	"net/netip"
	"strconv"
	"time"
)

func probeTCP(ctx context.Context, ip netip.Addr, port int, dialTimeout time.Duration) bool {
	address := net.JoinHostPort(ip.String(), strconv.Itoa(port))
	dialer := net.Dialer{Timeout: dialTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return false
	}
	defer conn.Close()
	return true
}
