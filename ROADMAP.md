# `vx` — Implementation Roadmap
### Phased, agent-session-oriented

> Companion to `ARCHITECTURE.md` — read that first. This file turns it into an execution order.

## 0. How to use this with Antigravity

- **One phase ≈ one focused agent session** (or a small handful). Don't paste the whole roadmap and let the agent "be thorough" — give it `ARCHITECTURE.md` plus *only the active phase's* prompt block below.
- Every phase lists **Non-Goals** on purpose. A capable agent will often try to build ahead (e.g. start the plugin system while doing CRUD because it "naturally extends" the code). The non-goals exist specifically to stop that — point the agent back here if it happens.
- Run a phase's **Exit Criteria** checklist before moving to the next phase. Don't let the agent self-certify — actually run the commands.
- If you change a decision in `ARCHITECTURE.md` mid-project, update it there first; this roadmap assumes that file is current.

---

## Phase 0 — MVP-0: Core CRUD Foundation

**Goal:** a working `vx` Go binary implementing the CRUD surface from `ARCHITECTURE.md` §6, with config loading and a read-only `doctor`/platform check. No adapters, no plugins, no hot reload.

**In scope:** `new`, `make:file`, `make:dir`, `make:cmd` (naive js/py stub only), `remove`, `clean`, `list`, `run` (naive extension mapping), `archive`, `doctor` (read-only), `config get/set`, platform tier detection + guard *skeleton* (the mechanism must exist and be testable even though nothing meaningful is gated yet — Phase 0 has no `bg-watch`/`bg-daemon` features to gate).

**Non-goals:** adapters, plugins, hot reload, real toolchain auto-install, PHP.

**Exit criteria:**
- [ ] `vx new demo` creates a folder with a default `vx.config.json`
- [ ] `vx make:file scripts/hello.js` creates the file from a real template (not the empty-string placeholder template the `laravel-js` prototype shipped with) and refuses to overwrite without `--force`
- [ ] `vx clean` refuses any path resolving outside the project root — test explicitly with a `../../` traversal attempt
- [ ] `vx list` finds nested files recursively — this is a direct regression test against the `laravel-py` bug where `pkgutil.iter_modules` only saw top-level commands
- [ ] `vx archive` produces a zip excluding `node_modules`, `.git`, and cache dirs by default
- [ ] `vx doctor` correctly reports platform tier on desktop, and on Termux if you can test it there
- [ ] Unit tests cover the CRUD path-safety guard and config load/validate

**Agent prompt (paste-ready):**
```
Implementasikan Phase 0 (MVP-0) sesuai ARCHITECTURE.md §6–§7 dan §10 (skeleton
guard saja, belum ada yang digate). Bahasa: Go, pakai spf13/cobra untuk CLI dan
archive/zip stdlib untuk archive.

JANGAN implementasikan adapter, plugin, atau hot reload — itu di luar scope
phase ini (lihat ROADMAP.md Phase 0 non-goals).

Tulis unit test untuk setiap operasi CRUD, terutama path-safety guard (test
path traversal harus gagal). Setelah selesai, jalankan checklist "Exit
criteria" Phase 0 di ROADMAP.md satu per satu dan laporkan hasilnya.
```

---

## Phase 1 — Alpha: Node Adapter + Menu Migration

**Goal:** prove the Adapter Contract (`ARCHITECTURE.md` §8) end-to-end with one language, and migrate the interactive nested-folder menu UX from `laravel-js/app.js` into Core (per D-002 — not into the adapter).

**In scope:** `node-adapter` (manifest + the 5 required lifecycle verbs), Core-owned interactive menu with nested folder navigation (the `00` pattern from `laravel-js`), finish CRUD parity for anything `archiver.js`/`clear-src.js` did that Phase 0 didn't fully cover, keep `kurama.js`-style scripts as example **user-space** commands (explicitly not part of the engine).

**Non-goals:** python-adapter, plugins, hot reload, PHP.

