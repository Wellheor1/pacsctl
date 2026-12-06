package inventory

import (
	"encoding/json"
	"fmt"
	"os"
	"pacsctl/internal/scanner"
	"path/filepath"
	"time"
)

const ScanVersion = "pacsctl.scan.v1"

type ScanDocument struct {
	Version     string     `json:"version"`
	GeneratedAt time.Time  `json:"generated_at"`
	Subnet      string     `json:"subnet"`
	Hosts       []ScanHost `json:"hosts"`
}

type ScanHost struct {
	IP    string `json:"ip"`
	Ports []int  `json:"ports"`
}

func WriteScanJSON(path, subnet string, results []scanner.HostResult) error {
	hosts := make([]ScanHost, 0, len(results))
	for _, host := range results {
		hosts = append(hosts, ScanHost{
			IP:    host.IP.String(),
			Ports: append([]int(nil), host.Ports...),
		})
	}
	document := ScanDocument{
		Version:     ScanVersion,
		GeneratedAt: time.Now().UTC(),
		Subnet:      subnet,
		Hosts:       hosts,
	}
	data, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return fmt.Errorf("encode scan json: %w", err)
	}
	dir := filepath.Dir(path)
	if dir != "." {
		if err = os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create output directory: %w", err)
		}
	}
	if err = os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write scan json: %w", err)
	}
	return nil
}
