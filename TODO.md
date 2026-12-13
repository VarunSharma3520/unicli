# Package manager implementation plan

**Status:** Approved and implemented. This file records the work completed for
the eight package manager commands registered in `internal/pm/cli.go`.

## Behavior to deliver

- Use `UNICLI_REGISTRY_URL` as the base URL for the Hono registry API
  (`/index.json`, `/<name>/manifest.json`, `/<name>/ir.json`). Its default is
  `https://registry.unicli.varun.win`; an explicit empty value uses the
  repository's bundled `registry/` as the source.
- Install packages into `UNICLI_INSTALL_PATH` (default
  `$HOME/.unicli/registry/`), one directory per package. Keep an installed
  `index.json` so the TUI can list installed packages. Give installed packages
  priority over the bundled registry at runtime.
- Use `UNICLI_CACHE_PATH` (default `$HOME/.unicli/cache/`) for fetched registry
  metadata and package files. `clean` removes only cache contents.
- Accept only plain package names; reject path traversal. Limit remote response
  sizes and timeouts. Validate downloaded manifest and IR with
  `ir.ValidatePackage` before making a package visible. Check that the index,
  manifest, and requested name agree. Stage writes and replace packages only
  after validation succeeds.
- Compare **manifest package versions** for `update` and `outdated`; do not use
  the CLI version or IR schema version for these commands.

## Commands

| Command | Result |
| ------- | ------ |
| `install <name>` | Fetch or copy, validate, and install one package; report already installed packages clearly. |
| `rm <name>` | Remove only that installed IR package and refresh the installed index. |
| `update [name]` | Update one or all installed packages when the source has a newer package version. |
| `ls` | Show installed package names, versions, and descriptions. |
| `search <query>` | Search source registry names and descriptions. |
| `info <name>` | Show package metadata and whether it is installed. |
| `clean` | Clear the managed package cache. |
| `outdated` | Show installed packages with newer source versions. |

## Implementation steps

1. Add a PM manager, manifest/index parsing, local and HTTP registry readers,
   package validation, and safe filesystem operations in `internal/pm/`.
2. Pass the single `config.Load()` result from `main` into the PM. Wire each
   Cobra handler to the manager and return errors with a nonzero exit status.
3. Make the TUI's registry lookup prefer the installed package index, while
   retaining the bundled registry as an explicit offline source for PM operations.
4. Add tests using temporary directories and `httptest` for all commands,
   version checks, invalid packages, HTTP failures, and failed updates that
   must leave the installed package intact.
5. Update registry, configuration, and PM documentation. Verify with
   `go test ./...`, `go build ./...`, and `go vet ./...`.

Existing unrelated working-tree changes will be left intact.

## Verification

- `go test ./...` passed, including command wiring, local and HTTP registry
  operations, failed updates, malformed packages, and version ordering.
- `go build ./...` and `go vet ./...` passed. `./bin/unicli` was rebuilt.
