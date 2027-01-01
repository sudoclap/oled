package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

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
