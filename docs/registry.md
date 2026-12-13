# Registry

The **UniCLI Registry** is a central repository for distributing CLI **IR packages**.

## HTTP server (Cloudflare Workers)

The Hono Worker in `worker/index.js` serves the checked-in `registry/` files
through Cloudflare's static assets binding. `npm run build` copies the registry
and the [website](site.md) into `dist/` for deployment. It exposes:

| Route | File |
| ----- | ---- |
| `GET /index.json` | `registry/index.json` |
| `GET /:name/manifest.json` | `registry/:name/manifest.json` |
| `GET /:name/ir.json` | `registry/:name/ir.json` |

Run `npm install` and `npm run dev` to serve it locally at
`http://localhost:8787`. Run `npm run deploy` after configuring Wrangler
authentication to publish the Worker. The Cloudflare configuration is in
`wrangler.jsonc`; it uploads `registry/` as static assets and routes requests
through Hono. The Go CLI uses `https://registry.unicli.varun.win` by default
for `install`, `search`, `info`, `update`, and `outdated`. Set
`UNICLI_REGISTRY_URL` to another base URL to use a different registry, or set
it to an empty string to use the bundled registry. Installed packages live in
`~/.unicli/registry/` by default and are the TUI's first choice.

It allows users to install a CLI definition with:

```bash
unicli install git
```

The registry does **not** execute commands. It only stores and distributes packages that UniCLI can install locally.

---

## Purpose

The registry provides a common place for CLI IR definitions:

```text
Registry
├── git
├── docker
├── kubectl
├── cargo
├── npm
└── terraform
```

Each package contains the information UniCLI needs to understand and render a CLI.

The overall flow is:

```text
                 Internet
                    │
                    ▼
             ┌─────────────┐
             │  Registry   │
             └──────┬──────┘
                    │
             unicli add git
                    │
                    ▼
             ┌─────────────┐
             │     PM      │
             └──────┬──────┘
                    │
                    ▼
               Local IR
                    │
                    ▼
                Runtime
```

---

# Package

A registry package represents one CLI.

A minimal package contains:

```text
git/
├── manifest.json
└── ir.json
```

### `manifest.json`

The manifest describes the package.

```json
{
  "name": "git",
  "version": "1.0.0",
  "description": "Git CLI definition",
  "ir": "ir.json"
}
```

### `ir.json`

The IR contains the actual CLI definition.

```json
{
  "schemaVersion": "1.0",
  "id": "git",
  "name": "git",
  "version": "2.51.0",
  "description": "Distributed version control system",
  "root": {
    "id": "git",
    "name": "git"
  }
}
```

The distinction is:

```text
manifest.json
    │
    └── information about the package

ir.json
    │
    └── information about the CLI
```

---

# Registry Structure

A simple registry can use a filesystem or static HTTP repository.

```text
registry/
├── index.json
│
├── git/
│   ├── manifest.json
│   └── ir.json
│
├── docker/
│   ├── manifest.json
│   └── ir.json
│
└── kubectl/
    ├── manifest.json
    └── ir.json
```

This means the registry does not initially need a complicated backend.

It can simply serve JSON files.

---

# Registry Index

`index.json` provides a list of available packages.

```json
{
  "schemaVersion": "1.0",
  "packages": [
    {
      "name": "git",
      "version": "1.0.0",
      "description": "Git CLI definition"
    },
    {
      "name": "docker",
      "version": "1.0.0",
      "description": "Docker CLI definition"
    },
    {
      "name": "kubectl",
      "version": "1.0.0",
      "description": "Kubernetes CLI definition"
    }
  ]
}
```

The package manager can use this index for:

```bash
unicli search git
```

and:

```bash
unicli ls
```

---

# Installation

When the user runs:

```bash
unicli install git
```

the Package Manager performs:

```text
unicli add git
       │
       ▼
   Registry
       │
       ▼
Find git package
       │
       ▼
Download manifest
       │
       ▼
Download IR
       │
       ▼
Validate IR
       │
       ▼
Store locally
```

The registry itself does not install anything.

The **Package Manager installs the package**.

---

# Local Installation

After installation (resolved by `internal/registry.RegistryDir`: upward
search from the working directory, then the executable dir, then
`~/.unicli/registry`):

```text
registry/
└── git/
    ├── manifest.json
    └── ir.json
```

The runtime then loads:

```text
registry/git/ir.json
```

and uses it to generate the interface.

---

# Package Manager vs Registry

These two components have different responsibilities.

| Component       | Responsibility                                     |
| --------------- | -------------------------------------------------- |
| Registry        | Store and distribute packages                      |
| Package Manager | Search, download, install, update, remove packages |
| Runtime         | Load and interpret installed IR                    |
| Executor        | Execute the actual CLI                             |

For example:

