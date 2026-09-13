// Package registry discovers CLI IR packages from a local registry directory.
package registry

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Package is one CLI entry from the registry index.
type Package struct {
	Name        string
	Version     string
	Description string
	Available   bool
}

type indexFile struct {
	SchemaVersion string `json:"schemaVersion"`
	Packages []struct {
		Name        string `json:"name"`
		Version     string `json:"version"`
		Description string `json:"description"`
	} `json:"packages"`
}

// LoadIndex reads dir/index.json and marks packages that have an ir.json on disk.
func LoadIndex(dir string) ([]Package, error) {
	data, err := os.ReadFile(filepath.Join(dir, "index.json"))
	if err != nil {
		return nil, err
	}
	var idx indexFile
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, err
	}
	pkgs := make([]Package, 0, len(idx.Packages))
	for _, p := range idx.Packages {
		pkgs = append(pkgs, Package{
			Name:        p.Name,
			Version:     p.Version,
			Description: p.Description,
			Available:   dirHasIR(dir, p.Name),
		})
	}
	return pkgs, nil
}

func dirHasIndex(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "index.json"))
	return err == nil
}

func dirHasIR(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name, "ir.json"))
	return err == nil
}

// RegistryDir locates the registry: upward search from cwd, then beside the
// binary, then the user share dir. Returns "" when none is found.
func RegistryDir() string {
	if cwd, err := os.Getwd(); err == nil {
		d := cwd
		for i := 0; i < 6; i++ {
			cand := filepath.Join(d, "registry")
			if dirHasIndex(cand) {
				return cand
			}
			parent := filepath.Dir(d)
			if parent == d {
				break
			}
			d = parent
		}
	}
	if exe, err := os.Executable(); err == nil {
		d := filepath.Join(filepath.Dir(exe), "registry")
		if dirHasIndex(d) {
			return d
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		d := filepath.Join(home, ".local", "share", "unicli", "registry")
		if dirHasIndex(d) {
			return d
		}
	}
	return ""
}

