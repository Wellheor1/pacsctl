package cli

import (
	"fmt"
	"path/filepath"
	"time"
)

func resolveScanOutputPath(userOutputFile string) string {
	if userOutputFile != "" {
		return filepath.Clean(userOutputFile)
	}
	return fmt.Sprintf("pacsctl-scan-result-%s.json", time.Now().Format("2006-01-02_15-04-05"))
}
