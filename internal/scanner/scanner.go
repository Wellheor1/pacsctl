package scanner

import (
	"context"
)

var defaultPorts = []int{22, 80, 443, 8042, 4242, 104, 11112}

func ScanSubnet(cidr string) ([]HostResult, error) {
	return ScanSubnetWithContext(context.Background(), cidr)
}

func ScanSubnetWithContext(ctx context.Context, cidr string) ([]HostResult, error) {
	ips, err := expandCIDR(cidr)
	if err != nil {
		return nil, err
	}

	var results []HostResult

	for _, ip := range ips {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		host, ok := scanHost(ctx, ip)
		if ok {
			results = append(results, host)
		}
	}
	return results, nil
}
