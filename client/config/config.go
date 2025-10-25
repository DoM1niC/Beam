package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	ServerURL      string `json:"server_url"`
	InstallPath    string `json:"install_path"`
	AutoUpdate     bool   `json:"auto_update"`
	UpdateInterval int    `json:"update_interval"` // seconds
	BandwidthLimit int64  `json:"bandwidth_limit"` // bytes per second, 0 = unlimited
	Language       string `json:"language"`        // UI language: "de" or "en"
}

func Load(configPath string) (*Config, error) {
	// Default config
	defaultConfig := &Config{
		ServerURL:      "http://localhost:8080",
		InstallPath:    "./BeamApps",
		AutoUpdate:     true,
		UpdateInterval: 3600,
		Language:       "de", // Default to German
	}

	// Check if config exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		// Create config with defaults
		if err := Save(configPath, defaultConfig); err != nil {
			return nil, err
		}
		return defaultConfig, nil
	}

	// Load existing config
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func Save(configPath string, config *Config) error {
	// Ensure directory exists
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}
