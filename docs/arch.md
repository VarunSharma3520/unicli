# Architecture

**UniCLI** is an interactive interface runtime for existing command-line tools. Instead of implementing every CLI directly, UniCLI uses a universal **Intermediate Representation (IR)** that describes a CLI's commands, arguments, options, constraints, examples, and other metadata.

The architecture separates **CLI definitions**, **interface rendering**, and **command execution**.

```text
                         Internet
                            │
                            ▼
                     ┌─────────────┐
                     │  Registry   │
                     │  IR Packages│
                     └──────┬──────┘
                            │
                     unicli install git
                            │
                            ▼
                     ┌─────────────┐
                     │     PM      │
                     │Package Mgr  │
                     └──────┬──────┘
                            │
                       installs IR
                            │
                            ▼
                     ┌─────────────┐
                     │  Local IR   │
                     │     git     │
                     └──────┬──────┘
                            │
                            ▼
                     ┌─────────────┐
                     │   Runtime   │
                     └──────┬──────┘
                            │
              ┌─────────────┼─────────────┐
              ▼             ▼             ▼
            ┌────┐       ┌─────┐       ┌─────┐
            │ TUI│       │ Web │       │ GUI │
            └──┬─┘       └──┬──┘       └──┬──┘
               │            │             │
               └────────────┼─────────────┘
                            ▼
                     ┌─────────────┐
                     │  Executor   │
                     └──────┬──────┘
                            │
                            ▼
                           Git
```

---

## Overview

UniCLI has five major parts:

1. **Registry** — hosts installable CLI IR packages.
2. **Package Manager (PM)** — downloads and manages IR packages.
3. **Local IR** — stores the installed CLI definitions.
4. **Runtime** — interprets the IR and provides an interactive interface.
5. **Executor** — converts user actions into real CLI process executions.

The key principle is:

> **UniCLI does not need to understand every CLI. It only needs to understand the IR.**

This allows the same runtime to support many different command-line applications.

---

# 1. Registry

The **Registry** is a remote catalog of CLI IR packages.

It is similar in concept to a package registry, but instead of distributing application binaries or libraries, it distributes **CLI definitions**.

For example:

```text
Registry
├── git
├── docker
├── kubectl
├── cargo
├── npm
└── terraform
```

A package contains the IR required for UniCLI to understand a CLI.

For example:

```text
git/
├── manifest.json
└── ir.json
```

The registry does not execute commands.

Its responsibility is simply:

```text
store → index → distribute
```

---

# 2. Package Manager

The **Package Manager (PM)** manages CLI IR packages.

The user interacts with it through commands such as:

```bash
unicli install git
unicli rm git
unicli update git
unicli ls
unicli search git
unicli info git
```

For example:

```bash
unicli install git
```

performs approximately:

```text
unicli install git
       │
       ▼
find "git" in registry
       │
       ▼
download package
       │
       ▼
validate IR
       │
       ▼
store locally
```

The PM is responsible for:

* downloading packages
* installing packages
* removing packages
* updating packages
* checking versions
* validating IR
* maintaining local package metadata
* interacting with the registry
* managing the local cache

The PM does **not** render the UI and does **not** execute Git commands.

---

# 3. Local IR

Once an IR package is installed, it is stored locally.

For example (the runtime locates `registry/` by searching upward from the
working directory, then the executable dir, then
`~/.unicli/registry` — see `internal/registry.RegistryDir`):

```text
registry/
└── git/
    ├── manifest.json
    └── ir.json
```

The local IR becomes the runtime's source of truth.

The runtime doesn't need to know:

```text
"this is Git"
```

in a special way.

It simply reads:

```text
git/ir.json
```

and interprets the definition.

This is the important abstraction:

```text
                 IR
                  │
        ┌─────────┼─────────┐
        ▼         ▼         ▼
       TUI       Web       GUI
```

The interfaces consume the same representation.

---

# 4. Intermediate Representation

The **IR** is the central data model of UniCLI.

It describes what a CLI looks like without depending on a particular UI.

Conceptually:

```text
CLI
├── metadata
├── commands
│   ├── arguments
│   ├── options
│   ├── constraints
│   ├── examples
│   └── documentation
├── environment
└── ...
```

For example, a simplified Git definition could describe:

```text
git
├── status
├── add
├── commit
│   ├── -m
│   ├── --amend
│   └── --no-edit
├── push
├── pull
├── branch
└── log
```

The IR describes the structure and semantics of these commands.

