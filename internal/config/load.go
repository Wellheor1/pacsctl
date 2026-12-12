package config

import "os"

// Load builds effective config: Default → (later: file) → env.
func Load() (Config, error) {
	defaultConfig := DefaultConfig()

	if v := os.Getenv("PACSCTL_DATA_DIR"); v != "" {
		defaultConfig.DataDir = v
	}

	return defaultConfig, nil
}
