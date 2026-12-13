package pm

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testManager(t *testing.T) *Manager {
	t.Helper()
	return &Manager{
		InstallDir: filepath.Join(t.TempDir(), "installed"),
		CacheDir:   filepath.Join(t.TempDir(), "cache"),
		SourceDir:  filepath.Join("..", "..", "registry"),
		Client:     http.DefaultClient,
	}
}

func TestLocalPackageLifecycle(t *testing.T) {
	m := testManager(t)
	if packages, err := m.List(); err != nil || len(packages) != 0 {
		t.Fatalf("initial list = %v, %v", packages, err)
	}
	if matches, err := m.Search("git"); err != nil || len(matches) == 0 || matches[0].Name != "git" {
		t.Fatalf("search = %v, %v", matches, err)
	}
	if err := m.Install("git"); err != nil {
		t.Fatalf("install: %v", err)
	}
	if err := m.Install("git"); err == nil {
		t.Fatal("duplicate install succeeded")
	}
	if info, err := m.Info("git"); err != nil || !info.Installed || info.Manifest.Version != "1.0.0" {
		t.Fatalf("info = %+v, %v", info, err)
	}
	packages, err := m.List()
	if err != nil || len(packages) != 1 || packages[0].Name != "git" {
		t.Fatalf("installed list = %v, %v", packages, err)
	}
	data, err := os.ReadFile(filepath.Join(m.InstallDir, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	if indexed, err := parseIndex(data); err != nil || len(indexed) != 1 {
		t.Fatalf("installed index = %v, %v", indexed, err)
	}
	if outdated, err := m.Outdated(); err != nil || len(outdated) != 0 {
		t.Fatalf("outdated = %v, %v", outdated, err)
	}
	if updated, err := m.Update("git"); err != nil || updated {
		t.Fatalf("update unchanged = %t, %v", updated, err)
	}
	if err := m.Remove("git"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if packages, err := m.List(); err != nil || len(packages) != 0 {
		t.Fatalf("list after remove = %v, %v", packages, err)
	}
	if err := m.Remove("git"); err == nil {
		t.Fatal("removing missing package succeeded")
	}
}

func TestUpdateRejectsInvalidIRWithoutReplacingInstalled(t *testing.T) {
	m := testManager(t)
	source := t.TempDir()
	m.SourceDir = source
	writeSourcePackage(t, source, "1.0.0", false)
	if err := m.Install("git"); err != nil {
		t.Fatal(err)
	}
	writeSourcePackage(t, source, "1.1.0", true)
	if outdated, err := m.Outdated(); err != nil || len(outdated) != 1 || outdated[0].Available != "1.1.0" {
		t.Fatalf("outdated = %v, %v", outdated, err)
	}
	if _, err := m.Update("git"); err == nil {
		t.Fatal("invalid IR update succeeded")
	}
	installed, err := m.List()
	if err != nil || len(installed) != 1 || installed[0].Version != "1.0.0" {
		t.Fatalf("installed package changed after failure: %v, %v", installed, err)
	}
	writeSourcePackage(t, source, "1.1.0", false)
	if updated, err := m.Update("git"); err != nil || !updated {
		t.Fatalf("update = %t, %v", updated, err)
	}
	installed, err = m.List()
	if err != nil || installed[0].Version != "1.1.0" {
		t.Fatalf("installed = %v, %v", installed, err)
	}
	writeSourcePackage(t, source, "1.2.0", false)
	if updated, err := m.UpdateAll(); err != nil || len(updated) != 1 || updated[0] != "git" {
		t.Fatalf("update all = %v, %v", updated, err)
	}
	installed, err = m.List()
	if err != nil || installed[0].Version != "1.2.0" {
		t.Fatalf("installed after update all = %v, %v", installed, err)
	}
}

func writeSourcePackage(t *testing.T, dir, version string, brokenIR bool) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "git"), 0750); err != nil {
		t.Fatal(err)
	}
	indexData, _ := json.Marshal(index{SchemaVersion: "1.0", Packages: []Package{{Name: "git", Version: version, Description: "Git CLI definition"}}})
	manifestData, _ := json.Marshal(Manifest{Name: "git", Version: version, Description: "Git CLI definition", IR: "ir.json"})
	irData, err := os.ReadFile(filepath.Join("..", "..", "registry", "git", "ir.json"))
	if err != nil {
		t.Fatal(err)
	}
	if brokenIR {
		irData = []byte(`{"schemaVersion":"1.0","id":"git"}`)
	}
	for file, data := range map[string][]byte{
		"index.json":        indexData,
		"git/manifest.json": manifestData,
		"git/ir.json":       irData,
	} {
		if err := os.WriteFile(filepath.Join(dir, file), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRemoteSourceAndCache(t *testing.T) {
	m := testManager(t)
	server := httptest.NewServer(http.FileServer(http.Dir(m.SourceDir)))
	defer server.Close()
	u, _ := url.Parse(server.URL)
	m.SourceURL = u
	if err := m.Install("git"); err != nil {
		t.Fatalf("remote install: %v", err)
	}
	for _, file := range []string{"index.json", "git/manifest.json", "git/ir.json"} {
		if _, err := os.Stat(filepath.Join(m.CacheDir, file)); err != nil {
			t.Fatalf("cache %s: %v", file, err)
		}
	}
	if err := m.Clean(); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(m.CacheDir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("cache after clean = %v, %v", entries, err)
	}
	if _, err := os.Stat(filepath.Join(m.InstallDir, "git", "ir.json")); err != nil {
		t.Fatalf("clean removed installed package: %v", err)
	}
}

func TestRemoteSourceFailures(t *testing.T) {
	m := testManager(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/index.json" {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	u, _ := url.Parse(server.URL)
	m.SourceURL = u
	if err := m.Install("git"); err == nil || !strings.Contains(err.Error(), "HTTP 503") {
		t.Fatalf("install error = %v, want HTTP 503", err)
	}
	if packages, err := m.List(); err != nil || len(packages) != 0 {
		t.Fatalf("failed download installed packages: %v, %v", packages, err)
	}
	oversized := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(bytes.Repeat([]byte("x"), maxRegistryFile+1))
	}))
	defer oversized.Close()
	m.SourceURL, _ = url.Parse(oversized.URL)
	if _, err := m.SourceIndex(); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("oversized response error = %v", err)
	}
}