```text
Registry
   │
   │ download
   ▼
Package Manager
   │
   │ install
   ▼
Local IR
   │
   │ load
   ▼
Runtime
   │
   │ execute
   ▼
Executor
```

---

# Package Naming

The package name should normally correspond to the CLI name:

```text
git
docker
kubectl
cargo
npm
terraform
```

Installation becomes:

```bash
unicli install git
unicli install docker
unicli install kubectl
```

Avoid making the package name UI-specific.

For example, prefer:

```text
git
```

instead of:

```text
git-tui
git-web
git-gui
```

because the same IR can power all interfaces.

---

# Versions

There are three different versions that should be kept separate.

### Package version

Version of the registry package:

```text
git package: 1.2.0
```

### CLI version

Version of the actual CLI being described:

```text
Git: 2.51.0
```

### IR schema version

Version of UniCLI's IR format:

```text
IR schema: 1.0
```

For example:

```json
{
  "schemaVersion": "1.0",
  "id": "git",
  "name": "git",
  "version": "2.51.0"
}
```

while the package manifest might contain:

```json
{
  "name": "git",
  "version": "1.2.0"
}
```

---

# Updating

Users should be able to update an installed package:

```bash
unicli update git
```

The flow is:

```text
Local package
      │
      ▼
Check Registry
      │
      ▼
New version available?
      │
     Yes
      │
      ▼
Download new package
      │
      ▼
Validate
      │
      ▼
Replace local IR
```

All installed packages can eventually be updated with:

```bash
unicli update
```

---

# Removing

A package can be removed with:

```bash
unicli rm git
```

The Package Manager removes the installed package directory
(e.g. `registry/git/` for a bundled install):

Removing a package does not uninstall Git itself.

It only removes the UniCLI definition.

For example:

```text
git executable      → remains installed
git IR package      → removed
```

---

# Validation

Because packages are downloaded from the internet, the Package Manager must validate them before installation.

The installation flow should be:

```text
Download
   │
   ▼
Parse JSON
   │
   ▼
Validate manifest
   │
   ▼
Validate IR
   │
   ▼
Check schema version
   │
   ▼
Install
```

An invalid package should never become an active local IR.

---

# Registry Does Not Execute Code

The initial registry should contain **data**, not executable plugins.

For example:

```text
Allowed:

manifest.json
ir.json
documentation
metadata
```

The core idea is:

```text
Registry → data
Runtime  → interpretation
Executor → execution
```

This keeps the registry simple and makes IR packages portable.

---

# Static Registry

The first version of the registry can be completely static.

For example:

```text
registry/
├── index.json
├── git/
│   ├── manifest.json
│   └── ir.json
├── docker/
│   ├── manifest.json
│   └── ir.json
└── kubectl/
    ├── manifest.json
    └── ir.json
```

A normal HTTP server can serve these files.

No database is required initially.

This makes the registry easy to host and easy to mirror.

---

# Future Registry

The registry can eventually support:

```text
Search
Versions
Authors
Descriptions
Categories
Downloads
Checksums
Signatures
Compatibility
Aliases
Deprecation
Publishing
```

Users could eventually publish packages with something like:

```bash
unicli publish ./git
```

and discover them with:

```bash
unicli search git
```

---

# Registry Architecture

The long-term architecture can look like:

```text
                    ┌──────────────────────┐
                    │       Registry       │
                    │                      │
                    │  Index               │
                    │  Packages            │
                    │  Versions            │
                    │  Metadata            │
                    └──────────┬───────────┘
                               │
                         HTTP / API
                               │
                               ▼
                    ┌──────────────────────┐
                    │   Package Manager    │
                    └──────────┬───────────┘
                               │
                         install/update
                               │
                               ▼
                    ┌──────────────────────┐
                    │      Local IR        │
                    └──────────┬───────────┘
                               │
                               ▼
                         UniCLI Runtime
```

---

# Design Principles

### Registry is data-oriented

The registry distributes CLI definitions rather than running CLI logic.

### IR is the contract

The registry and runtime communicate through the IR schema.

### PM owns installation

The registry doesn't decide where or how packages are installed.

### Runtime owns interpretation

The runtime decides how an IR definition becomes TUI, Web, or GUI.

### Executor owns execution

The actual CLI remains responsible for performing the operation.

---

# Summary

The Registry is essentially the **package distribution layer for UniCLI's CLI IR ecosystem**.

```text
Registry
   │
   │ provides
   ▼
IR Packages
   │
   │ installed by
   ▼
Package Manager
   │
   │ stores
   ▼
Local IR
   │
   │ interpreted by
   ▼
Runtime
   │
   ├── TUI
   ├── Web
   └── GUI
          │
          ▼
      Executor
          │
          ▼
      Original CLI
```

**The registry distributes the description; UniCLI provides the interface; the original CLI performs the work.**
