package config

type Config struct {
	DataDir     string `yaml:"data_dir" json:"data_dir"`
	ScanWorkers int    `yaml:"scan_workers" json:"scan_workers"`
}

// Default is used when no file and no env overrides.
func DefaultConfig() Config {
	return Config{
		DataDir:     "var",
		ScanWorkers: 50,
	}
}
