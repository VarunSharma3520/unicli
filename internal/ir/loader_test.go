package ir

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFromDirGit(t *testing.T) {
	ir, err := LoadFromDir("../../registry/git")
	if err != nil {
		t.Fatalf("LoadFromDir: %v", err)
	}
	if ir.Name != "git" {
		t.Fatalf("Name = %q", ir.Name)
	}
	if ir.Root == nil {
		t.Fatal("Root is nil")
	}
	if len(ir.Root.Commands) == 0 {
		t.Fatal("git root has no commands")
	}
}

func TestLoadFromDirMissing(t *testing.T) {
	if _, err := LoadFromDir(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("expected error for missing dir")
	}
}

func TestLoadFromDirBadJSON(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ir.json"), []byte("{bad"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFromDir(dir); err == nil {
		t.Fatal("expected error for malformed ir.json")
	}
}
