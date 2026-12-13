package pm

import "fmt"

type PackageInfo struct {
	Manifest  Manifest
	Installed bool
}

func (m *Manager) Info(name string) (PackageInfo, error) {
	if !validName(name) {
		return PackageInfo{}, fmt.Errorf("invalid package name %q", name)
	}
	installed, err := m.List()
	if err != nil {
		return PackageInfo{}, err
	}
	_, hasInstalled := packageByName(installed, name)
	idx, err := m.SourceIndex()
	if err != nil {
		return PackageInfo{}, err
	}
	listed, ok := packageByName(idx, name)
	if !ok {
		return PackageInfo{}, fmt.Errorf("package %q not found in registry", name)
	}
	data, err := m.readSource(name + "/manifest.json")
	if err != nil {
		return PackageInfo{}, err
	}
	manifest, err := parseManifest(data, name)
	if err != nil {
		return PackageInfo{}, err
	}
	if manifest.Version != listed.Version {
		return PackageInfo{}, fmt.Errorf("index and manifest versions differ for %q", name)
	}
	return PackageInfo{Manifest: manifest, Installed: hasInstalled}, nil
}
