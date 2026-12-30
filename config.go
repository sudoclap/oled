package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const currentConfigVersion = 1

type appConfig struct {
	Version         int    `json:"version"`
	MonitorIdentity string `json:"monitor_identity"`
}

func configFilePath() (string, error) {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		var err error
		base, err = os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("locate per-user configuration directory: %w", err)
		}
	}
	return filepath.Join(base, "OLED", "config.json"), nil
}

func loadAppConfig() (appConfig, error) {
	path, err := configFilePath()
	if err != nil {
		return appConfig{}, err
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return appConfig{Version: currentConfigVersion}, nil
	}
	if err != nil {
		return appConfig{}, fmt.Errorf("read configuration: %w", err)
	}

	var cfg appConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return appConfig{}, fmt.Errorf("parse configuration: %w", err)
	}
	if cfg.Version > currentConfigVersion {
		return appConfig{}, fmt.Errorf("configuration version %d is newer than this OLED build supports", cfg.Version)
	}
	if cfg.Version == 0 {
		// Version zero is the original v0.1.x format. It remains readable.
		cfg.Version = currentConfigVersion
	}
	return cfg, nil
}

// saveAppConfig replaces the configuration through a temporary file in the same
// directory, so an interrupted write does not leave a partially written JSON file.
func saveAppConfig(cfg appConfig) error {
	path, err := configFilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create configuration directory: %w", err)
	}

	cfg.Version = currentConfigVersion
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode configuration: %w", err)
	}
	data = append(data, '\n')

	temp, err := os.CreateTemp(filepath.Dir(path), ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary configuration: %w", err)
	}
	tempName := temp.Name()
	defer os.Remove(tempName)

	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		return fmt.Errorf("write temporary configuration: %w", err)
	}
	if err := temp.Sync(); err != nil {
		_ = temp.Close()
		return fmt.Errorf("flush temporary configuration: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("close temporary configuration: %w", err)
	}
	if err := os.Rename(tempName, path); err != nil {
		return fmt.Errorf("replace configuration: %w", err)
	}
	return nil
}
