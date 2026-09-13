package ir

import (
	"os"
	"path/filepath"
	"testing"
)

func writePkg(t *testing.T, manifest, irJSON string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "x") // match manifest name "x"
	if err := os.MkdirAll(dir, 0750); err != nil {
		t.Fatal(err)
	}
	if manifest != "" {
		if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(manifest), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if irJSON != "" {
		if err := os.WriteFile(filepath.Join(dir, "ir.json"), []byte(irJSON), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func countIssues(issues []Issue) (errs, warns int) {
	for _, is := range issues {
		if is.Warning {
			warns++
		} else {
			errs++
		}
	}
	return errs, warns
}

const goodManifest = `{"name":"x","version":"1.0.0","description":"d","ir":"ir.json"}`
const goodIR = `{"id":"x","name":"x","description":"d","schemaVersion":"1.0",
"root":{"id":"x.root","name":"x","commands":[
{"id":"x.run","name":"run","arguments":[{"id":"x.run.t","name":"target","schema":{"type":"string"},"required":true}],
"options":[{"id":"x.run.detach","names":["-d","--detach"],"schema":{"type":"boolean"}},
{"id":"x.run.mode","names":["--mode"],"valueName":"MODE","schema":{"type":"enum","choices":[{"value":"a"},{"value":"b"}],"default":"b"}},
{"id":"x.run.n","names":["-n"],"valueName":"N","schema":{"type":"integer","default":3}}]}]}}`

func TestValidateGoodPackage(t *testing.T) {
	errs, warns := countIssues(ValidatePackage(writePkg(t, goodManifest, goodIR)))
	if errs != 0 || warns != 0 {
		t.Fatalf("got %d errors %d warnings, want clean", errs, warns)
	}
}

func TestValidateMissingManifest(t *testing.T) {
	errs, _ := countIssues(ValidatePackage(writePkg(t, "", goodIR)))
	if errs == 0 {
		t.Fatal("expected error for missing manifest")
	}
}

func TestValidateBadJSON(t *testing.T) {
	errs, _ := countIssues(ValidatePackage(writePkg(t, goodManifest, "{nope")))
	if errs == 0 {
		t.Fatal("expected error for bad ir json")
	}
}

func TestValidateSemanticErrors(t *testing.T) {
	irJSON := `{"id":"x","name":"x","description":"d","schemaVersion":"1.0",
"root":{"id":"x.root","name":"x","commands":[
{"id":"x.run","name":"run","options":[
{"id":"x.run.dup","names":["--foo"],"schema":{"type":"boolean"}},
{"id":"x.run.dup","names":["bare"],"schema":{"type":"weird"}},
{"id":"x.run.mode","names":["--mode"],"valueName":"M","schema":{"type":"enum","choices":[{"value":"a"}],"default":"zzz"}},
{"id":"x.run.n","names":["-n"],"valueName":"N","schema":{"type":"integer","default":"three"}},
{"id":"x.run.empty","names":[],"schema":{"type":"boolean"}}]}]}}`
	errs, _ := countIssues(ValidatePackage(writePkg(t, goodManifest, irJSON)))
	// dup id, bare flag, unknown type, enum default, integer default, no names = 6
	if errs != 6 {
		for _, is := range ValidatePackage(writePkg(t, goodManifest, irJSON)) {
			t.Log(is.String())
		}
		t.Fatalf("got %d errors, want 6", errs)
	}
}

func TestValidateMissingTopFields(t *testing.T) {
	errs, _ := countIssues(ValidatePackage(writePkg(t,
		`{"name":"","version":"","description":"","ir":"ir.json"}`,
		`{"schemaVersion":"1.0","root":{"id":"r","name":"r"}}`)))
	if errs < 5 { // 3 manifest + id + name + description
		t.Fatalf("got %d errors, want at least 5", errs)
	}
}
