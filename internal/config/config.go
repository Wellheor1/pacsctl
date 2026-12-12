package config

import "time"

type Config struct {
	DataDir         string        `yaml:"data_dir" json:"data_dir"`
	ScanTimeout     time.Duration `yaml:"scan_timeout" json:"scan_timeout"`
	ScanDialTimeout time.Duration `yaml:"scan_dialer" json:"scan_dialer"`
	ScanWorkers     int           `yaml:"scan_workers" json:"scan_workers"`
	ScanPorts       []int         `yaml:"scan_ports" json:"scan_ports"`
}

// Default is used when no file and no env overrides.
func DefaultConfig() Config {
	return Config{
		DataDir:         "var",
		ScanTimeout:     10 * time.Minute,
		ScanDialTimeout: 2 * time.Second,
		ScanWorkers:     50,
		ScanPorts:       []int{22, 8042, 4242, 104, 11112},
	}
}
