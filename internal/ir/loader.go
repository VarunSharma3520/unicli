package ir

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func LoadFromDir(dir string) (*IR, error) {
	irPath := filepath.Join(dir, "ir.json")
	data, err := os.ReadFile(irPath)
	if err != nil {
		return nil, fmt.Errorf("read ir.json: %w", err)
	}
	var ir IR
	if err := json.Unmarshal(data, &ir); err != nil {
		return nil, fmt.Errorf("parse ir.json: %w", err)
	}
	if ir.Root == nil {
		return nil, fmt.Errorf("ir.json missing root command")
	}
	return &ir, nil
}

func LoadFromManifest(dir string) (*IR, error) {
	manifestPath := filepath.Join(dir, "manifest.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("read manifest.json: %w", err)
	}
	var manifest struct {
		IR string `json:"ir"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("parse manifest.json: %w", err)
	}
	if manifest.IR == "" {
		return nil, fmt.Errorf("manifest.json missing ir field")
	}
	return LoadFromDir(filepath.Join(dir, manifest.IR))
}
