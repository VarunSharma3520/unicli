# AGENTS.md

UniCLI (module `github.com/VarunSharma3520/unicli`) is a Go 1.25 CLI runtime that renders interactive TUI interfaces for existing command-line tools from JSON "IR" definitions. `README.md` is a stub — `docs/arch.md` and `docs/registry.md` are the authoritative design docs. Read them before implementing PM/runtime/registry features.

## Commands

```bash
make build      # builds ./bin/unicli (gitignored)
make run        # build + run with no args (launches TUI)
make run-help   # build + ./bin/unicli --help
go build ./... && go vet ./...   # verification: build + vet pass is the current bar
```

- The Makefile builds the explicit file path `./cmd/unicli/main.go`, not the package; either works.
- **No tests, CI, or linter config exist yet.** `go test ./...` runs nothing. New tests should be standard `*_test.go` in the same package.
- `docker-compose.yaml` provides a golang:1.25 dev container with the repo mounted at `/app` and a cached go-mod volume: `docker compose run unicli` for a containerized shell.

## Entry point and execution flow

`cmd/unicli/main.go` is the single entrypoint:

1. `config.Load()` runs first and exits on error — config is process-global, loaded before anything else.
2. **No args → TUI** (`tui.Run()`); **any args → cobra** package-manager commands. Both paths exist in `main()`, so behavior bifurcates on `len(os.Args) == 1`.
3. PM subcommands are registered via `pm.Commands()` (`internal/pm/cli.go`) — add new subcommands there, not directly to the root command.

## Config (`internal/config/config.go`)

- All settings come from env vars, defined in the `Config` slice. Add new settings there. Precedence: env var → default `Value` → `DefaultValue`. Required keys fail `Load()`.
- Keys: `UNICLI_REGISTRY_URL`, `UNICLI_CONFIG_PATH`, `UNICLI_CACHE_PATH`, `UNICLI_INSTALL_PATH`, `UNICLI_LOG_LEVEL`.
- `Load()` has side effects: creates `~/.unicli/uncli.conf` (the filename retains the existing `uncli.conf` spelling), `~/.unicli/cache/`, and `~/.unicli/registry/` (directories mode 0750).
- `UNICLI_REGISTRY_URL` defaults to `https://registry.unicli.varun.win`; PM fetches the Hono registry HTTP routes. Set it to an empty string to use the bundled `registry/` instead.
- Last-used CLI + user settings persist in `internal/state/state.go` as `{"lastCLI": ..., "settings": {"startup": "last"|"ask"|<name>, "mouse": true, "copyOnSelect": true, "confirmExecute": false, "tailOutput": true}}` at `~/.unicli/state.json` (override: `UNICLI_STATE_PATH`); missing/corrupt state falls back to defaults silently, saves are best-effort. `SaveLastCLI`/`SaveSettings` load-merge-save so neither clobbers the other. Settings screen edits rows live via `MsgSettingsChanged`; model applies them (mouse mode, `clipboard.AutoCopy` gate on drag-copy only, command `Confirm` routes run through Preview, result `Tail`).
- The returned `[]Env` slice is the lookup mechanism (match by `Key`); `main` currently discards it, so thread it explicitly where needed rather than re-calling `Load()`.

## Architecture: IR-driven runtime

Core principle (`docs/arch.md`): the code must never special-case a CLI (git, docker...). Everything consumes the **IR** (`schemaVersion`, commands, options, `ValueSchema`, constraints):

- `Registry` (static JSON files) → `PM` (install/update/remove IR packages) → local IR → `Runtime` (interpret IR) → `TUI`/Web/GUI renderers → `Executor` (spawns the real CLI).
- `registry/` is the reference static registry: `index.json` + `<name>/{manifest.json,ir.json}` (git, docker, kubectl, nmap, aws, gh examples). Use these as the schema contract for parsing/validation.
- New IR packages are authored via the LLM prompt in `prompts/generate-ir.md` (placeholders `{{CLI_NAME}}`/`{{BINARY}}`/`{{CLI_VERSION}}`, full schema + ground-truth and validation rules). Validate output with `go run ./cmd/valid_ir registry/<name>` (checker: `internal/ir/validate.go`) before wiring into `registry/index.json`.
- Three distinct versions exist: package version (manifest), CLI version (ir.json `version`), IR schema version (`schemaVersion`) — do not conflate them.
- Local IR registry defaults to `~/.unicli/registry/`; `UNICLI_INSTALL_PATH` can override the PM install target.

## Implementation status

- `internal/pm/cli.go` wires install/rm/update/ls/search/info/clean/outdated to `internal/pm/` manager logic. Packages are validated before installation; installed metadata lives in `UNICLI_INSTALL_PATH/index.json`.
- TUI: all **6 screens are wired** (Home, Settings, Command, Configure, Preview, Result). IR loading (`internal/ir/types.go` + `loader.go`, `LoadFromDir`/`LoadFromManifest` against `examples/registry/`) and real execution (`internal/runtime/executor.go` via `os/exec`) are implemented. Screen transitions use message types in `tui/views/messages.go` (`MsgRunCommand`/`MsgConfigure`/`MsgPreview`/`MsgExecute`/`MsgResult`, plus `MsgHome`/`MsgSettings`/`MsgBack` for navigation). The `Model.Update` must return the sub-model's `tea.Cmd` or transitions never fire. `esc` navigates back (Home, or Command screen with state kept from Preview/Result); only `q`/`ctrl+c` quit.
- TUI components (`header`, `footer`, `command_list`, `option_list`, `command_line`, `search`) all use **value receivers** and return `tea.View` via `tea.NewView(...)` — Bubble Tea v2 value semantics. Nested renders use `.View().Content` to extract the string.

## Website and registry Worker

- `site/index.html`, `site/download.html`, and `site/site.css` are the editable website files. Do not generate page markup in JavaScript.
- `npm run build` copies `site/` and `registry/` into ignored `dist/`, which is the single Cloudflare static assets directory. `worker/index.js` uses Hono to route the website on `unicli.varun.win` and JSON API on `registry.unicli.varun.win`.
- `npm test` builds assets and checks Worker routes; `npm run deploy` rebuilds and deploys. No prebuilt release binaries exist yet, so the download page offers source build instructions.

## TUI conventions (`internal/tui`)

- Framework is **Bubble Tea v2**, imported as `charm.land/bubbletea/v2` — NOT the old `github.com/charmbracelet/bubbletea/v2` path. Use the `charm.land` import.
- Screens follow a fixed pattern: a `Screen` enum in `model.go` + a model per screen in `tui/views/`. A screen is wired in **three places** in `model.go` (the `Update` switch, the `View` switch, and the model fields) — keep all three in sync when adding screens.
- Global quit keys (`q`, `ctrl+c`) are handled centrally in `model.go`'s `Update`, not per-view. Don't duplicate them in view models.
- Navigation: vim keys (`j`/`k`) plus arrows; `enter` selects; helper text goes at the bottom of each view.