It does **not** describe how they should look.

For example, the IR should not say:

```text
put this button at x=20
```

Instead it says:

```text
there is an option called --amend
```

The TUI, Web UI, or GUI decides how that should be represented.

---

# 5. Runtime

The **Runtime** is responsible for interpreting the installed IR.

It sits between the IR and the user interfaces.

```text
Local IR
   │
   ▼
Runtime
   │
   ├── TUI
   ├── Web
   └── GUI
```

The runtime understands things such as:

* command hierarchy
* arguments
* options
* types
* choices
* defaults
* constraints
* environment variables
* completion
* examples

For example, if the IR contains:

```json
{
  "names": ["-m", "--message"],
  "schema": {
    "type": "string"
  },
  "valueName": "MESSAGE"
}
```

the runtime knows that the UI needs to collect a string value for the `--message` option.

---

# 6. TUI

The **TUI** provides a terminal-based interactive interface.

Instead of requiring the user to remember:

```bash
git commit -m "message" --amend
```

UniCLI can expose:

```text
┌─────────────────────────────────────┐
│ Git → Commit                        │
├─────────────────────────────────────┤
│                                     │
│ Message: [_______________________]  │
│                                     │
│ ☑ Amend                             │
│ ☐ No Edit                           │
│                                     │
│              [ Execute ]            │
│                                     │
└─────────────────────────────────────┘
```

The TUI is generated from the IR.

It should not contain Git-specific knowledge.

---

# 7. Web

The same IR can be rendered as a web interface.

```text
                    IR
                     │
                     ▼
                  Runtime
                     │
                     ▼
                    Web
                     │
                     ▼
              Browser Interface
```

The Web UI might provide:

```text
Git
 ├── Status
 ├── Commit
 ├── Branch
 ├── Push
 └── Pull
```

The important property is that the Web UI uses the **same IR** as the TUI.

Therefore:

```text
             ┌────── TUI
             │
IR ─ Runtime ├────── Web
             │
             └────── GUI
```

There is no need to create a separate Git implementation for each interface.

---

# 8. GUI

The GUI is another possible renderer for the same IR.

It could eventually provide native desktop components such as:

```text
Command Tree
    │
    ├── Forms
    ├── Dropdowns
    ├── Checkboxes
    ├── File Pickers
    └── Output Panels
```

Again, the GUI doesn't need to understand Git specifically.

It understands:

```text
Command
Option
Argument
ValueSchema
Constraint
...
```

---

# 9. Executor

The **Executor** is responsible for actually running the underlying CLI.

The UI does not directly execute processes.

Instead:

```text
TUI
 │
 ▼
Runtime
 │
 ▼
Executor
 │
 ▼
git
```

For example, the user fills in:

```text
Command: commit

Message: "Fix authentication"

Amend: true
```

The runtime converts the user's selections into:

```bash
git commit -m "Fix authentication" --amend
```

The executor then launches the actual process.

The executor is responsible for things such as:

* command arguments
* environment variables
* working directory
* stdin
* stdout
* stderr
* exit code
* process cancellation
* timeouts
* signals

---

# 10. Complete request flow

When a user installs Git:

```bash
unicli install git
```

the flow is:

```text
             User
              │
              ▼
      unicli install git
              │
              ▼
       Package Manager
              │
              ▼
          Registry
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

When the user runs Git through UniCLI:

```bash
unicli git
```

the flow becomes:

```text
             User
              │
              ▼
          unicli git
              │
              ▼
           Runtime
              │
              ▼
          Load IR
              │
              ▼
       Render interface
              │
        ┌─────┼─────┐
        ▼     ▼     ▼
       TUI   Web   GUI
        │     │     │
        └─────┼─────┘
              ▼
          User input
              │
              ▼
          Executor
              │
              ▼
             Git
              │
              ▼
           Output
              │
              ▼
          UI renders
```

---

# 11. Why IR is the core

Without IR, you might end up with:

```text
GitTUI
GitWeb
GitGUI

DockerTUI
DockerWeb
DockerGUI

KubectlTUI
KubectlWeb
KubectlGUI
```

This grows rapidly.

With IR:

```text
             Git ───────┐
             Docker ────┤
             Kubectl ───┤
             Cargo ─────┤
             Terraform ─┤
                        ▼
                       IR
                        │
             ┌──────────┼──────────┐
             ▼          ▼          ▼
            TUI        Web        GUI
