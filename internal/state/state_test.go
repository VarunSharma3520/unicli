package state

import (
	"os"
	"path/filepath"
	"testing"
)

func tempPath(t *testing.T) string {
	t.Helper()
	t.Setenv("UNICLI_STATE_PATH", filepath.Join(t.TempDir(), "state.json"))
	p, err := Path()
	if err != nil {
		t.Fatalf("Path: %v", err)
	}
	return p
}

func TestDefaultPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("UNICLI_STATE_PATH", "")
	got, err := Path()
	if err != nil {
		t.Fatalf("Path: %v", err)
	}
	want := filepath.Join(home, ".unicli", "state.json")
	if got != want {
		t.Fatalf("Path = %q, want %q", got, want)
	}
}

func TestRoundTrip(t *testing.T) {
	tempPath(t)
	if err := SaveLastCLI("docker"); err != nil {
		t.Fatalf("save: %v", err)
	}
	s, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if s.LastCLI != "docker" {
		t.Fatalf("last = %q, want docker", s.LastCLI)
	}
}

func TestMissingFileLoadsEmpty(t *testing.T) {
	tempPath(t)
	s, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if s.LastCLI != "" {
		t.Fatalf("last = %q, want empty", s.LastCLI)
	}
}

func TestCorruptFileLoadsEmpty(t *testing.T) {
	p := tempPath(t)
	if err := os.WriteFile(p, []byte("{oops"), 0600); err != nil {
		t.Fatalf("write: %v", err)
	}
	s, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if s.LastCLI != "" {
		t.Fatalf("last = %q, want empty", s.LastCLI)
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	tempPath(t)
	want := Settings{Startup: "docker", Mouse: false, CopyOnSelect: false, ConfirmExecute: true, TailOutput: false}
	if err := SaveSettings(want); err != nil {
		t.Fatalf("save: %v", err)
	}
	s, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if s.Settings != want {
		t.Fatalf("settings = %+v, want %+v", s.Settings, want)
	}
}

func TestMissingFileLoadsDefaults(t *testing.T) {
	tempPath(t)
	s, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if s.Settings != DefaultSettings() {
		t.Fatalf("settings = %+v, want defaults %+v", s.Settings, DefaultSettings())
	}
}

func TestSaveLastCLIKeepsSettings(t *testing.T) {
	tempPath(t)
	st := DefaultSettings()
	st.Mouse = false
	if err := SaveSettings(st); err != nil {
		t.Fatalf("save settings: %v", err)
	}
	if err := SaveLastCLI("git"); err != nil {
		t.Fatalf("save last: %v", err)
	}
	s, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if s.LastCLI != "git" {
		t.Fatalf("last = %q, want git", s.LastCLI)
	}
	if s.Settings.Mouse {
		t.Fatal("settings were clobbered by SaveLastCLI")
	}
}

func TestSaveSettingsKeepsLastCLI(t *testing.T) {
	tempPath(t)
	if err := SaveLastCLI("docker"); err != nil {
		t.Fatalf("save last: %v", err)
	}
	st := DefaultSettings()
	st.ConfirmExecute = true
	if err := SaveSettings(st); err != nil {
		t.Fatalf("save settings: %v", err)
	}
	s, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if s.LastCLI != "docker" {
		t.Fatalf("last = %q, want docker", s.LastCLI)
	}
	if !s.Settings.ConfirmExecute {
		t.Fatal("confirmExecute not persisted")
	}
}

func TestSaveRejectsBadNames(t *testing.T) {
	tempPath(t)
	for _, name := range []string{"", "  ", "../x", "a/b"} {
		if err := SaveLastCLI(name); err == nil {
			t.Fatalf("saved bad name %q", name)
		}
	}
}

func TestStateFileMode(t *testing.T) {
	p := tempPath(t)
	if err := SaveLastCLI("git"); err != nil {
		t.Fatalf("save: %v", err)
	}
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if fi.Mode().Perm() != 0600 {
		t.Fatalf("mode = %o, want 600", fi.Mode().Perm())
	}
}
