package registry

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/VarunSharma3520/unicli/internal/ir"
)

func TestLoadIndex(t *testing.T) {
	pkgs, err := LoadIndex("../../registry")
	if err != nil {
		t.Fatalf("load index: %v", err)
	}
	if len(pkgs) != 6 {
		t.Fatalf("got %d packages, want 6", len(pkgs))
	}
	byName := map[string]Package{}
	for _, p := range pkgs {
		byName[p.Name] = p
	}
	for _, n := range []string{"git", "docker", "kubectl", "nmap", "aws", "gh"} {
		if !byName[n].Available {
			t.Errorf("%s should be available", n)
		}
	}
	if byName["git"].Description == "" {
		t.Error("git missing description")
	}
}

func TestRegistryDirFindsRepoRoot(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("UNICLI_INSTALL_PATH", "")
	dir := RegistryDir()
	if dir == "" {
		t.Fatal("RegistryDir found nothing")
	}
	pkgs, err := LoadIndex(dir)
	if err != nil || len(pkgs) == 0 {
		t.Fatalf("dir %q unusable: %v", dir, err)
	}
}

func TestRegistryDirPrefersInstalled(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("UNICLI_INSTALL_PATH", dir)
	if err := os.WriteFile(filepath.Join(dir, "index.json"), []byte(`{"schemaVersion":"1.0","packages":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if got := RegistryDir(); got != dir {
		t.Fatalf("RegistryDir = %q, want %q", got, dir)
	}
}

func TestEveryAvailableIRLoads(t *testing.T) {
	pkgs, err := LoadIndex("../../registry")
	if err != nil {
		t.Fatalf("load index: %v", err)
	}
	for _, p := range pkgs {
		if !p.Available {
			continue
		}
		loaded, err := ir.LoadFromDir(filepath.Join("../../registry", p.Name))
		if err != nil {
			t.Errorf("%s: load: %v", p.Name, err)
			continue
		}
		if loaded.Root == nil || len(loaded.Root.Commands) == 0 {
			t.Errorf("%s: empty command tree", p.Name)
		}
	}
}