```

Each CLI only needs an IR package.

Each interface only needs to understand the IR.

This creates a many-to-many system without implementing every combination individually.

---

# 12. Package structure

A package can initially be very simple:

```text
git/
├── manifest.json
└── ir.json
```

### `manifest.json`

Contains package information:

```json
{
  "name": "git",
  "version": "1.0.0",
  "description": "Git CLI definition",
  "ir": "ir.json"
}
```

### `ir.json`

Contains the actual CLI definition:

```json
{
  "schemaVersion": "1.0",
  "id": "git",
  "name": "git",
  "version": "2.51.0",
  "root": {
    "id": "git",
    "name": "git"
  }
}
```

The manifest is about the **package**.

The IR is about the **CLI**.

---

# 13. Versioning

The IR should have its own schema version:

```json
{
  "schemaVersion": "1.0"
}
```

This is important because the IR will evolve.

For example:

```text
IR 1.0
   ↓
IR 1.1
   ↓
IR 2.0
```

The runtime can then determine whether it can load a package.

There are therefore potentially three different versions:

```text
Package version
CLI version
IR schema version
```

They should not be confused.

---

# 14. Design principles

### 1. IR is UI-independent

The IR describes the CLI, not its visual representation.

### 2. Runtime is CLI-independent

The runtime should not contain special cases for Git, Docker, etc.

### 3. UI is IR-driven

TUI, Web, and GUI consume the same IR.

### 4. Executor is UI-independent

The executor should be usable by every interface.

### 5. PM is responsible for distribution

Installing and updating IR packages belongs to the package manager.

### 6. Registry is responsible for distribution infrastructure

The registry stores and exposes packages but does not execute them.

### 7. CLI execution remains real

UniCLI is an interface layer around existing CLIs. It does not replace the underlying CLI.

---

# 15. Target architecture

The long-term architecture is therefore:

```text
                         ┌─────────────────┐
                         │    Registry     │
                         │                 │
                         │ Git             │
                         │ Docker          │
                         │ Kubectl         │
                         │ Cargo           │
                         │ Terraform       │
                         └────────┬────────┘
                                  │
                           install/update
                                  │
                                  ▼
                         ┌─────────────────┐
                         │ Package Manager │
                         └────────┬────────┘
                                  │
                                  ▼
                         ┌─────────────────┐
                         │    Local IR     │
                         └────────┬────────┘
                                  │
                                  ▼
                         ┌─────────────────┐
                         │     Runtime     │
                         └────────┬────────┘
                                  │
                    ┌─────────────┼─────────────┐
                    │             │             │
                    ▼             ▼             ▼
                 ┌──────┐      ┌──────┐      ┌──────┐
                 │ TUI  │      │ Web  │      │ GUI  │
                 └───┬──┘      └───┬──┘      └───┬──┘
                     │             │             │
                     └─────────────┼─────────────┘
                                   │
                                   ▼
                            ┌────────────┐
                            │  Executor  │
                            └─────┬──────┘
                                  │
                                  ▼
                         ┌─────────────────┐
                         │ Existing CLI    │
                         │                 │
                         │ git             │
                         │ docker          │
                         │ kubectl         │
                         │ etc.            │
                         └─────────────────┘
```

## In one sentence

**UniCLI is an IR-driven runtime that downloads CLI definitions from a registry, turns them into interactive TUI/Web/GUI interfaces, and executes the corresponding commands through the original CLI.**

---

# 16. Implementation status

What exists today vs. the design above:

- **TUI — implemented.** All screens are wired (Home, CLI picker, Commands,
  Configure, Preview, Result, Settings, Help overlay) with full mouse + keyboard
  support, persisted settings, and real execution. See [TUI](tui.md).
- **IR + loader — implemented.** Schema, `LoadFromDir`/`LoadFromManifest`,
  and strict argv building with validation. See [IR Schema](ir-schema.md).
- **Executor — implemented.** Structured argv execution with env vars,
  streaming output, and cancellation.
- **Registry — static, bundled, and HTTP served.** `registry/` ships
  `index.json` and CLI packages. A Hono Cloudflare Worker serves the files;
  remote fetching from the Go CLI is not wired yet.
- **PM — implemented.** `install`/`rm`/`update`/`ls`/`search`/`info`/`clean`/
  `outdated` manage validated local IR packages. The hosted registry supplies
  packages over HTTP by default; an empty registry URL uses the bundled files.
- **Web / GUI — not started.** The IR is UI-independent by design, so future
  renderers consume the same schema.
