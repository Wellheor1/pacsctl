package cli

import (
	"pacsctl/internal/config"
	"path/filepath"
)

func resolveScanOutputPath(cfg config.Config, userOutputFile string) string {
	if userOutputFile != "" {
		return filepath.Clean(userOutputFile)
	}
	return cfg.ScanJSONPath()
}
