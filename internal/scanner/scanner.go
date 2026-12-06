package scanner

import (
	"context"
	"net/netip"
	"sync"
)

var defaultPorts = []int{22, 8042, 4242, 104, 11112}

const defaultWorkers = 50

func ScanSubnetParallel(ctx context.Context, cidr string) ([]HostResult, error) {
	ips, err := expandCIDR(cidr)
	if err != nil {
		return nil, err
	}
	if len(ips) == 0 {
		return nil, nil
	}

	jobs := make(chan netip.Addr)

	results := make(chan HostResult, defaultWorkers)

	var wg sync.WaitGroup

	for range defaultWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ip := range jobs {
				if err := ctx.Err(); err != nil {
					return
				}
				host, ok := scanHost(ctx, ip)
				if ok {
					results <- host
				}
			}
		}()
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

func scanHost(ctx context.Context, ip netip.Addr) (HostResult, bool) {
	var openPorts []int
	for _, port := range defaultPorts {
		if err := ctx.Err(); err != nil {
			break
		}
		if probeTCP(ctx, ip, port) {
			openPorts = append(openPorts, port)
		}
	}
	if len(openPorts) == 0 {
		return HostResult{}, false
	}
	return HostResult{IP: ip, Ports: openPorts}, true
}