**Exit criteria:**
- [ ] `vx new <name> --adapter=node` scaffolds via the adapter's `new` verb
- [ ] `vx run`/`vx serve`/`vx test`/`vx build` for a Node project all resolve through `node-adapter`'s manifest, not the Phase 0 naive mapping
- [ ] Interactive menu shows nested categories exactly as `laravel-js` did, but is implemented once in Core
- [ ] A sample project using the adapter has at least one passing end-to-end smoke test

**Agent prompt:**
```
Implementasikan Phase 1 sesuai ARCHITECTURE.md §8 (Adapter Contract) untuk
node-adapter. Migrasikan logic menu interaktif berlapis dari prototype
laravel-js/app.js ke Core (bukan ke adapter) sesuai D-002 di ARCHITECTURE.md.

JANGAN implementasikan python-adapter, plugin, atau hot reload — itu scope
Phase 2+ (lihat ROADMAP.md non-goals).

Pastikan kelima lifecycle verb wajib (new/run/test/build/serve) ada di
adapters/node/adapter.json dan benar-benar dipanggil lewat Process Executor
Core, bukan hardcode di adapter itu sendiri.
```

---

## Phase 2 — Alpha+: Python Adapter + Conformance Suite

**Goal:** add a second adapter to prove the contract is actually language-agnostic (not just "happened to work for Node"), and build the conformance test suite both adapters must pass going forward.

**In scope:** `python-adapter`, a conformance test harness (`ARCHITECTURE.md` §12) run against **both** adapters, confirming the discovery-recursion fix from Phase 0 also applies correctly to Python-flavored project trees.

**Non-goals:** plugins, hot reload, PHP.

**Exit criteria:**
- [ ] `python-adapter` implements all 5 required lifecycle verbs
- [ ] The same conformance suite passes for both `node-adapter` and `python-adapter`
- [ ] A deliberately nested Python command tree (mirroring the old `mengtes/test.py` case) is discovered correctly

**Agent prompt:**
```
Implementasikan Phase 2 sesuai ARCHITECTURE.md §8: python-adapter, dengan
kontrak yang identik strukturnya dengan node-adapter dari Phase 1. Bangun
conformance test suite (ARCHITECTURE.md §12) dan jalankan terhadap KEDUA
adapter (node + python) — keduanya harus lulus suite yang sama.

Tambahkan regression test eksplisit: command Python bersarang (nested
folder, mirip kasus mengtes/test.py di prototype laravel-py) harus
ter-discover dengan benar oleh Core — ini bug spesifik yang ditemukan di
prototype lama.

JANGAN implementasikan plugin system atau hot reload — itu scope Phase 3.
```

---

## Phase 3 — Beta: Plugins + Hot Reload + Guard Enforcement Goes Live

**Goal:** layer framework-specific plugins on top of adapters, implement real file-watcher-based hot reload, and make the Platform Capability Guard from `ARCHITECTURE.md` §10 actually enforce something (Phase 0–2 only built the skeleton).

**In scope:** Plugin Contract implementation (`ARCHITECTURE.md` §9) with 1–2 worked example plugins (suggest: a `react` plugin on `node-adapter`, a `django` plugin on `python-adapter` — not `laravel` yet, since that needs `php-adapter`, Phase 4), Core file watcher (`fsnotify`) wired to the `bg-watch` capability tag, real enforcement of the `bg-watch`/`bg-daemon` defaults from the capability matrix.

**Non-goals:** PHP/Laravel, `doctor --fix` auto-install.

**Exit criteria:**
- [ ] At least one working plugin per existing adapter
- [ ] Hot reload works on desktop by default
- [ ] On a simulated/actual mobile tier, hot reload is throttled/restricted per the matrix, and the override flow (`vx config set platform.override.allowMobileUnsafe true`) actually unlocks it with the one-time warning banner
- [ ] A `bg-daemon`-style feature (even a toy one) is blocked by default on mobile tier — this is the direct test of the `projectMirrorSync.js` scenario from `ARCHITECTURE.md` §10.3