func TestRejectsBadNamesAndIndex(t *testing.T) {
	m := testManager(t)
	for _, name := range []string{"../git", "A", "x/y"} {
		if err := m.Install(name); err == nil {
			t.Errorf("installed invalid name %q", name)
		}
	}
	if _, err := parseIndex([]byte(`{"schemaVersion":"1.0","packages":[{"name":"../git","version":"1.0.0"}]}`)); err == nil {
		t.Fatal("accepted path traversal in index")
	}
	if _, err := compareVersions("1.0.0", "1.1.0"); err != nil {
		t.Fatal(err)
	}
	if n, _ := compareVersions("1.0.0-beta.2", "1.0.0-beta.10"); n >= 0 {
		t.Fatal("prerelease version order is wrong")
	}
	if n, _ := compareVersions("1.0.0", "1.0.0-beta"); n <= 0 {
		t.Fatal("stable release should be newer")
	}
	if _, err := compareVersions("bad", "1.0.0"); err == nil {
		t.Fatal("accepted invalid version")
	}
	if _, err := compareVersions("1.0.0-01", "1.0.0"); err == nil {
		t.Fatal("accepted invalid numeric prerelease")
	}
	if n, err := compareVersions("1.0.18446744073709551616", "1.0.9"); err != nil || n <= 0 {
		t.Fatalf("large version order = %d, %v", n, err)
	}
	if !strings.Contains((&Manager{InstallDir: "/", CacheDir: "/"}).Clean().Error(), "contains package data") {
		t.Fatal("clean did not protect install directory")
	}
}
