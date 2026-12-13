package pm

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/VarunSharma3520/unicli/internal/config"
	"github.com/VarunSharma3520/unicli/internal/registry"
)

type Manager struct {
	InstallDir string
	CacheDir   string
	SourceDir  string
	SourceURL  *url.URL
	Client     *http.Client
}

type Package struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
}

type index struct {
	SchemaVersion string    `json:"schemaVersion"`
	Packages      []Package `json:"packages"`
}

var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

func validName(name string) bool { return namePattern.MatchString(name) }

func New(settings []config.Env) (*Manager, error) {
	m := &Manager{SourceDir: registry.BundledDir(), Client: &http.Client{Timeout: 10 * time.Second}}
	for _, setting := range settings {
		switch setting.Key {
		case "UNICLI_REGISTRY_URL":
			if strings.TrimSpace(setting.Value) != "" {
				u, err := url.Parse(setting.Value)
				if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
					return nil, fmt.Errorf("invalid UNICLI_REGISTRY_URL %q", setting.Value)
				}
				u.Path = strings.TrimRight(u.Path, "/")
				m.SourceURL = u
			}
		case "UNICLI_INSTALL_PATH":
			m.InstallDir = setting.Value
		case "UNICLI_CACHE_PATH":
			m.CacheDir = setting.Value
		}
	}
	if m.InstallDir == "" || m.CacheDir == "" {
		return nil, errors.New("package manager needs install and cache paths")
	}
	m.InstallDir = filepath.Clean(m.InstallDir)
	m.CacheDir = filepath.Clean(m.CacheDir)
	return m, nil
}

func parseIndex(data []byte) ([]Package, error) {
	var idx index
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, fmt.Errorf("invalid registry index: %w", err)
	}
	if idx.SchemaVersion != "1.0" {
		return nil, fmt.Errorf("unsupported registry schema %q", idx.SchemaVersion)
	}
	seen := make(map[string]bool)
	for _, p := range idx.Packages {
		if !validName(p.Name) || seen[p.Name] {
			return nil, fmt.Errorf("invalid or duplicate package %q in index", p.Name)
		}
		if _, err := compareVersions(p.Version, p.Version); err != nil {
			return nil, fmt.Errorf("package %q: %w", p.Name, err)
		}
		seen[p.Name] = true
	}
	return idx.Packages, nil
}

func (m *Manager) SourceIndex() ([]Package, error) {
	data, err := m.readSource("index.json")
	if err != nil {
		return nil, err
	}
	return parseIndex(data)
}

func packageByName(packages []Package, name string) (Package, bool) {
	for _, p := range packages {
		if p.Name == name {
			return p, true
		}
	}
	return Package{}, false
}

func (m *Manager) Clean() error {
	info, err := os.Lstat(m.CacheDir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("cache path is not a directory")
	}
	for _, protected := range []string{m.InstallDir, m.SourceDir} {
		if protected == "" {
			continue
		}
		rel, err := filepath.Rel(m.CacheDir, protected)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			return fmt.Errorf("cache path contains package data")
		}
	}
	entries, err := os.ReadDir(m.CacheDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := os.RemoveAll(filepath.Join(m.CacheDir, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}
