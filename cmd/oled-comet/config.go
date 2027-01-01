package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

const currentConfigVersion = 2
const maxConfigBytes = 16 * 1024

func validateIdentity(id string) error {
	kind, value, ok := strings.Cut(id, ":")
	if !ok || (kind != "PATH" && kind != "EDID" && kind != "GDI") ||
		strings.TrimSpace(value) == "" || len(value) > 512 || !utf8.ValidString(id) || strings.IndexFunc(id, unicode.IsControl) >= 0 {
		return fmt.Errorf("invalid monitor identity")
	}
	return nil
}

type appConfig struct {
	preferences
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
	return filepath.Join(base, configDirectory, "config.json"), nil
}

func loadAppConfig() (appConfig, error) {
	path, err := configFilePath()
	if err != nil {
		return appConfig{}, err
	}
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return appConfig{Version: currentConfigVersion, preferences: defaults()}, nil
	}
	if err != nil {
		return appConfig{}, fmt.Errorf("read configuration: %w", err)
	}

	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxConfigBytes+1))
	if err != nil {
		return appConfig{}, fmt.Errorf("read configuration: %w", err)
	}
	if len(data) > maxConfigBytes || !utf8.Valid(data) {
		return appConfig{}, fmt.Errorf("expected UTF-8 configuration up to 16 KiB")
	}
	cfg := appConfig{preferences: defaults()}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return appConfig{}, fmt.Errorf("parse configuration: %w", err)
	}
	if decoder.Decode(&struct{}{}) != io.EOF {
		return appConfig{}, fmt.Errorf("unexpected data after configuration")
	}
	if err := validateIdentity(cfg.MonitorIdentity); err != nil {
		return appConfig{}, err
	}
	if cfg.Version < 0 {
		return appConfig{}, fmt.Errorf("invalid configuration version")
	}
	if cfg.Version > currentConfigVersion {
		return appConfig{}, fmt.Errorf("configuration version %d is newer than this OLED Comet build supports", cfg.Version)
	}
	if err := cfg.preferences.validate(); err != nil {
		return appConfig{}, err
	}
	cfg.Version = currentConfigVersion
	return cfg, nil
}

// saveAppConfig replaces the configuration through a temporary file in the same
// directory, so an interrupted write does not leave a partially written JSON file.
func saveAppConfig(cfg appConfig) error {
	if err := cfg.preferences.validate(); err != nil {
		return err
	}
	if err := validateIdentity(cfg.MonitorIdentity); err != nil {
		return err
	}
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
