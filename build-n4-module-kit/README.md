# build-n4-module-kit

## Start here
1. **Check the machine:** [`PREREQS.md`](PREREQS.md) (Java 8, Go, ext4 under WSL, node with acorn and eslint, and the exit
   code each tool gives when one is missing).
2. **Learn the model:** [`docs/how-to-create-an-n4-module.md`](docs/how-to-create-an-n4-module.md), the end-to-end guide
   from the Baja object model to a signed jar on a station. Read it before any corpus block.
3. **Generate a project:** [choose a scaffold](#quick-reference) and run the example with its `--type` value.
4. **Follow the loop:** [`BUILD-LOOP.md`](BUILD-LOOP.md), then the guide of your module kind under [`types/`](types/):
   `logic.md` (rt), `dashboard.md` and `frontend-standard.md` (browser dashboard), `wb-widgets.md` (Workbench).
5. **Verify and deploy:** [`build-verify.md`](build-verify.md) (`build.sh`, the verify gate, the exit-code tables).

The kit behind the `build-n4-module` skill (research-sdd pattern: the skill is a thin launcher in `~/.claude/skills/build-n4-module/`; this repo is the real content, resolved at runtime).

Building a Niagara N4 module — control logic (rt), a browser dashboard for an HMI (facade + servlet + SPA), a Workbench view (wb), or a mix — with an enforced checklist, the correct Java-8 + slotomatic build, and a verify gate.

## Layout
- `PREREQS.md` — what the tools need on the machine and the exit code each gives when it is missing.
- `docs/how-to-create-an-n4-module.md` — the master end-to-end guide; read BEFORE any B-block.
- `METHODOLOGY.md` — the rules + the common per-layer checklist (the verify gate).
- `BUILD-LOOP.md` — the operational cycle the launcher runs.
- `build-verify.md` — the Java-8 + slotomatic build command and how to verify.
- `types/` — per-type guides: `dashboard.md` (mature), `frontend-standard.md` (seed — the SPA side of a dashboard), `logic.md` (growing), `wb-widgets.md` (Workbench: the ladder, managers, field editors, views, PX; `--type wb` scaffolds a field editor), `hx-px.md` (Hx, Px and bajaux in a module: which to use, file layout, binding ORDs and their audit, theming, events, permissions), `history-transforms.md` (seriesTransform graphs and custom aggregate functions), `service.md` (a station service: registration, lookup, lifecycle order, licence behaviour, testing), `diagnostics.md` (triage of a running station, thread dumps, a remote debugger, launcher flags),
  `algorithms.md` (tested pure classes for run hours, tariff periods, sunrise and sunset),
  `queries.md` (reading data from module code: BQL, NEQL, history and alarm reads, lease; the safe recipe, what each
  query scans, paging, slot-add idioms).
  `data-access.md` (which channel a browser or off-station client uses: BOX limits, gzip, the 30-day file cache, audio,
  an oBIX Watch recipe, `baja.rpc` over BOX), `security.md` § 11 (`doPrivileged`).
- `toolbelt/build.sh` — recommended WSL build (clean → slotomatic → jar, Java 8, then runs the gate). `toolbelt/verify-module.sh` — THE verify gate (major 52 outside `META-INF/versions/`, an alias `META-INF/<ALIAS>.SF` signature with its key file, module.xml types resolve). `toolbelt/mirror-niagara-home.sh` — safe mirror for building against a live install. `toolbelt/stored-repack.sh` — STORED repackage for the Workbench re-sign path.
- `templates/` — files a build session copies into the CLIENT repository: `templates/VERSION-LEDGER.md` (the per-client version and defect ledger, read at `BUILD-LOOP.md` §0 and appended at §7).
- `SOURCES.md` — where the knowledge lives (corpus-nav, docs, exemplars, tools).
- `retros/` — proposed kit deltas from real builds (propose-never-apply). This is how the kit grows.

## Quick reference

From the kit directory, try a Workbench field editor in a temporary directory:

```bash
out=$(mktemp -d)
toolbelt/scaffold-module.sh SampleRange "$out" --vendor Example --type wb --target-version 4.15
```

Open `"$out/SampleRange/"`. For a real project, use a permanent output directory outside the kit,
set the name and vendor, and replace `wb` with a value from the table.
Omitting `--type` selects `logic`. Omitting `--target-version` targets Niagara 4.14.

| `--type` | What to look for in the new project | First steps |
|---|---|---|
| `logic` | Runtime component and station tests | [Logic card](quickref/logic.md) |
| `dashboard` | Runtime facade and browser dashboard | [Dashboard card](quickref/dashboard.md) |
| `driver` | NDriver codec and Workbench point manager | [Driver card](quickref/driver.md) |
| `library` | Classpath carrier with no registered types | [Library card](quickref/library.md) |
| `service` | Station service; an export job with `--with-sample export` | [Service card](quickref/service.md) |
| `background-worker` | Worker with a bounded queue | [Worker card](quickref/background-worker.md) |
| `rpc-endpoint` | RPC methods and a BajaScript caller | [Data access card](quickref/data-access.md) |
| `servlet-data` | JSON endpoint for point data | [Servlet template](templates/servlet-data/README.md) |
| `bajascript-data` | Data panel and watch widget | [Widget template](templates/bajascript-data/README.md) |
| `history-chart` | History reader, servlet and chart client | [Queries §10](types/queries.md) |
| `third-party` | Library wrapper and consumer | [Third-party card](quickref/third-party.md) |
| `wb` | Runtime struct and Workbench field editor | [Workbench card](quickref/wb.md) |

The nine cards are generated from `BUILD-LOOP.md`, lint headers, `types/` guides and scaffold output.
Regenerate them with `toolbelt/gen-quickref.sh` rather than editing them by hand.
`toolbelt/gen-quickref.sh --check` lists stale cards (a `ci-local` WARN).

Coverage of each type: [module types](matrices/module-types.md). What changes between versions, and known CVEs:
[Niagara versions](matrices/niagara-versions.md), or `toolbelt/kit-matrix.sh cve <version>`.

## Status
v0.2, GROWING. The dashboard and build/verify paths are proven end-to-end (ModuleB + ModuleA, 2026-08/09) and gated by toolbelt/verify-module.sh. The wb path: `types/wb-widgets.md` is an evidence-backed guide, and `scaffold-module.sh --type wb` emits its rung-1 field editor (an `-rt` struct and a `-wb` editor), compile-checked against the 4.15.6.20 stubs and linted, but not yet built into a jar or run in Workbench; a manager or a view has no scaffold. Feed it from real builds via retros/.

## Resolve
Run `scripts/kit-resolve.sh` (repo root): it picks `$BUILD_N4_KIT`, else the `kit-main` worktree, else the default checkout `~/modulos_niagara_n4/niagara-tools/build-n4-module-kit`, fast-forwards a clean kit-main that is strictly behind origin/main (`kit-resolve: refreshed <old>→<new>`), and refuses (exit 2) a dirty kit, any kit ahead of or diverged from origin/main, or a stale `$BUILD_N4_KIT`/default checkout, printing the fix. Its first line is `KIT=<path> SHA=<sha> (origin/main, clean)`.

## n4kit
`toolbelt/n4kit.sh` is the one entry command: `n4kit.sh <verb> [args...]` runs the tool behind the verb with the
arguments unchanged and returns its exit code. It dispatches and re-implements nothing, and the tools keep working on
their own.

| Verb | Runs |
|---|---|
| `new` | `toolbelt/scaffold-module.sh` |
| `build` | `toolbelt/build.sh` |
| `deploy` | `scripts/ng-deploy.sh` |
| `lint` | `toolbelt/report-module.sh` |
| `state` | `toolbelt/kit-state.sh` |
| `doctor` | `scripts/doctor.sh` (#1552) |
| `verify` | `toolbelt/verify-live.sh` (#1573) |

`n4kit.sh help [verb]` lists them and `n4kit.sh <verb> --help` shows the tool's own help. `n4kit.sh exit-codes` prints
the one exit-code table, which `EXIT-CODES.md` is generated from (`--shared-exit` returns the shared code instead of
the tool's). Shell completion: `source <(toolbelt/n4kit.sh completion bash)`.

## Maintainer map

Start with the change you want to make. Follow the launcher to its Go package and run the focused tests before
editing. For a change inside a generated module, start with its own module map instead.

**Slow compilation on WSL?** Check where the mirror's JARs resolve, not just where the mirror directory lives.
Compare the same sources and JDK with `--compile-only`. Time classpath preparation separately and compare class
hashes. A faster Java check does not establish a faster full build or produce a signed JAR.

| Change intent | Entry | Go owner | Focused tests | Reference |
|---|---|---|---|---|
| Developer environment check | [`scripts/doctor.sh`](../scripts/doctor.sh) (`n4kit doctor`) | [`internal/kitdoctor`](../go/internal/kitdoctor/) | [`kit-doctor.bats`](../tests/kit-doctor.bats) | the script header |
| Mirror of a live install | [`toolbelt/mirror-niagara-home.sh`](toolbelt/mirror-niagara-home.sh) | [`internal/mirrorhome`](../go/internal/mirrorhome/); the build's mirror isolation is `buildmodule/mirror*.go` | [`mirror-niagara-home.bats`](../tests/mirror-niagara-home.bats) | [`build-verify.md`](build-verify.md) § Mirror |
| Compile-only check (javac, no Gradle, no JAR) | `toolbelt/build.sh --compile-only` | [`buildmodule/compileonly.go`](../go/internal/buildmodule/compileonly.go) | [`compileonly_test.go`](../go/internal/buildmodule/compileonly_test.go) | [`BUILD-LOOP.md`](BUILD-LOOP.md) § 4.a |
| Full build (Gradle, Slot-o-Matic, JAR, gate, report) | [`toolbelt/build.sh`](toolbelt/build.sh) (`n4kit build`) | [`internal/buildmodule`](../go/internal/buildmodule/) (`gate.go` runs verify-module and report-module) | [`build-sh.bats`](../tests/build-sh.bats) | [`build-verify.md`](build-verify.md) |
| Conformance report | [`toolbelt/report-module.sh`](toolbelt/report-module.sh) (`n4kit lint`) | [`internal/reportmodule`](../go/internal/reportmodule/) | [`report-module.bats`](../tests/report-module.bats) | [`build-verify.md`](build-verify.md) § Ready to load |
| One lint rule | `toolbelt/lint-<x>.sh` (most run `n4lint`) | [`internal/lint/rules/<x>`](../go/internal/lint/rules/), registered in `rules.go` | `tests/lint-<x>.bats` | [`go/README.md`](../go/README.md) § Adding a lint rule |
| Module map (a module's concern table) | [`toolbelt/module-map.sh`](toolbelt/module-map.sh), [`toolbelt/lint-module-map.sh`](toolbelt/lint-module-map.sh) | [`internal/modulemap`](../go/internal/modulemap/); map parser in [`lint/rules/modulemap`](../go/internal/lint/rules/modulemap/) | [`module-map.bats`](../tests/module-map.bats), [`lint-module-map.bats`](../tests/lint-module-map.bats) | [`types/structure.md`](types/structure.md) § Module map |
| Offline JAR gate | [`toolbelt/verify-module.sh`](toolbelt/verify-module.sh) | [`internal/verifymodule`](../go/internal/verifymodule/) | [`verify-module.bats`](../tests/verify-module.bats) | [`build-verify.md`](build-verify.md) § Verify |
| Live check of a deployed module | [`toolbelt/verify-live.sh`](toolbelt/verify-live.sh) (`n4kit verify`) | [`internal/verifylive`](../go/internal/verifylive/) | [`verify-live.bats`](../tests/verify-live.bats) | [`EXIT-CODES.md`](EXIT-CODES.md) |
| Station deploy | [`scripts/ng-deploy.sh`](../scripts/ng-deploy.sh) (`n4kit deploy`) | [`internal/ngdeploy`](../go/internal/ngdeploy/) | [`ng-deploy.bats`](../tests/ng-deploy.bats) | [`usage.txt`](../go/internal/ngdeploy/usage.txt) |

From the repository root, for example, run `(cd go && go test ./internal/mirrorhome)` and
`bats tests/mirror-niagara-home.bats`.

**Shared boundaries.** Check other callers before changing a shared package:

- `internal/verifymodule`: imported by `buildmodule`, `reportmodule` and `ngdeploy`.
- `internal/lint/rules/modulemap`: imported by `modulemap` and `reportmodule`.
- `internal/lint` and `internal/javasrc` (the lint engine and the Java scanner): both imported by `buildmodule`,
  `reportmodule`, `modulemap` and `verifymodule`.
- `internal/cli`: common command-line handling.

For example, `git grep -l '/internal/gradleenv"' -- go/cmd go/internal` finds consumers of the Gradle environment
helpers. Check both build and deploy tests when changing their shared settings.