**Agent prompt:**
```
Implementasikan Phase 3 sesuai ARCHITECTURE.md §9 (Plugin Contract), §10
(Guard enforcement — bukan skeleton lagi, harus benar-benar nge-block/restrict
sesuai matrix), dan §11 (Hot Reload Contract).

Buat 2 plugin contoh: react (di atas node-adapter) dan django (di atas
python-adapter). JANGAN bikin plugin laravel dulu — itu butuh php-adapter
yang belum ada (Phase 4).

Wajib ada test yang membuktikan: (1) hot reload jalan normal di desktop,
(2) di mobile tier hot reload dibatasi sesuai matrix kecuali override di-set,
(3) fitur bertag bg-daemon diblokir default di mobile tier — pakai ini
sebagai pengujian langsung terhadap skenario projectMirrorSync.js dari
prototype lama.
```

---

## Phase 4 — Beta+: PHP Adapter + Laravel Plugin + Doctor Auto-Install

**Goal:** close the loop on the very first motivating example from the original design discussion (`vx make laravel blog`), and make `doctor` actually fix things instead of just reporting.

**In scope:** `php-adapter`, `laravel` plugin (bootstrap Composer/installer if missing, per its manifest in `ARCHITECTURE.md` §9), `vx doctor --fix`, full enforcement of `heavy-process`/`concurrent-multi-lang` tags.

**Exit criteria:**
- [ ] `vx make laravel blog` works end-to-end on a clean machine with no Composer pre-installed (bootstrap path included)
- [ ] `vx doctor --fix` can install at least one missing toolchain dependency
- [ ] `heavy-process` operations show the mobile-tier warning correctly

**Agent prompt:**
```
Implementasikan Phase 4 sesuai ARCHITECTURE.md §8–§9: php-adapter dan plugin
laravel, termasuk bootstrap path (install Composer/Laravel installer kalau
belum ada). Implementasikan vx doctor --fix untuk auto-install toolchain yang
hilang (mulai dari Composer sbg kasus pertama).

Pastikan operasi bertag heavy-process dan concurrent-multi-lang benar-benar
melalui Guard check dari Phase 3, bukan bypass langsung.
```

---

## Phase 5 — Stable / 1.0

**Goal:** documentation, a frozen versioned manifest spec (semver policy for adapter/plugin manifests so future plugins don't break on Core updates), a security pass, and contribution guidelines.

**In scope:** `docs/CONTRIBUTING.md`, manifest version-compatibility checks in the Registry, a security review of subprocess argument handling (command-injection check per `ARCHITECTURE.md` §13), archive secret-exclusion defaults (`.env`, common key file patterns).

**Exit criteria:**
- [ ] Manifest schema version is checked and incompatible plugins fail with a clear message instead of crashing
- [ ] Security review checklist from `ARCHITECTURE.md` §13 completed
- [ ] `CONTRIBUTING.md` exists with adapter/plugin authoring instructions

**Agent prompt:**
```
Implementasikan Phase 5 sesuai ARCHITECTURE.md §13: audit semua tempat yang
menginterpolasi input user ke dalam subprocess command, pastikan selalu
lewat argument array, bukan string concatenation shell. Tambahkan default
exclude .env dan pola nama file secret umum di vx archive. Tulis
docs/CONTRIBUTING.md untuk pembuat adapter/plugin pihak ketiga, dan tambahkan
pengecekan compatibility versi manifest di Registry.
```

---

## Deferred Beyond 1.0

- `vx install <pkg>` unified package-manager wrapper
- `vx generate <x>` AI-assisted scaffolding
- Central/hosted plugin registry
- GUI/dashboard

## Progress Tracker

| Phase | Status | Notes |
|---|---|---|
| 0 — MVP-0 CRUD | ✅ Complete | All 49 tests pass, all exit criteria verified |
| 1 — Node adapter | Not started | |
| 2 — Python adapter | Not started | |
| 3 — Plugins + hot reload + guard | Not started | |
| 4 — PHP + Laravel | Not started | |
| 5 — Stable | Not started | |
