package config

import "os"

// Config holds application configuration
type Config struct {
	DataFile string
	Port     int
}

// Load loads configuration from environment or defaults
func Load() *Config {
	dataFile := os.Getenv("DATA_FILE")
	if dataFile == "" {
		dataFile = "tasks.json"
	}

	return &Config{
		DataFile: dataFile,
		Port:     8080,
	}
}

