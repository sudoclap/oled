package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type appConfig struct {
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
		return appConfig{}, nil
	}
	if err != nil {
		return appConfig{}, fmt.Errorf("read configuration: %w", err)
	}
	var cfg appConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return appConfig{}, fmt.Errorf("parse configuration: %w", err)
	}
	return cfg, nil
}

func saveAppConfig(cfg appConfig) error {
	path, err := configFilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create configuration directory: %w", err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode configuration: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write configuration: %w", err)
	}
	return nil
}
