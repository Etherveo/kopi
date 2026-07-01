# `vx` — Architecture & RFC
### Cross-Language Project Orchestrator

> **Status:** Draft v0.1
> **Derived from:** prior design discussion (PDF) + direct analysis of `laravel-js` and `laravel-py` prototypes
> **Audience:** human maintainer + AI coding agent (Antigravity). If an instruction given to the agent in a session conflicts with this document, **this document wins** — amend it here first, then proceed.

---

## 0. Assumptions made in this draft

A few decisions below were left to my judgment because they weren't specified yet. They're called out individually in §14 (Decision Log), but the short list is:

- **Project working name:** `vx` (carried over from the earlier design discussion — every `vx ...` example below is a placeholder; rename freely, it's a global find-and-replace).
- **Core language:** **Go** (you chose "Go/Rust for performance"; §14-D001 explains why Go specifically).
- **Config format:** JSON (matches the sketch already used in the prior discussion).
- **CLI framework:** `spf13/cobra` for Go (the de facto standard for multi-subcommand CLIs; well-documented, agent-friendly).

If any of these are wrong, correct them here before handing this file to the agent — everything downstream references them.

---

## 1. Vision & Positioning

`vx` is **not** a web framework and not a replacement for Laravel, Django, or Node. It's an **orchestration layer that sits on top of** existing language ecosystems and gives every project — regardless of language — the same command surface, the same scaffolding conventions, and the same safety guarantees.

One-line definition: **a cross-language developer operating layer** — part CLI, part project scaffolder, part process orchestrator.

What it explicitly is **not**:
- Not a new language runtime (it shells out to `node`, `python`, `php`, etc. — it doesn't reimplement them)
- Not a package manager replacement (it *wraps* `npm`/`pip`/`composer`, it doesn't replace them)
- Not an inter-language RPC/IPC bridge — **confirmed in the prior discussion: languages do not exchange data through `vx`.** If the core is handling a Python file, it *executes* it; it does not broker communication between a JS process and a Python process.

## 2. Design Tenets

1. **Core knows nothing language-specific.** Everything Laravel/Django/React-specific lives in an *adapter* or *plugin*, never in core.
2. **Execution, not communication.** No real inter-language data exchange — confirmed out of scope (see §15).
3. **Every destructive or heavy operation has a guard.** Path-traversal protection and confirmation prompts are core utilities, not something each command reimplements (the prototypes already do this inconsistently — `clear-src.js` has guards, others don't).
4. **Platform-aware by design.** Desktop is the reference platform. Mobile (Termux/Android) is explicitly a *degraded-by-default, opt-in-to-override* tier — not a silently-different experience.
5. **CRUD before orchestration.** File/folder primitives ship and stabilize before any cross-language adapter work begins. This is Phase 0 in `ROADMAP.md` — non-negotiable ordering.
6. **Interface stability across phases.** A command's name and shape, once shipped (e.g. `vx run`), should not change as its implementation matures from "naive hardcoded mapping" to "full adapter contract." Agents and users shouldn't have to relearn the CLI every phase.

## 3. System Architecture Overview

```mermaid
flowchart TB
    CLI["Developer: vx &lt;command&gt;"] --> Core

    subgraph Core["vx-core (Go)"]
        Parser["CLI Parser + Interactive Menu"]
        Registry["Adapter / Plugin Registry"]
        CRUD["File & Folder CRUD"]
        Guard["Platform Capability Guard"]
        Cfg["Config Loader"]
        Exec["Process Executor"]
        Watch["Hot Reload Watcher"]
    end

    Core --> NodeA["node-adapter"]
    Core --> PyA["python-adapter"]
    Core -. future .-> PhpA["php-adapter"]

    NodeA --> ReactP["react / vue plugin"]
    PyA --> DjangoP["django / fastapi plugin"]
    PhpA -. future .-> LaravelP["laravel plugin"]
```

Three layers, strictly ordered by how language-specific they are:

| Layer | Knows about specific languages? | Knows about specific frameworks? | Example |
|---|---|---|---|
| **Core** | No | No | menu rendering, CRUD, config, guard |
| **Adapter** | Yes (one language) | No | `node-adapter` knows `npm`/`node`, not React |
| **Plugin** | Inherits from its adapter | Yes (one framework) | `laravel` plugin knows `composer`/`artisan` |

This three-layer split is the single most important structural decision in this document — it resolves the inconsistencies found in the prototypes (see §14-D002).

## 4. What Goes Where (Core vs. Adapter vs. Plugin)

| Responsibility | Owner | Why |
|---|---|---|
| CLI parsing, interactive numbered menu (incl. nested folder navigation) | **Core** | `laravel-js` had nested-folder menus, `laravel-py` only had a flat list. Two adapters should never render the menu differently — that's a Core job now. |
| Command/adapter/plugin discovery | **Core** | Must be recursive and consistent (fixes the `laravel-py` `pkgutil.iter_modules` bug, which only scanned top-level files). |
| File/folder CRUD (`new`, `make:file`, `remove`, `clean`, `list`, `archive`) | **Core** | Language-agnostic by nature — no reason to duplicate per adapter. |
| Path-safety guard (traversal protection) | **Core**, shared utility | `clear-src.js` already proved this pattern works; promote it to a shared primitive instead of reimplementing per command. |
| Platform tier detection + capability guard | **Core** | Cross-cutting concern, not specific to any one adapter. |
| Config loading/validation | **Core** | Single source of truth. |
| Spawning the right interpreter/toolchain for a given language | **Adapter** | `node-adapter` knows to call `node`; `python-adapter` knows to call `python3`. |
| Lifecycle command mapping (`new`/`run`/`test`/`build`/`serve`) for a *language* | **Adapter** | E.g. node-adapter's `serve` → `npm run dev`. |
| Toolchain bootstrap for a language (install Node if missing) | **Adapter** | Stays scoped to that language. |
| Lifecycle command mapping for a *framework* (Laravel's `serve` → `php artisan serve`) | **Plugin** | Plugins extend/override their parent adapter's defaults. |
| Framework-specific scaffolding (`vx make laravel blog`) | **Plugin** | |

## 5. Repository Layout

```text
vx/
├── core/                      # Go module — the orchestrator binary
│   ├── cmd/                   # cobra command definitions
│   ├── internal/
│   │   ├── crud/              # file/folder primitives + path-safety guard
│   │   ├── registry/          # adapter & plugin discovery/loading
│   │   ├── platform/          # tier detection + capability guard
│   │   ├── config/            # vx.config.json load/validate
│   │   ├── exec/               # subprocess executor + NDJSON protocol
│   │   └── watch/              # hot-reload file watcher
│   └── main.go
├── adapters/
│   ├── node/                  # supersedes laravel-js prototype
│   │   └── adapter.json
│   ├── python/                # supersedes laravel-py prototype
│   │   └── adapter.json
│   └── php/                   # Phase 4+
├── plugins/
│   └── examples/
│       ├── react/
│       └── django/
├── docs/
│   ├── ARCHITECTURE.md        # this file
│   ├── ROADMAP.md
│   └── CONTRIBUTING.md        # Phase 5
└── examples/                  # sample vx projects for manual/agent testing
```

The old prototypes aren't discarded — `laravel-js`'s archiver/clear-src logic becomes Core CRUD; its menu logic becomes Core's interactive menu; its `kurama.js`-style real-world scripts remain valid as **example user-space commands**, just no longer part of the engine itself. `laravel-py`'s scaffolding logic informs `make:cmd`, and its recursion bug is exactly what Core's discovery layer must not repeat.

## 6. Core CRUD Primitives (the Phase 0 / MVP-0 surface)

Mandated to ship **before** any adapter work, per your direction. Every row below traces back to something already proven (or found broken) in the prototypes.

| Command | Purpose | Precedent | Phase 0? |
|---|---|---|---|
| `vx new <name>` | Scaffold a new `vx` project: folder + default `vx.config.json` | New | ✅ |
| `vx make:file <path>` | Create a file from a template, with placeholder substitution | `laravel-js/cli/make-file.js` — note: its template engine is currently **empty** (`const template = ""`), this needs a real implementation, not just a port | ✅ |
| `vx make:dir <path>` | Create a folder (with parents) | implied by existing `mkdir -p` behavior in both prototypes | ✅ |
| `vx make:cmd <path> [--lang=js\|py]` | Scaffold a reusable script with a minimal built-in stub | `laravel-js/cli/make-cmd.js` + `laravel-py/core/make.py` | ✅ (naive — see note below) |
| `vx remove <path>` | Delete a file/command, prune now-empty parent folders | `laravel-js/cli/rem-cmd.js` | ✅ |
| `vx clean <path> [--recursive] [--yes]` | Empty a folder's contents, with path-containment guard + confirmation | `laravel-js/commands/tools/clear-src.js` (generalized — the prototype only targets `src/`) | ✅ |
| `vx list [path]` | Recursively list discoverable files/folders | **Fixes** the `laravel-py` non-recursive discovery bug | ✅ |
| `vx run <name-or-path>` | Find & execute a script by bare name, naive extension→runtime mapping | `vx run hello` example from the prior design discussion | ✅ (naive — see note below) |
| `vx archive [--mode=full\|exclude\|folder]` | Zip the project (or subtree); excludes `node_modules`/`.git`/cache by default | `laravel-js/commands/tools/archiver.js` (3 modes, ported as-is) | ✅ |
| `vx doctor` | Report detected toolchains + current platform tier (**read-only** in Phase 0) | `vx doctor` example from the prior design discussion | ✅ (read-only) |
| `vx config get\|set` | Inspect/edit the resolved config | New | ✅ |

**Important nuance for the agent:** `make:cmd --lang` and `run` in Phase 0 use a **hardcoded, naive mapping** (`.js` → spawn `node`, `.py` → spawn `python3`) — not the full Adapter Contract from §8. This intentionally lets Phase 0 deliver the exact first use case from the original design discussion ("run a JS script repeatedly without hunting for its path") without waiting on the adapter system. The command names stay stable; only their internals get richer in Phase 1+ (tenet #6).

## 7. Configuration Schema (`vx.config.json`)

```json
{
  "name": "my-project",
  "version": "0.1.0",
  "core": {
    "scriptsDir": "scripts",
    "commandsDir": "commands"
  },
  "platform": {
    "mode": "auto",
    "override": {
      "allowMobileUnsafe": false,
      "acknowledgedRiskAt": null
    }
  },
  "adapters": {
    "node": { "enabled": true },
    "python": { "enabled": true },
    "php": { "enabled": false }
  },
  "plugins": []
}
```

- `platform.mode`: `"auto" | "desktop" | "mobile-termux"`. `"auto"` triggers detection (§10.2). Setting it explicitly always wins over detection.
- `platform.override.allowMobileUnsafe`: the escape hatch — see §10.4.
- `adapters` / `plugins`: populated starting Phase 1.

## 8. Adapter Contract

### 8.1 Manifest (`adapters/<name>/adapter.json`)

```json
{
  "name": "node",
  "version": "0.1.0",
  "detect": { "anyFile": ["package.json"] },
  "binary": "node",
  "minVersion": "18.0.0",
  "lifecycle": {
    "new":   { "run": "npm init -y" },
    "run":   { "run": "node {file}" },
    "test":  { "run": "npm test" },
    "build": { "run": "npm run build" },
    "serve": { "run": "npm run dev" }
  },
  "capabilities": ["heavy-process"]
}
```

- `detect`: how Core decides a folder "is" a project of this language (extend with more strategies as needed — `anyFile`, later maybe `anyExtension`).
- `lifecycle`: the **required** verbs every adapter should implement: `new`, `run`, `test`, `build`, `serve`. Extra verbs are allowed but these five are the contract.
- `capabilities`: capability tags this adapter's operations require (feeds the Platform Guard, §10).

### 8.2 Invocation Protocol

Core invokes the adapter/plugin's underlying command as a **subprocess in the project root**. Stdin/stdout/stderr are passed through directly to the terminal — this is what keeps the existing `prompt()`/`log()` interactive UX from the prototypes working unchanged.

Additionally, the wrapped command **may** emit single-line JSON objects prefixed with `@vx:` on stdout for structured signals Core can react to:

```
@vx:{"event":"ready","port":3000}
@vx:{"event":"error","code":"MISSING_DEP"}
```

Lines without that prefix are opaque passthrough text. This is intentionally NDJSON-lite (newline-delimited JSON, one object per line) rather than full JSON-RPC: a working adapter command needs **zero** protocol awareness to function at all, which keeps the bar low for community-contributed adapters/plugins later, while leaving room for progressively richer integration (e.g. `vx serve` auto-opening a browser once it sees a `ready` event).

## 9. Plugin Contract

```json
{
  "name": "laravel",
  "version": "0.1.0",
  "requiresAdapter": "php",
  "bootstrap": {
    "ensure": ["composer"],
    "install": "composer global require laravel/installer"
  },
  "lifecycle": {
    "new":   { "run": "laravel new {name}" },
    "serve": { "run": "php artisan serve" },
    "test":  { "run": "php artisan test" }
  },
  "capabilities": ["heavy-process", "concurrent-multi-lang"]
}
```

A plugin **requires** an adapter (`requiresAdapter`) and extends/overrides its lifecycle verbs. This is what eventually closes the loop on the original motivating example from the very first design discussion: `vx make laravel blog` → bootstrap Composer/installer if missing → `laravel new blog` → `cd` in → ready.

## 10. Platform Capability Guard System

### 10.1 Why

Confirmed directly: `laravel-js` was developed on Termux/Android, `laravel-py` on a laptop. Mobile is a real, currently-used environment for this project — but it has real constraints (background process longevity, storage permission quirks, missing compilers, battery cost of continuous file watching). The guard system makes that difference **explicit and config-driven** instead of letting it surface as silent flakiness.

**This is a per-capability matrix, not a blanket "mobile = disabled" switch.** Plain CRUD and `vx run` should keep working on Termux exactly as they do today in `laravel-js` — only specific *heavier* capabilities get gated.

### 10.2 Detection

Best-effort, always overridable:

1. Primary signal: `$PREFIX` environment variable containing `com.termux` (Termux's standard, long-established self-identification).
2. Secondary signals: `$ANDROID_ROOT` / `$ANDROID_DATA` env vars, presence of `/system/build.prop`.
3. Manual override always wins: `platform.mode` in config.

### 10.3 Capability Tags

| Tag | Meaning | Desktop default | Mobile (Termux) default |
|---|---|---|---|
| `bg-watch` | Continuous filesystem watching (hot reload) | Allowed | Restricted (forced longer poll interval; can disable) |
| `bg-daemon` | Long-running background service (e.g. the old `projectMirrorSync.js`-style sync) | Allowed | **Blocked by default** |
| `heavy-process` | Spawns toolchains with potentially large installs (npm/composer/pip native builds) | Allowed | Allowed, with a warning |
| `concurrent-multi-lang` | Runs 2+ language runtimes simultaneously | Allowed | Restricted → falls back to sequential |
| `large-archive` | Archives large trees | Allowed | Allowed, with a size warning |

`projectMirrorSync.js` from the `laravel-js` prototype is a textbook `bg-daemon` example — exactly the kind of feature this system exists to gate, since a silent background dual-folder sync loop is reasonable on a laptop and risky/unexpected on a phone.

### 10.4 Override Flow

```mermaid
flowchart LR
    A["Command requested"] --> B{"Requires a capability tag?"}
    B -- No --> E["Execute normally"]
    B -- Yes --> C{"Check platform tier"}
    C -- Desktop --> E
    C -- "Mobile, tag allowed" --> E
    C -- "Mobile, tag restricted/blocked" --> D{"Override flag set?"}
    D -- No --> F["Block. Explain why + print exact override command"]
    D -- Yes --> G["Print one-line risk warning (once/session), then execute"]
```

Setting the override is explicit and auditable:

```bash
vx config set platform.override.allowMobileUnsafe true
```

This is a config write, not a silent runtime flag — it persists, it's visible in `vx.config.json`, and Core stamps `acknowledgedRiskAt` with a timestamp the first time it's used. Per your direction: the restriction is real and on by default, but an expert developer can deliberately force mobile usage, at their own risk, and that choice is explicit and traceable rather than buried in a one-off CLI flag nobody will remember setting.

## 11. Hot Reload Contract (forward-looking, built in Beta)

Defined now so adapters built in Phase 1–2 don't need rework later: Core owns a single file watcher (`internal/watch`, likely `fsnotify`); on a debounced change event matching an adapter's declared watch globs, Core invokes that adapter's `on_change` hook (extends the lifecycle verbs in §8.1). Watching itself is tagged `bg-watch` and runs through the Guard (§10).

## 12. Testing Strategy

- **Core:** standard Go unit tests, especially for the path-safety guard (path traversal attempts must always fail closed) and config validation.
- **Adapters:** a shared **conformance test suite** that any adapter — built by you, an agent, or eventually a community contributor — must pass: implements all five required lifecycle verbs, responds correctly to `detect`, doesn't crash on a missing toolchain (should hit `doctor`/bootstrap path instead). This is what keeps multiple language adapters *actually* consistent instead of "consistent in theory."

## 13. Security Considerations

- **Path traversal:** already proven necessary by `clear-src.js`'s own guard — promote to a shared, always-on Core utility, not optional per-command.
- **Command injection:** any user-supplied value interpolated into a subprocess command string (e.g. `{name}` in a plugin's `lifecycle.new.run`) must be passed as a discrete argument, never shell-string-concatenated.
- **Plugin trust:** plugins execute arbitrary shell commands by design (that's the point). Until there's a vetted registry (explicitly deferred, §15), installing a plugin should require an explicit confirmation step that says so.
- **Archive hygiene:** `vx archive` should exclude `.env` and common secret-pattern filenames by default, not just `node_modules`/`.git`.

## 14. Decision Log

### D-001: Core implementation language
**Alternatives:** Go · Rust · continue in Node.js
**Go** — pros: simple, ergonomic subprocess spawning (`os/exec`, used constantly here since the core's whole job is launching other languages' processes), fast compile times, easy static cross-compilation (relevant for distributing one binary to both a laptop and Termux), large CLI-tooling precedent (Docker CLI, GitHub CLI, Terraform, Hugo). Cons: GC pauses (irrelevant for a CLI), less raw performance than Rust.
**Rust** — pros: stronger compile-time safety, best raw performance/memory control. Cons: steeper learning curve and slower iteration speed, which matters more here since this is early-stage and agent-assisted; process-orchestration is not a performance-critical hot path, so Rust's main advantages are underused for this specific workload.
**Node.js** — rejected as the core itself per your "Core baru" decision — keeping the orchestrator in the same language as one of its own adapters reintroduces the "is this core or is this the JS adapter" ambiguity found in the prototypes.
**Decision:** Go. **Revisit when:** a genuine performance bottleneck is measured (not assumed) in the core itself, not in the languages it shells out to.

### D-002: Where do CRUD + the interactive menu live?
**Context:** `laravel-js` implements nested-folder menu navigation; `laravel-py` implements a flat list only, and its discovery doesn't recurse. If each adapter keeps owning "its own" menu/CRUD, this divergence repeats forever.
**Decision:** Core owns CRUD and the menu, fully language-agnostic. Adapters only contribute *what* shows up (their declared commands), never *how* it's displayed.

### D-003: Adapter invocation protocol
**Alternatives:** plain stdout parsing (fragile) · full JSON-RPC over stdio (robust but high barrier to entry for plugin authors) · NDJSON-lite passthrough hybrid (chosen)
**Decision:** subprocess + passthrough + optional `@vx:`-prefixed NDJSON lines. Keeps "a plugin is just a shell command" true, while allowing richer signaling opt-in.

### D-004: Config format
**Alternatives:** JSON · YAML · TOML
**Decision:** JSON — zero extra dependency in Go's stdlib, and it's a direct continuation of the format already sketched in the prior design discussion.

### D-005: Platform guard model
**Alternatives:** no distinction between desktop/mobile (status quo) · hard block on mobile with no override · per-capability matrix with explicit, auditable override (chosen)
**Decision:** per-capability matrix. A hard block would contradict the fact that `laravel-js` already runs acceptably on Termux today for CRUD-level work; no distinction at all contradicts your explicit requirement.

### D-006: MVP ordering
**Decision (yours, documented for the agent's benefit):** CRUD ships before any cross-language adapter work. Rationale worth recording: CRUD isn't just a warm-up exercise — scaffolding a new adapter or plugin install is *itself* a sequence of file/folder CRUD operations, so Phase 0 is reused, not throwaway.

## 15. Explicitly Out of Scope / Deferred

- **Real inter-language IPC/RPC/shared memory** — confirmed not wanted; `vx` executes, it does not broker.
- **`vx install <pkg>`** as a unified package-manager wrapper across ecosystems — deferred past 1.0.
- **`vx generate <x>`** AI-assisted scaffolding — deferred past 1.0.
- **Central/hosted plugin registry** — manual or git-based plugin installation only, for now.
- **GUI/dashboard** — CLI-only for the foreseeable future.

## 16. Glossary

- **Core** — the `vx` binary itself; language-agnostic.
- **Adapter** — a per-language plugin that knows how to run/build/test/serve projects in that language.
- **Plugin** — a per-framework extension that sits on top of exactly one adapter.
- **Capability tag** — a label (`bg-watch`, `heavy-process`, etc.) a feature declares so the Platform Guard can evaluate it.
- **Tier** — the detected/declared platform context (`desktop` or `mobile-termux`) that determines default capability behavior.
