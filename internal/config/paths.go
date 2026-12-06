package config

import "path/filepath"

func (c Config) ScanJSONPath() string {
	return filepath.Join(c.DataDir, "scan.json")
}
