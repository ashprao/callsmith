// Package persistence handles local storage of application state for Callsmith.
// All files are written to os.UserConfigDir()/callsmith/. Credentials and
// secrets are never persisted to disk.
package persistence

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const appDirName = "callsmith"

// AppConfig holds the non-sensitive application settings that are remembered
// between launches. It intentionally contains no credential fields.
type AppConfig struct {
	Version        int    `json:"version"`
	LastAuthMode   string `json:"last_auth_mode"`
	LastAWSProfile string `json:"last_aws_profile"`
	LastAWSRegion  string `json:"last_aws_region"`
	LastAWSService string `json:"last_aws_service"`
}

// configDefaults returns a sensible default AppConfig for first-run.
func configDefaults() *AppConfig {
	return &AppConfig{
		Version:        1,
		LastAuthMode:   "none",
		LastAWSService: "execute-api",
	}
}

// LoadConfig reads AppConfig from disk. If the file does not exist or cannot be
// parsed, it returns the defaults rather than an error.
func LoadConfig() (*AppConfig, error) {
	path, err := configPath()
	if err != nil {
		return configDefaults(), nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return configDefaults(), nil
		}
		return configDefaults(), fmt.Errorf("read config file: %w", err)
	}

	cfg := configDefaults()
	if err := json.Unmarshal(data, cfg); err != nil {
		return configDefaults(), fmt.Errorf("parse config file: %w", err)
	}
	return cfg, nil
}

// SaveConfig writes cfg to disk, creating the directory if needed.
func SaveConfig(cfg *AppConfig) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write config file: %w", err)
	}
	return nil
}

// configPath returns the absolute path for the config file.
func configPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate config dir: %w", err)
	}
	return filepath.Join(base, appDirName, "config.json"), nil
}
