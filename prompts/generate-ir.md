# Generate a UniCLI IR definition for a CLI

You are generating a JSON **IR (Intermediate Representation)** file that lets UniCLI
render an interactive TUI for an existing command-line tool. The TUI executes the
real CLI underneath — the IR only describes its interface. Never invent flags the
CLI does not have; use the CLI's `--help` output and man pages as ground truth.

Target CLI: **{{CLI_NAME}}** (binary name: `{{BINARY}}`, version: {{CLI_VERSION}})

## Output files

1. `ir.json` — the IR definition (schema below).
2. `manifest.json` — the package manifest:
   ```json
   {
     "name": "{{CLI_NAME}}",
     "version": "1.0.0",
     "description": "One-line description of the CLI",
     "ir": "ir.json"
   }
   ```

Reference examples live in `registry/git/` and `registry/docker/` — match their shape exactly.

## IR schema (`ir.json`)

```json
{
  "schemaVersion": "1.0",
  "id": "{{cli-id}}",
  "name": "{{BINARY}}",
  "version": "{{CLI_VERSION}}",
  "description": "Short description",
  "longDescription": "Longer description (optional)",
  "globalOptions": [ "<Option>" ],
  "environment": [ { "name": "VAR", "description": "...", "schema": { "type": "string" } } ],
  "root": { "<Command>" }
}
```

### Command

```json
{
  "id": "unique-id",
  "name": "status",
  "aliases": ["st"],
  "description": "What this command does",
  "arguments": [ "<Argument>" ],
  "options": [ "<Option>" ],
  "commands": [ "<Command, recursive>" ]
}
```

- `id`: lowercase slug, unique across the whole file (e.g. `remote-add`).
- `name`: the exact subcommand token typed on the command line.
- Nested subcommands go in `commands` recursively (`git remote add` = root → `remote` → `add`).
- Leaf commands that just run with no subcommand still need a `Command` entry.

### Argument (positional)

```json
{
  "id": "path",
  "name": "path",
  "description": "...",
  "required": true,
  "repeated": false,
  "position": 0,
  "schema": { "type": "string" }
}
```

- `position` is 0-based order on the command line.
- `repeated: true` for variadic positionals (`<file>...`) — values are space-separated, quote multi-word values.

### Option (flag)

```json
{
  "id": "short",
  "names": ["-s", "--short"],
  "description": "...",
  "valueName": "MODE",
  "schema": { "type": "boolean" }
}
```

- `names`: every alias, short and long. The TUI prefers the `--long` form when executing.
- `valueName` only for options taking a value (omit for booleans).

### ValueSchema `type`

One of: `string`, `boolean`, `integer`, `path`, `file`, `directory`, `url`,
`enum`, `date`, `duration`, `list`.

- `enum` MUST include `choices`: `[{"value": "short", "label": "Short output"}]`.
  Add `default` with the exact default value when the CLI documents one.
- `integer` may include `min` / `max` / `default`.
- `boolean` options take no value; `boolean` positionals are rare — avoid them.

## Rules

1. **Three versions stay separate**: package version (`manifest.json`), CLI version
   (`ir.json` `version`), IR schema version (`schemaVersion`). Do not conflate them.
2. Cover the most-used ~10–20 commands first; skip obscure plumbing unless asked.
3. Every `names` entry must be a real flag. Every command must exist in the CLI.
4. Mark truly required positionals `required: true`; when in doubt, leave optional.
5. Environment variables the CLI respects (e.g. `DOCKER_HOST`, `GIT_EDITOR`) go in
   top-level `environment`, not as options.
6. Output ONLY the two JSON files (plus a one-line summary each). No explanations.
7. Validate before returning: valid JSON, unique `id`s, `position`s sequential from 0,
   enum `default` matches one of its `choices`.

## Validation checklist (apply to your own output)

- [ ] `ir.json` parses as JSON and has `schemaVersion`, `id`, `name`, `version`, `root`
- [ ] All `id`s unique; `names` arrays non-empty; no comma-joined `"--a,--b"` entries
- [ ] Nested paths correct (`commands` recursion matches real `cli a b` invocation)
- [ ] Enums have `choices`; documented defaults present as `default`
- [ ] `manifest.json` has `name`, `version`, `description`, `ir: "ir.json"`
