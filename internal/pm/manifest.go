package pm

import (
	"encoding/json"
	"fmt"
)

type Manifest struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	IR          string `json:"ir"`
	Author      string `json:"author,omitempty"`
}

func parseManifest(data []byte, name string) (Manifest, error) {
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return manifest, fmt.Errorf("invalid manifest: %w", err)
	}
	if manifest.Name != name || manifest.Version == "" || manifest.Description == "" || manifest.IR != "ir.json" {
		return manifest, fmt.Errorf("invalid manifest for %q", name)
	}
	if _, err := compareVersions(manifest.Version, manifest.Version); err != nil {
		return manifest, err
	}
	return manifest, nil
}
