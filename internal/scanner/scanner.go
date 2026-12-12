package scanner

import (
	"context"
	"log/slog"
	"net/netip"
	"sync"
	"time"
)

type Scanner struct {
	Logger      *slog.Logger
	Ports       []int
	Workers     int
	dialTimeout time.Duration
}

func NewScanner(logger *slog.Logger, workers int, ports []int, dialTimeout time.Duration) *Scanner {
	if workers < 1 {
		workers = 50
	}
	return &Scanner{
		Logger:      logger,
		Workers:     workers,
		Ports:       ports,
		dialTimeout: dialTimeout,
	}
}

func (s *Scanner) ScanSubnetParallel(ctx context.Context, cidr string) ([]HostResult, error) {
	ips, err := expandCIDR(cidr)
	if err != nil {
		return nil, err
	}
	if len(ips) == 0 {
		return nil, nil
	}

	jobs := make(chan netip.Addr)

	results := make(chan HostResult, s.Workers)

	var wg sync.WaitGroup

	for range s.Workers {
		wg.Go(func() {
			for ip := range jobs {
				if err := ctx.Err(); err != nil {
					return
				}
				host, ok := s.scanHost(ctx, ip)
				if ok {
					results <- host
				}
			}
		})
	}

	go func() {
		for _, ip := range ips {
			if err := ctx.Err(); err != nil {
				break
			}
			jobs <- ip
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	var out []HostResult
	for h := range results {
		out = append(out, h)
	}

	if err := ctx.Err(); err != nil {
		return out, err
	}
	return out, nil
}

func (s *Scanner) scanHost(ctx context.Context, ip netip.Addr) (HostResult, bool) {
	var openPorts []int
	for _, port := range s.Ports {
		if err := ctx.Err(); err != nil {
			break
		}
		if probeTCP(ctx, ip, port, s.dialTimeout) {
			openPorts = append(openPorts, port)
		}
	}
	if len(openPorts) == 0 {
		return HostResult{}, false
	}
	return HostResult{IP: ip, Ports: openPorts}, true
}
