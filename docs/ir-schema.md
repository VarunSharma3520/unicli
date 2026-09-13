# IR Schema

The **IR** (`ir.json`) is the contract between CLI definitions and UniCLI.
This page documents the schema as implemented in `internal/ir/types.go`
(loaded by `LoadFromDir` / `LoadFromManifest` in `internal/ir/loader.go`).
To author a new CLI definition, follow [`prompts/generate-ir.md`](../prompts/generate-ir.md).

## Top level

| Field | Type | Required | Notes |
| ----- | ---- | -------- | ----- |
| `schemaVersion` | string | yes | IR format version, e.g. `"1.0"` |
| `id` | string | yes | Machine id, e.g. `"git"` |
| `name` | string | yes | Binary invoked at execution, e.g. `"git"` |
| `description` | string | yes | Short description |
| `longDescription` | string | no | Shown on detail views |
| `metadata` | object | no | `author`, `homepage`, `documentation{url}`, `source{type,adapter}` |
| `globalOptions` | Option[] | no | Flags valid for every command |
| `environment` | EnvVar[] | no | `{name, description?, schema}` — editable on the Configure screen |
| `root` | Command | yes | Command tree root |

## Command

| Field | Type | Required | Notes |
| ----- | ---- | -------- | ----- |
| `id` | string | yes | Stable id, e.g. `"commit"` |
| `name` | string | yes | Subcommand word, e.g. `"commit"` |
| `aliases` | string[] | no | Alternate spellings |
| `description` | string | no | Shown in the command tree |
| `arguments` | Argument[] | no | Positional args, in `position` order |
| `options` | Option[] | no | Flags |
| `commands` | Command[] | no | Nested subcommands (arbitrary depth) |
| `constraints` | Constraint[] | no | `{type, targets?, description?}` |

The executed argv is the path from the root: `git remote add …`.
The root's own `name` is the binary and is not repeated as a subcommand.

## Argument

| Field | Type | Required | Notes |
| ----- | ---- | -------- | ----- |
| `id` / `name` | string | yes | `name` renders as the `<PLACEHOLDER>` |
| `description` | string | no | — |
| `required` | bool | no | Missing required args block execution with an error |
| `repeated` | bool | no | Accepts multiple values (whitespace-split, quotes respected) |
| `schema` | ValueSchema | yes | Value type |
| `position` | int | no | Ordering among sibling arguments |

## Option

| Field | Type | Required | Notes |
| ----- | ---- | -------- | ----- |
| `id` | string | yes | Stable id |
| `names` | string[] | yes | e.g. `["-m", "--message"]` — the long form is preferred when rendering |
| `description` | string | no | — |
| `valueName` | string | no | Placeholder label, e.g. `"MESSAGE"` |
| `schema` | ValueSchema | yes | `boolean` renders as a checkbox; the rest as value fields |

## ValueSchema

| Field | Type | Required | Notes |
| ----- | ---- | -------- | ----- |
| `type` | string | yes | One of the types below |
| `choices` | Choice[] | no | Required for `enum`; `{value, label?}` |
| `min` / `max` | int | no | Numeric bounds |
| `format` | string | no | Extra format hint (e.g. for dates) |
| `default` | any | no | Pre-fills the value; schema defaults are included automatically |
| `completion` | object | no | `{type, description?}` — reserved for shell completion |

| `type` | UI widget | Notes |
| ------ | --------- | ----- |
| `string` | text field | — |
| `boolean` | checkbox | On by default only if touched/default |
| `integer` | number field | — |
| `enum` | cycler | Untouched enums **without** a schema default are omitted |
| `path` / `file` / `directory` | text field | Path-flavoured strings |
| `url` | text field | URL-flavoured string |
| `date` / `duration` | text field | Format-hinted strings |
| `list` | text field | Comma/space separated values |

Untouched non-default options are excluded from the built command; validation
blocks execution when a `required` argument has no value.

## Three versions

Never conflate these:

- **Package version** (`manifest.json` → `version`): the registry package.
- **CLI version** (`ir.json` → `version`): the real CLI being described.
- **IR schema version** (`ir.json` → `schemaVersion`): the format itself.

## Registry layout

```text
registry/
├── index.json          # { schemaVersion, packages[{name, version, description}] }
├── git/
│   ├── manifest.json   # { name, version, description, ir }
│   └── ir.json
└── docker/
    ├── manifest.json
    └── ir.json
```

At runtime `internal/registry.RegistryDir()` locates it by searching upward
from the working directory, then the executable dir, then
`~/.local/share/unicli/registry`. See [Registry](registry.md) for the
distribution design and [TUI](tui.md) for how the IR is rendered.
