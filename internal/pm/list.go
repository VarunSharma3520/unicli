package pm

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

func (m *Manager) List() ([]Package, error) {
	entries, err := os.ReadDir(m.InstallDir)
	if os.IsNotExist(err) {
		return []Package{}, nil
	}
	if err != nil {
		return nil, err
	}
	packages := make([]Package, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() || !validName(entry.Name()) {
			continue
		}
		name := entry.Name()
		data, err := os.ReadFile(filepath.Join(m.InstallDir, name, "manifest.json"))
		if err != nil {
			return nil, fmt.Errorf("installed package %s: %w", name, err)
		}
		manifest, err := parseManifest(data, name)
		if err != nil {
			return nil, err
		}
		if _, err := os.Stat(filepath.Join(m.InstallDir, name, "ir.json")); err != nil {
			return nil, fmt.Errorf("installed package %s: %w", name, err)
		}
		packages = append(packages, Package{Name: name, Version: manifest.Version, Description: manifest.Description})
	}
	sort.Slice(packages, func(i, j int) bool { return packages[i].Name < packages[j].Name })
	return packages, nil
}

func (m *Manager) writeInstalledIndex() error {
	packages, err := m.List()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(index{SchemaVersion: "1.0", Packages: packages}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(m.InstallDir, 0750); err != nil {
		return err
	}
	file, err := os.CreateTemp(m.InstallDir, ".index-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(append(data, '\n')); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), filepath.Join(m.InstallDir, "index.json"))
}
