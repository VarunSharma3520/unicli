# TUI

The **TUI** is the implemented UniCLI interface: a Bubble Tea v2 terminal app
that renders any CLI from its [IR](ir-schema.md). It contains no CLI-specific
knowledge — everything on screen comes from the loaded `ir.json`.

Run it with no arguments (any arguments invoke the PM command stubs instead):

```bash
make run        # build + launch TUI
./bin/unicli    # launch directly
```

## Screens

```text
Home ──► CLI picker ──► Commands ──► Preview ──► Result
  │           │              │
  │           │              ├──► Arguments (tab: switch panel)
  │           │              └──► Configure (env vars)
  │           └──► Configure / Preview / Settings
  └──► Settings
```

| Screen | Purpose |
| ------ | ------- |
| Home | Neovim-style landing: Continue with last CLI, Choose CLI, Configure, Preview, Settings |
| CLI picker | Numbered list of every registry package; unavailable ones show `(not installed)` |
| Commands | Searchable command tree (left) + arguments/options detail (right, `tab` switches) |
| Configure | Edit the IR's environment variables before running |
| Preview | Full command line, editable inline (`e`), `enter` executes |
| Result | Scrollable output with exit badge and run duration; `r` reruns, `x` cancels a running command |
| Settings | Editable preferences, persisted (see below) |
| Help overlay | Full keymap, searchable |

## Keys and mouse

Footers show only the essentials. Press **`?`** anywhere for the full searchable
keymap (`esc` closes). Core habits:

- `enter` runs the highlighted command directly; `tab` selects it for configuring
- `/` searches the command tree; `h`/`esc` goes back; `q` quits
- `y` copies the preview/output to the clipboard (OSC 52)
- Mouse: click selects, double-click runs, checkboxes toggle on click,
  drag-select copies text, right-click pastes, wheel scrolls lists and output
  (use Shift+drag to select text in your terminal)

## Settings

Edited on the Settings screen, applied live, persisted in the state file:

| Setting | Default | Effect |
| ------- | ------- | ------ |
| Startup CLI | `last` | What loads on launch: `last`, `ask` (picker), or a CLI name |
| Mouse support | on | Terminal mouse mode (click/scroll/drag) |
| Copy on select | on | Drag-release auto-copies |
| Confirm before execute | off | Runs route through Preview first |
| Tail output | on | Result view follows live command output |

## State file

Last-used CLI + settings persist as JSON via `os.UserConfigDir()`:

- Linux: `~/.config/unicli/state.json` (`$XDG_CONFIG_HOME` respected)
- macOS: `~/Library/Application Support/unicli/state.json`
- Windows: `%AppData%\unicli\state.json`

`UNICLI_STATE_PATH` overrides the location. A missing or corrupt file falls
back to defaults silently; saves are best-effort and never block the TUI.

## Configuration (env vars)

| Variable | Default | Purpose |
| -------- | ------- | ------- |
| `UNICLI_REGISTRY_URL` | placeholder | Remote registry (not yet used) |
| `UNICLI_CONFIG_PATH` | `~/.config/unicli/uncli.conf` | Local config file |
| `UNICLI_CACHE_PATH` | `~/.cache/unicli/` | Cache dir |
| `UNICLI_INSTALL_PATH` | `~/.local/share/unicli` | PM install target |
| `UNICLI_LOG_LEVEL` | (unset) | Log verbosity |

Also see [Registry](registry.md) for package layout and
[Architecture](arch.md) for the overall design.
