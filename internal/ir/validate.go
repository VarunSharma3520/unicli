package ir

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Issue is a single validation finding. Warning=true does not fail validation.
type Issue struct {
	File    string // manifest.json or the ir filename
	Where   string // command path like "ec2 > start-instances", may be empty
	Msg     string
	Warning bool
}

func (i Issue) String() string {
	loc := i.File
	if i.Where != "" {
		loc += ": " + i.Where
	}
	if i.Warning {
		return loc + ": warning: " + i.Msg
	}
	return loc + ": " + i.Msg
}

var knownTypes = map[string]bool{
	"string": true, "boolean": true, "integer": true, "path": true,
	"file": true, "directory": true, "url": true, "enum": true,
	"date": true, "duration": true, "list": true,
}

// ValidatePackage checks a package directory (manifest.json + ir file).
// It returns all findings; errors fail, warnings do not.
func ValidatePackage(dir string) []Issue {
	var out []Issue
	errf := func(where, format string, args ...interface{}) {
		out = append(out, Issue{File: "manifest.json", Where: where, Msg: fmt.Sprintf(format, args...)})
	}

	mdata, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return []Issue{{File: "manifest.json", Msg: "cannot read manifest.json: " + err.Error()}}
	}
	var manifest struct {
		Name        string `json:"name"`
		Version     string `json:"version"`
		Description string `json:"description"`
		IR          string `json:"ir"`
	}
	if err := json.Unmarshal(mdata, &manifest); err != nil {
		return []Issue{{File: "manifest.json", Msg: "invalid JSON: " + err.Error()}}
	}
	if manifest.Name == "" {
		errf("", "missing required field %q", "name")
	}
	if manifest.Version == "" {
		errf("", "missing required field %q", "version")
	}
	if manifest.Description == "" {
		errf("", "missing required field %q", "description")
	}
	if manifest.IR == "" {
		errf("", "missing required field %q", "ir")
		return out
	}
	if manifest.Name != "" && manifest.Name != filepath.Base(dir) {
		out = append(out, Issue{File: "manifest.json", Msg: fmt.Sprintf("warning: name %q does not match directory %q", manifest.Name, filepath.Base(dir)), Warning: true})
	}

	irFile := manifest.IR
	idata, err := os.ReadFile(filepath.Join(dir, irFile))
	if err != nil {
		out = append(out, Issue{File: "manifest.json", Msg: "cannot read ir file " + irFile + ": " + err.Error()})
		return out
	}
	var parsed IR
	if err := json.Unmarshal(idata, &parsed); err != nil {
		out = append(out, Issue{File: irFile, Msg: "invalid JSON: " + err.Error()})
		return out
	}

	add := func(where, format string, args ...interface{}) {
		out = append(out, Issue{File: irFile, Where: where, Msg: fmt.Sprintf(format, args...)})
	}
	warn := func(where, format string, args ...interface{}) {
		out = append(out, Issue{File: irFile, Where: where, Msg: fmt.Sprintf(format, args...), Warning: true})
	}

	schemaVer := schemaVersionOf(idata)
	if schemaVer == "" {
		add("", "missing required field \"schemaVersion\"")
	} else if schemaVer != "1.0" {
		warn("", "schemaVersion %q is not 1.0; fields may be ignored", schemaVer)
	}
	if parsed.ID == "" {
		add("", "missing required field \"id\"")
	}
	if parsed.Name == "" {
		add("", "missing required field \"name\"")
	}
	if parsed.Description == "" {
		add("", "missing required field \"description\"")
	}
	if parsed.Root == nil {
		add("", "missing required field \"root\"")
		return out
	}

	seen := map[string]string{} // id -> where first seen
	claimID := func(id, where string) {
		if id == "" {
			return
		}
		if first, dup := seen[id]; dup {
			add(where, "duplicate id %q (first seen at %q)", id, first)
			return
		}
		seen[id] = where
	}

	for _, opt := range parsed.GlobalOptions {
		checkOption(opt, "(global)", claimID, add, warn)
	}
	for _, env := range parsed.Environment {
		if env.Name == "" {
			add("(environment)", "env var missing name")
		}
		if !knownTypes[env.Schema.Type] {
			add("(environment)", "env var %q has unknown type %q", env.Name, env.Schema.Type)
		}
	}

	var walk func(c *Command, trail string)
	walk = func(c *Command, trail string) {
		where := c.Name
		if trail != "" {
			where = trail + " > " + c.Name
		}
		if c.ID == "" {
			add(where, "command missing id")
		}
		claimID(c.ID, where)
		if c.Name == "" {
			add(where, "command missing name")
		}
		positions := map[int]string{}
		for _, a := range c.Arguments {
			awhere := where + " arg " + a.Name
			if a.ID == "" {
				add(awhere, "argument missing id")
			}
			claimID(a.ID, awhere)
			if a.Name == "" {
				add(where, "argument missing name")
			}
			if !knownTypes[a.Schema.Type] {
				add(awhere, "unknown schema type %q", a.Schema.Type)
			}
			if a.Position != 0 {
				if first, dup := positions[a.Position]; dup {
					add(awhere, "duplicate position %d (also used by %q)", a.Position, first)
				} else {
					positions[a.Position] = a.Name
				}
			}
		}
		for _, opt := range c.Options {
			checkOption(opt, where, claimID, add, warn)
		}
		for i := range c.Commands {
			walk(&c.Commands[i], where)
		}
	}
	walk(parsed.Root, "")

	return out
}

func checkOption(opt Option, where string, claimID func(string, string), add, warn func(string, string, ...interface{})) {
	owhere := where + " option " + strings.Join(opt.Names, ",")
	if owhere == where+" option " {
		owhere = where + " option ?"
	}
	if opt.ID == "" {
		add(owhere, "option missing id")
	}
	claimID(opt.ID, owhere)
	if len(opt.Names) == 0 {
		add(owhere, "option has no names")
	}
	for _, n := range opt.Names {
		if !strings.HasPrefix(n, "-") {
			add(owhere, "flag name %q must start with -", n)
		}
	}
	if !knownTypes[opt.Schema.Type] {
		add(owhere, "unknown schema type %q", opt.Schema.Type)
		return
	}
	switch opt.Schema.Type {
	case "enum":
		if len(opt.Schema.Choices) == 0 {
			add(owhere, "enum has no choices")
			return
		}
		if opt.Schema.Default != nil {
			dv, ok := opt.Schema.Default.(string)
			if !ok {
				add(owhere, "enum default must be a string")
				return
			}
			found := false
			for _, ch := range opt.Schema.Choices {
				if ch.Value == dv {
					found = true
					break
				}
			}
			if !found {
				add(owhere, "enum default %q is not one of the choices", dv)
			}
		}
	case "integer":
		if opt.Schema.Default != nil {
			if _, ok := opt.Schema.Default.(float64); !ok {
				add(owhere, "integer default must be a number")
			}
		}
	}
	if opt.Schema.Type != "boolean" && opt.ValueName == "" {
		warn(owhere, "value-taking option has no valueName")
	}
}

func schemaVersionOf(data []byte) string {
	var probe struct {
		SchemaVersion string `json:"schemaVersion"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return ""
	}
	return probe.SchemaVersion
}
