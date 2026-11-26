package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFileAndEnvOverride(t *testing.T) {
	if _, err := Load(""); !errors.Is(err, ErrEmptyPath) {
		t.Fatalf("expected ErrEmptyPath, got %v", err)
	}

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	content := []byte("server:\n  addr: 127.0.0.1:8000\napp_name: demo\n")
	if err := os.WriteFile(cfgPath, content, 0o600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}

	t.Setenv("ATREUS_APP_NAME", "overridden-demo")

	cfg, err := LoadFile(cfgPath)
	if err != nil {
		t.Fatalf("LoadFile failed: %v", err)
	}
	defer cfg.Close()

	var target struct {
		Server struct {
			Addr string `json:"addr"`
		} `json:"server"`
		AppName string `json:"app_name"`
	}
	if err := cfg.Scan(&target); err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	if target.Server.Addr != "127.0.0.1:8000" {
		t.Errorf("expected addr 127.0.0.1:8000, got %q", target.Server.Addr)
	}
	if s, err := cfg.Value("APP_NAME").String(); err != nil || s != "overridden-demo" {
		t.Errorf("expected env value overridden-demo, got %q (err=%v)", s, err)
	}
}
