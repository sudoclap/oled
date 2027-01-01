package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveConfigWritesVersionedFileAtomically(t *testing.T) {
	root := t.TempDir()
	t.Setenv("LOCALAPPDATA", root)

	if err := saveAppConfig(appConfig{preferences: defaults(), MonitorIdentity: "PATH:monitor-a"}); err != nil {
		t.Fatalf("saveAppConfig() error = %v", err)
	}
	path := filepath.Join(root, "OLED Comet", "config.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	var got appConfig
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("config JSON is invalid: %v", err)
	}
	if got.Version != currentConfigVersion || got.MonitorIdentity != "PATH:monitor-a" {
		t.Fatalf("unexpected config: %+v", got)
	}
}

func TestLoadLegacyConfig(t *testing.T) {
	root := t.TempDir()
	t.Setenv("LOCALAPPDATA", root)
	path := filepath.Join(root, "OLED Comet", "config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"monitor_identity":"PATH:legacy"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := loadAppConfig()
	if err != nil {
		t.Fatalf("loadAppConfig() error = %v", err)
	}
	if got.Version != currentConfigVersion || got.MonitorIdentity != "PATH:legacy" {
		t.Fatalf("legacy config was not upgraded in memory: %+v", got)
	}
}

func TestLoadRejectsFutureConfigVersion(t *testing.T) {
	root := t.TempDir()
	t.Setenv("LOCALAPPDATA", root)
	path := filepath.Join(root, "OLED Comet", "config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"version":999,"monitor_identity":"PATH:future"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadAppConfig(); err == nil {
		t.Fatal("loadAppConfig() accepted a future configuration version")
	}
}

func TestSaveConfigReplacesExistingFileAndLeavesNoTemporaryFile(t *testing.T) {
	root := t.TempDir()
	t.Setenv("LOCALAPPDATA", root)

	if err := saveAppConfig(appConfig{preferences: defaults(), MonitorIdentity: "PATH:old"}); err != nil {
		t.Fatalf("initial saveAppConfig() error = %v", err)
	}
	if err := saveAppConfig(appConfig{preferences: defaults(), MonitorIdentity: "PATH:new"}); err != nil {
		t.Fatalf("replacement saveAppConfig() error = %v", err)
	}
	got, err := loadAppConfig()
	if err != nil {
		t.Fatalf("loadAppConfig() error = %v", err)
	}
	if got.MonitorIdentity != "PATH:new" {
		t.Fatalf("config identity = %q, want replacement value", got.MonitorIdentity)
	}

	matches, err := filepath.Glob(filepath.Join(root, "OLED Comet", ".config-*.tmp"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("temporary config files were left behind: %v", matches)
	}
}

func TestConfigLimits(t *testing.T) {
	root := t.TempDir()
	t.Setenv("LOCALAPPDATA", root)
	path, _ := configFilePath()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	valid := []byte(`{"version":1,"monitor_identity":"PATH:abcd"}`)
	boundary := append(valid, bytes.Repeat([]byte(" "), maxConfigBytes-len(valid))...)
	if err := os.WriteFile(path, boundary, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadAppConfig(); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		"oversized":         append(boundary, ' '),
		"unknown field":     []byte(`{"monitor_identity":"PATH:a","extra":1}`),
		"trailing object":   append(valid, '{', '}'),
		"bad version":       []byte(`{"version":-1,"monitor_identity":"PATH:a"}`),
		"missing identity":  []byte(`{}`),
		"invalid prefix":    []byte(`{"monitor_identity":"OTHER:a"}`),
		"control character": []byte(`{"monitor_identity":"PATH:a\u0000b"}`),
		"malformed":         []byte(`{"version":`),
		"invalid utf8":      append(valid, 255),
	} {
		t.Run(name, func(t *testing.T) {
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := loadAppConfig(); err == nil {
				t.Fatal("accepted invalid file")
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(after, data) {
				t.Fatal("invalid file changed")
			}
		})
	}
}

func TestIdentityCompatibility(t *testing.T) {
	for _, id := range []string{`PATH:\\?\display#monitor`, `GDI:\\.\display1`, `EDID:ABCD:1234:\\.\display2`} {
		if err := validateIdentity(id); err != nil {
			t.Error(err)
		}
	}
}

func TestOldFileIsIgnoredAndPreserved(t *testing.T) {
	root := filepath.Join(t.TempDir(), "User with spaces", "Øystein")
	t.Setenv("LOCALAPPDATA", root)
	old := filepath.Join(root, "OLED", "config.json")
	original := []byte(`{"version":1,"monitor_identity":"PATH:old"}`)
	if err := os.MkdirAll(filepath.Dir(old), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, original, 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadAppConfig()
	if err != nil || cfg.MonitorIdentity != "" {
		t.Fatal(cfg, err)
	}
	path := filepath.Join(root, "OLED Comet", "config.json")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("unexpected initial write")
	}
	cfg.MonitorIdentity = "PATH:new"
	if err := saveAppConfig(cfg); err != nil {
		t.Fatal(err)
	}
	cfg, err = loadAppConfig()
	if err != nil || cfg.MonitorIdentity != "PATH:new" {
		t.Fatal(cfg, err)
	}
	if got, err := os.ReadFile(old); err != nil || !bytes.Equal(got, original) {
		t.Fatal("old file changed")
	}
}
