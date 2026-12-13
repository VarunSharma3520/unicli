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
	home := t.TempDir()
	cfg := loadWithHome(t, home)
	e := findEnv(cfg, "UNICLI_CONFIG_PATH")
	if want := filepath.Join(home, ".unicli", "uncli.conf"); e.Value != want {
		t.Fatalf("ConfigPath = %q, want %q", e.Value, want)
	}
	if _, err := os.Stat(e.Value); err != nil {
		t.Fatalf("config file not created: %v", err)
	}
}

func TestLoadCreatesCacheAndRegistryDirs(t *testing.T) {
	home := t.TempDir()
	cfg := loadWithHome(t, home)
	for key, dir := range map[string]string{
		"UNICLI_CACHE_PATH":   "cache",
		"UNICLI_INSTALL_PATH": "registry",
	} {
		want := filepath.Join(home, ".unicli", dir)
		if got := findEnv(cfg, key).Value; got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
		if info, err := os.Stat(want); err != nil || !info.IsDir() {
			t.Errorf("%s directory missing: %v", key, err)
		}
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

func TestLoadUsesHostedRegistryByDefault(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	unsetVars(t, "UNICLI_REGISTRY_URL")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := findEnv(cfg, "UNICLI_REGISTRY_URL").Value; got != "https://registry.unicli.varun.win" {
		t.Fatalf("registry URL = %q, want hosted registry", got)
	}
}

func TestLoadAllowsBundledRegistryOverride(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("UNICLI_REGISTRY_URL", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := findEnv(cfg, "UNICLI_REGISTRY_URL").Value; got != "" {
		t.Fatalf("registry URL = %q, want empty", got)
	}
}
