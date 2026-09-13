package config

import (
	"os"
	"path/filepath"
	"testing"
)

func unsetVars(t *testing.T, keys ...string) {
	t.Helper()
	for _, k := range keys {
		if v, ok := os.LookupEnv(k); ok {
			v := v
			t.Cleanup(func() { os.Setenv(k, v) })
		} else {
			t.Cleanup(func() { os.Unsetenv(k) })
		}
		os.Unsetenv(k)
	}
}

func loadWithHome(t *testing.T, home string) []Env {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("UNICLI_REGISTRY_URL", "https://example.com")
	unsetVars(t, "UNICLI_LOG_LEVEL", "UNICLI_CONFIG_PATH", "UNICLI_CACHE_PATH", "UNICLI_INSTALL_PATH")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return cfg
}

func findEnv(cfg []Env, key string) Env {
	for _, e := range cfg {
		if e.Key == key {
			return e
		}
	}
	return Env{}
}

func TestLoadCreatesConfigFile(t *testing.T) {
	cfg := loadWithHome(t, t.TempDir())
	e := findEnv(cfg, "UNICLI_CONFIG_PATH")
	if e.Value == "" {
		t.Fatal("ConfigPath is empty")
	}
	if base := filepath.Base(e.Value); base != "uncli.conf" {
		t.Fatalf("ConfigPath base = %q", base)
	}
	if _, err := os.Stat(e.Value); err != nil {
		t.Fatalf("config file not created: %v", err)
	}
}

func TestLoadHasAllKeys(t *testing.T) {
	cfg := loadWithHome(t, t.TempDir())
	for _, key := range []string{
		"UNICLI_REGISTRY_URL",
		"UNICLI_CONFIG_PATH",
		"UNICLI_CACHE_PATH",
		"UNICLI_INSTALL_PATH",
		"UNICLI_LOG_LEVEL",
	} {
		if e := findEnv(cfg, key); e.Key == "" {
			t.Fatalf("missing entry for %s", key)
		}
	}
}

func TestLoadEnvOverrideWins(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("UNICLI_LOG_LEVEL", "debug")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if e := findEnv(cfg, "UNICLI_LOG_LEVEL"); e.Value != "debug" {
		t.Fatalf("LogLevel = %q, want debug", e.Value)
	}
}

func TestLoadRequiredMissingErrors(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("UNICLI_REGISTRY_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for empty required UNICLI_REGISTRY_URL")
	}
}
