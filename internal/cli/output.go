package cli

import (
	"path/filepath"

	"pacsctl/internal/datadir"
)

func resolveScanOutputPath(userOutputFile string) string {
	if userOutputFile != "" {
		return filepath.Clean(userOutputFile)
	}
	return datadir.ScanJSON
}
