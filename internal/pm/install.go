package pm

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/VarunSharma3520/unicli/internal/ir"
)

func (m *Manager) preparePackage(name string, listed Package) (string, error) {
	manifestData, err := m.readSource(name + "/manifest.json")
	if err != nil {
		return "", err
	}
	manifest, err := parseManifest(manifestData, name)
	if err != nil {
		return "", err
	}
	if manifest.Version != listed.Version {
		return "", fmt.Errorf("index and manifest versions differ for %q", name)
	}
	irData, err := m.readSource(name + "/ir.json")
	if err != nil {
		return "", err
	}
	var metadata struct {
		SchemaVersion string `json:"schemaVersion"`
		ID            string `json:"id"`
	}
	if err := json.Unmarshal(irData, &metadata); err != nil {
		return "", err
	}
	if metadata.SchemaVersion != "1.0" || metadata.ID != name {
		return "", fmt.Errorf("unsupported schema or mismatched IR ID for %q", name)
	}
	if err := os.MkdirAll(m.InstallDir, 0750); err != nil {
		return "", err
	}
	stage, err := os.MkdirTemp(m.InstallDir, ".stage-*")
	if err != nil {
		return "", err
	}
	for file, data := range map[string][]byte{"manifest.json": manifestData, "ir.json": irData} {
		if err := os.WriteFile(filepath.Join(stage, file), data, 0600); err != nil {
			os.RemoveAll(stage)
			return "", err
		}
	}
	for _, issue := range ir.ValidatePackage(stage) {
		if !issue.Warning {
			os.RemoveAll(stage)
			return "", fmt.Errorf("invalid %s: %s", name, issue.String())
		}
	}
	return stage, nil
}

func (m *Manager) Install(name string) error {
	if !validName(name) {
		return fmt.Errorf("invalid package name %q", name)
	}
	installed, err := m.List()
	if err != nil {
		return err
	}
	if _, ok := packageByName(installed, name); ok {
		return fmt.Errorf("package %q is already installed", name)
	}
	packages, err := m.SourceIndex()
	if err != nil {
		return err
	}
	listed, ok := packageByName(packages, name)
	if !ok {
		return fmt.Errorf("package %q not found in registry", name)
	}
	stage, err := m.preparePackage(name, listed)
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	target := filepath.Join(m.InstallDir, name)
	if _, err := os.Lstat(target); err == nil {
		return fmt.Errorf("path for package %q already exists", name)
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(stage, target); err != nil {
		return err
	}
	if err := m.writeInstalledIndex(); err != nil {
		_ = os.RemoveAll(target)
		return err
	}
	return nil
}
