package pm

import (
	"fmt"
	"os"
	"path/filepath"
)

type OutdatedPackage struct {
	Name      string
	Installed string
	Available string
}

func (m *Manager) Outdated() ([]OutdatedPackage, error) {
	installed, err := m.List()
	if err != nil {
		return nil, err
	}
	available, err := m.SourceIndex()
	if err != nil {
		return nil, err
	}
	var outdated []OutdatedPackage
	for _, current := range installed {
		remote, ok := packageByName(available, current.Name)
		if !ok {
			continue
		}
		comparison, err := compareVersions(current.Version, remote.Version)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", current.Name, err)
		}
		if comparison < 0 {
			outdated = append(outdated, OutdatedPackage{Name: current.Name, Installed: current.Version, Available: remote.Version})
		}
	}
	return outdated, nil
}

func (m *Manager) Update(name string) (bool, error) {
	if !validName(name) {
		return false, fmt.Errorf("invalid package name %q", name)
	}
	installed, err := m.List()
	if err != nil {
		return false, err
	}
	current, ok := packageByName(installed, name)
	if !ok {
		return false, fmt.Errorf("package %q is not installed", name)
	}
	available, err := m.SourceIndex()
	if err != nil {
		return false, err
	}
	remote, ok := packageByName(available, name)
	if !ok {
		return false, fmt.Errorf("package %q not found in registry", name)
	}
	comparison, err := compareVersions(current.Version, remote.Version)
	if err != nil || comparison >= 0 {
		return false, err
	}
	stage, err := m.preparePackage(name, remote)
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(stage)
	target := filepath.Join(m.InstallDir, name)
	backup, err := os.MkdirTemp(m.InstallDir, ".update-*")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(backup)
	old := filepath.Join(backup, name)
	if err := os.Rename(target, old); err != nil {
		return false, err
	}
	if err := os.Rename(stage, target); err != nil {
		_ = os.Rename(old, target)
		return false, err
	}
	if err := m.writeInstalledIndex(); err != nil {
		_ = os.RemoveAll(target)
		_ = os.Rename(old, target)
		return false, err
	}
	return true, nil
}

func (m *Manager) UpdateAll() ([]string, error) {
	outdated, err := m.Outdated()
	if err != nil {
		return nil, err
	}
	var updated []string
	for _, p := range outdated {
		if _, err := m.Update(p.Name); err != nil {
			return updated, err
		}
		updated = append(updated, p.Name)
	}
	return updated, nil
}
