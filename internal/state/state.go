package state

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Settings are the user-tunable TUI preferences, persisted in the same
// file as the last-CLI state.
type Settings struct {
	// Startup controls what loads on launch: "last" restores the last
	// used CLI, "ask" opens the picker, any other value names a CLI.
	Startup        string `json:"startup"`
	Mouse          bool   `json:"mouse"`
	CopyOnSelect   bool   `json:"copyOnSelect"`
	ConfirmExecute bool   `json:"confirmExecute"`
	TailOutput     bool   `json:"tailOutput"`
}

// DefaultSettings returns the settings used when none are stored yet.
func DefaultSettings() Settings {
	return Settings{
		Startup:        "last",
		Mouse:          true,
		CopyOnSelect:   true,
		ConfirmExecute: false,
		TailOutput:     true,
	}
}

// State is the small set of TUI facts persisted across launches:
// the last CLI the user chose plus their settings.
type State struct {
	LastCLI  string   `json:"lastCLI"`
	Settings Settings `json:"settings"`
}

// Path returns the state file location. UNICLI_STATE_PATH overrides it
// (used by tests). Otherwise the OS-standard user config dir is used:
// %AppData% on Windows, ~/Library/Application Support on macOS,
// $XDG_CONFIG_HOME or ~/.config on Linux.
func Path() (string, error) {
	if p, ok := os.LookupEnv("UNICLI_STATE_PATH"); ok && strings.TrimSpace(p) != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "unicli", "state.json"), nil
}

// Load reads the state file. A missing or corrupt file yields defaults
// and no error: the TUI must always start. Stored keys override the
// defaults; missing keys keep them.
func Load() (State, error) {
	s := State{Settings: DefaultSettings()}
	p, err := Path()
	if err != nil {
		return s, err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return s, err
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return State{Settings: DefaultSettings()}, nil
	}
	s.LastCLI = strings.TrimSpace(s.LastCLI)
	if s.Startup() == "" {
		s.Settings.Startup = "last"
	}
	return s, nil
}

// Startup returns the normalized startup preference.
func (s State) Startup() string {
	return strings.TrimSpace(s.Settings.Startup)
}

// Save persists the state, creating the parent dir as needed. LastCLI
// may be empty (first run); a non-empty name must be a plain CLI name.
func Save(s State) error {
	name := strings.TrimSpace(s.LastCLI)
	if strings.ContainsAny(name, "/\\") {
		return errors.New("state: invalid CLI name")
	}
	s.LastCLI = name
	p, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0750); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, append(data, '\n'), 0600)
}

// SaveLastCLI records the CLI the user chose, keeping stored settings.
func SaveLastCLI(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("state: last CLI is empty")
	}
	s, _ := Load()
	s.LastCLI = name
	return Save(s)
}

// SaveSettings records new settings, keeping the stored last CLI.
func SaveSettings(st Settings) error {
	s, _ := Load()
	s.Settings = st
	if strings.TrimSpace(s.Settings.Startup) == "" {
		s.Settings.Startup = "last"
	}
	return Save(s)
}
