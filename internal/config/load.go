package config

import "os"

// Load builds effective config: Default → (later: file) → env.
func Load() (Config, error) {
	c := DefaultConfig()

	// TODO(stage-B): merge YAML from config file if present

	if v := os.Getenv("PACSCTL_DATA_DIR"); v != "" {
		c.DataDir = v
	}

	return c, nil
}
