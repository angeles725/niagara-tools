# BUILD-LOOP — the operational cycle for one N4 module

The contract the launcher runs. Follow it in order; the gates are not optional.

## 0. Orient (before touching anything)
- **Run a current kit:** `scripts/kit-resolve.sh` (niagara-tools repo root; the launcher runs it first) must print
  `KIT=<path> SHA=<sha> (origin/main, clean)`. A clean kit-main worktree strictly behind origin/main is fast-forwarded
  automatically (`kit-resolve: refreshed <old>→<new>`). Exit 2 = the chosen kit is dirty, unfetchable, ahead of or
  diverged from origin/main (unmerged commits), or a stale `$BUILD_N4_KIT`/default checkout (never touched): fix as
  printed before any build or gate. `toolbelt/build.sh` runs it too, on its own kit: the first stdout line is
  `==> kit: KIT=<path> SHA=<sha> (origin/main, clean)`, a kit behind origin/main is a FAIL (exit 10) before gradle, and
  `BUILD_N4_KIT_CHECK=0` skips it. It lives in `scripts/` because toolbelt scripts never call version control
  (kit-links L2). `[ev: retro r10-stale-kit-resolution Δ1]`
- `corpus-nav find "<topic>"` — read the matching blocks. 90% is already documented; don't re-derive.
- Read the EXEMPLAR source for the type (SOURCES.md), verbatim — not from memory.
- **Reference first:** when the user supplies a reference implementation (a course lab, a vendor sample, an earlier
  module of theirs) or their own code for the same exercise, mirror it and the user's style (names, layout,
  permission file, palette) first, and state each deviation with its reason. For course code, apply the
  "what not to copy" fixes (niagara-research corpus B1242 §1242.4) only as named, opt-in changes. The N4 Developer
  course is a primary exemplar source: blocks B1230-B1258, synthesis B1242.
  `[ev: retro n4-course-as-exemplar-source Δ2]`
- Copying a reference file whole (diff first) and work on a laptop running Workbench: `METHODOLOGY.md` § Hands-on work.
- Pick the module type (SKILL.md decision table) → load `types/<type>.md`.
- **Read the client's version ledger before the first write of a new session on that client:** `odd/VERSION-LEDGER.md`
  in the client repository (scaffold: `templates/VERSION-LEDGER.md`). Check its `Class` column against the classes the
  new work is likely to hit — the template's "Root-cause classes" table maps typical new work to classes and is the only
  copy of that map — and read those rows' prevention deltas first. Verify a candidate against the CLIENT's own history,
  not just this session's. No ledger yet → create it from the template at this session's close.
  `[ev: retro panccadia-version-defect-ledger Δ2]`
- Roots of one client pin their own `niagara_home`: `toolbelt/preflight.sh` WARNs `sibling-home` on a mismatch.
- A newer version of a related tree (the same module, directory or repository) is its `version-drift` WARN, which
  names the relation: check you are in the checkout that was delivered before you edit. `[ev: issue #1749]`
- Before you change an existing module, run `toolbelt/n4kit.sh --context-json --module <module-root> "<request>"` and
  read `types`: the slots of the framework types the module uses, taken from the type index. `[ev: issue #1771]`

### 0.a Orient from BUILD-STATE (before touching anything)
- Run **`toolbelt/orient-guard.sh <module-root>`** — asserts that the module root is under the sole legal build prefix
  `<client-path>/` (defined below); exit 1 = wrong location, abort (the FAIL row names the prefix it
  compared); exit 3 = usage (an argument starting with `-` too: spell such a path `./-name`); exit 0 (PASS or WARN) =
  proceed. A module root that does not exist yet is judged by its longest existing ancestor plus the rest of its text.
  Set `BUILD_N4_CLIENT_OVERRIDE=1` (the old name `BUILD_N4_CLIENTE_OVERRIDE` still works; the English one decides
  alone when it is set) to warn-and-pass on an exceptional path.
  **`<client-path>`** is `$HOME/modulos_niagara_n4/Cliente` by default: the one folder under `$HOME` that holds every
  module root. Set `BUILD_N4_LEGAL_ROOT_SUFFIX` to another folder below `$HOME` (for example `work/lab`; slashes at
  either end are ignored, a `..` component is exit 3) when your modules live elsewhere. There is no kit config file,
  only the environment.
  `[ev: retro module-worktree-location-retro]` `[ev: retro go-toolbelt-small-port Δ1]`
- Run **`toolbelt/kit-state.sh build-state`** and read the module you are about to build in its output. `BUILD-STATE.md`
  is GENERATED from the committed `BUILD-STATE.src.md` + `ledger.d/` and NOT committed, so never trust a local copy you
  did not just regenerate (`--write` materializes it; the `.githooks` do so on every pull).
  `[ev: retro ledger-generated-not-committed]` From its `build-state.v1` envelope + prose, tell the operator in ONE
  line:
  `<module> · built <last_build>/gate <verify_gate>/deployed <deployed> · next: <last_session tail> · open_issues=N · retro_pending=Y/N`.
- One entry command: **`toolbelt/n4kit.sh <verb>`** (`new`, `build`, `deploy`, `lint`, `state`, `doctor`, `verify`) runs
  the tool behind each verb with its arguments unchanged and keeps its exit code; `n4kit.sh help [verb]` lists them and
  `n4kit.sh exit-codes` prints the one exit-code table (`EXIT-CODES.md`). The tools below keep working on their own.
- If `retro_pending: true`, the previous session left an OWED retro — writing it is the FIRST task unless the operator
  redirects.
- If the module has no section, this is a first build — say so, and add its section at close.
- `toolbelt/sweep-build-state.sh --age --today <YYYY-MM-DD> <retros-dir> <INDEX>` with `<INDEX>` = a file holding
  `toolbelt/kit-state.sh retro-index` output — retro-debt aging; call at orient and again at close.
- Resuming: list the newest files of the working tree before trusting a session summary (`METHODOLOGY.md` § Hands-on
  work).
- **Meta-work exemption:** auditing the kit / tooling / a retro, or a single one-off question, does NOT gate on orient —
  say so and proceed (mirrors the research-sdd PASO 0 exemption).

### 0.b Preflight (before the first build)
- **A new or suspect machine: run `scripts/doctor.sh` first.** One row per check (Java 8 toolchain, Niagara installs,
  signing configuration present, disk and GOCACHE budget, git hooks, installed-skill drift, `gh` auth), each PASS, WARN
  or FAIL with the fix; `--json` for a document, `--strict` to fail on a WARN. It runs `preflight.sh` (jdk8 row),
  `host-budget.sh`, `install-hooks.sh --check` and `check-skill-drift.sh --all` and never reads signing material
  (existence and readability by stat only). `[ev: issue #1552]`
- Run **`toolbelt/preflight.sh <niagara_home> <gradle-root>`** — automates win-path, jdk8, plugin-pin, jar-lock checks;
  exit 0 = all clear. Pass **`--plugin-version <v>`** (or export `NIAGARA_PLUGIN_VERSION`) when the build overrides the
  plugin: plugin-pin then checks the version gradle will actually use instead of re-deriving a `settings.gradle.kts`
  default that may have drifted from this `niagara_home` (`build.sh` forwards its own `--plugin-version` automatically).
- **`build.sh` also asks for node + acorn before gradle when a `<mod>-ux/src/rc/vendor` holds a `.js`/`.mjs`/`.cjs`
  file** (what report-module's vendor-floor check parses them with): without them it is exit 10 naming the command,
  `npm install --prefix <toolbelt>/eslint` (or `KIT_ACORN=<acorn package dir>`, `KIT_NODE=<node binary>`), instead of
  a `vendor-floor` SKIP after the whole build. The kit never installs it for you; `--no-preflight` skips the check.
  `[ev: issue 1116]`
  `[ev: retro continuous-fan-post-defrost-delay Δ1]` For a project you did not generate (course zip, vendor sample) add
  **`--sample`**: the `sample-*` rows check the retarget (`niagara_home` present + same version, no `<…>` user-home
  placeholder, root signing block, no shipped `build/`). `[ev: retro n4-course-signed-jars-gate-fix Δ6]`
- Run **`scripts/check-client-source.sh --build-state BUILD-STATE.src.md --module <MOD> <module-root>`** — is this
  checkout the module's declared `source_of_truth` (`<path>@<branch>@<commit>`)? WARN when the module root is not in a
  git work tree or the field is undeclared/`unknown`; FAIL on a detached HEAD, the wrong checkout, the wrong branch, or
  a HEAD behind the declared commit (stale). Local refs only, never fetches. A `--build-state` file that is missing, or
  exists and cannot be read, is an environment fault (exit 3, no row), never "undeclared"
  (`go/internal/checkclientsource` `TestUnreadableBuildStateIsAnEnvFault`) `[ev: retro go-check-scripts-ports Δ2]`. It
  lives in `scripts/` because toolbelt scripts never call version control (kit-links L2); a FAIL means you are about to
  build from the wrong tree — stop and switch. `[ev: retro client-source-of-truth Δ1]`
- **A fix branch must start from the installed line:** before building a client fix branch, run
  **`scripts/check-installed-line.sh <client-repo> <branch> <installed-ref>`** (`<installed-ref>` = the commit whose
  jars are on the station). Exit 1 = a GROUP `build.gradle.kts` would ship a `defaultModuleVersion` lower than installed
  (`DOWNGRADE`), drop an installed group (`MISSING`) or carry a suffix that cannot be compared (`INCOMPARABLE`) — rebase
  the fix onto the installed line, never build it; exit 2 = unknown ref or nothing to compare. Local refs only, never
  fetches. A GROUP under a path git quotes (a non-ASCII directory) is compared like any other, because the file names
  are read NUL-separated, so a 5.1 -> 5.0 downgrade there is exit 1, never skipped (`go/internal/checkinstalledline`
  `TestMainComparesAGroupUnderAPathGitQuotes`) `[ev: retro go-check-scripts-ports Δ1]`.
  `[ev: retro r10-installed-line-guard Δ1]`
- **The client-identifier guard runs at commit time, and preflight names the delivery requirements.**
  `.githooks/pre-commit` and `commit-msg` (`scripts/install-hooks.sh` activates them) hand niagara-go's `client-guard`,
  unchanged, a snapshot commit of the STAGED tree and of the proposed message, so a client name in a retro, an evidence
  tag or a commit message is refused before a commit exists and not by the pre-push refusal after it, when only a
  history rewrite fixes it; `git commit --no-verify` skips it and pre-push still runs
  `[ev: retro delivery-guards-and-ui-contrast Δ1]`. The hooks are plain bash with no Go build, so a work tree whose Go
  code does not compile can still commit. The message guard drops only the `commit -v` diff, found by structure and not
  by git's translated comment text, refuses a message file it cannot read, and runs on bash before 4.4 and git before
  2.31 `[ev: retro kit-p1-security-guards Δ5]`; it reads comment lines too, because `commit -m`/`-F` and
  `--cleanup=verbatim` keep them, so nothing git may store goes unread (the first plan, a cleanup-aware `client-guard`,
  was replaced by this) `[ev: retro kit-p1-security-guards Δ7]`. Two limits stay in niagara-go, whose `client-guard` is
  a binary built from another repository: its refusal text says "push refused" at commit time, and it does not read
  binary content or file paths (a name only in a binary file or only in a path is not refused at pre-push or at commit
  time). Both are owed there and tracked as an `open_issue:` in `ledger.d/2026-11-23-fold-guards-misc.md`:
  `[deferred: retro kit-p1-security-guards Δ3]` `[deferred: retro kit-p1-security-guards Δ11]`. When the gradle root
  lies in a kit checkout, `toolbelt/preflight.sh` prints one PASS `delivery` row naming what pre-push asks of a kit
  change (a `changelog.d/` fragment, a `ledger.d/` fragment committed alone, a pending retro, or the trailers), so they
  are written with the change `[ev: retro delivery-guards-and-ui-contrast Δ2]` (`go/internal/preflight/delivery.go`).
- **What the kit's git hooks trust (#1566 C11, G2, G3):** a hook is a local convenience, not a security boundary; the
  server-side CI checks of the merge commit are the authority. Three limits, each by design:
  - *pre-push builds its gate from the tree it checks.* `.githooks/pre-push` runs `go/bin/pre-push`, rebuilt from the
    Go sources of the work tree the push is made from (`go-tool.sh`), and that binary runs `scripts/ci-local.sh
    --changed` and the toolbelt checks from the same tree (`go/internal/prepush/cilints.go`): a branch that edits the
    gate, or a work tree with uncommitted edits, is gated by its own code. A tree with no `scripts/ci-local.sh` skips
    the CI-lint step with one named line (`pre-push: CI lints SKIPPED — no scripts/ci-local.sh in the work tree`),
    never silently; a missing Go toolchain or a failed build refuses. Review a change to `go/internal/prepush/`,
    `scripts/ci-local.sh` or `.githooks/` as a change to the gate itself.
  - *The client-identifier guard fails closed only where there is a denylist.* `pre-commit` and `pre-push` hand the
    staged tree, the message and the pushed refs to niagara-go's `client-guard`. With `client-guard` off `PATH` they
    refuse when `NIAGARA_CLIENT_DENYLIST` (else `~/.config/niagara-private/client-denylist.txt`) exists or cannot be
    examined, and go on with one named notice when there is none: a machine with no denylist has no name to look for,
    and refusing every commit there would make the hooks unusable in a clone that never held client data. That is the
    decided behaviour, so the check is open on a machine with neither the guard nor a denylist (`--no-verify` skips the
    hook anyway); the kit's rule of no client names in the repository is still enforced by the lints CI runs.
  - *post-merge runs code from the tree it just merged.* `.githooks/post-merge` (and post-checkout, post-rewrite and
    post-commit) rebuild and run `kit-state` and `scripts/install-hooks.sh --ensure` from the checkout after every pull,
    so pulling a branch executes that branch's Go and shell. Pull and check out only refs you trust, as for any build
    you run; the hooks never block git and print one named line on a failure. `scripts/install-hooks.sh --uninstall`
    turns them off, and `--force` of the installers keeps what it replaces (`pre-push.bak`, `n4kit.previous-hookspath`).
- **JDK 8** present (`ls /usr/lib/jvm`).
- **A second local test station** needs its own ports: in the new station's services set Fox 4911 → 4912 and Web
  443 → 444, then **save** the station, or nothing is written and the two stations collide.
  `[ev: corpus B1416 §1416.5 a]` `[ev: retro course-recordings Δ4]`
- **niagara_home chosen** = the LOWEST target version you must support, AND its pinned gradle plugin version (from
  `settings.gradle.kts`) is present in `<niagara_home>/etc/m2` — each install ships only one (build-verify.md).
- **Station live?** A running station LOCKS its `modules/<mod>.jar`. Free the lock FIRST (close Workbench, or stop a
  non-production station) and build directly; use a mirror (`toolbelt/mirror-niagara-home.sh`) ONLY for a live
  production supervisor you must not stop — see build-verify.md §Building against a running station.
  [ev: retro coldroompan-dashboardpan-freeze-stat-leds · B2]
- **This module's build target may differ from the last one's — read THIS module's `gradle.properties` +
  `settings.gradle.kts`:** a sibling in the same client repo can target a different `niagara_home` + plugin (e.g.
  ModuleA → PowerB 4.15.3 / 7.6.22 vs CompPan → Honeywell 4.14 / 7.6.17); never carry over the previous module's
  target. [ev: retro module-palette-and-build-target · B6]

### 0.c Classify the change by blast radius — BEFORE the first write
Pick the tier from what the change can MOVE in the plant, not from its file count or effort. Record the tier and
its evidence (which slots control logic reads — staging, commands, modes — and whether the new ones are among them)
as the FIRST line of the feature doc; a P0 change has no feature doc, so it records the tier and evidence as the
first line of its commit message body instead. `report-module.sh --feature-doc <file>` (`build.sh --feature-doc
<file>` forwards it) prints an ADVISORY row when the feature doc has no tier line, no `## Behavior decisions`
content or no `## Checks skipped` heading. The tier sets the ceremony and a wall-clock budget; the
non-skippable check floor (§5) applies to every tier.

| Tier | What it covers | Budget | Ceremony |
|---|---|---|---|
| **P0 Cosmetic** | HMI copy, CSS, a default value, a comment; no slot/schema change | ≤ 10 min | inline, no feature doc, no delegated writer; build the one touched group; structural readback replaces review and design ceremony — the §5 floor still runs (a pure copy/CSS/comment change records its RED/GREEN as `n/a (no behavior change)`; a default-value change gets its focused RED/GREEN) |
| **P1 Additive indicator** | a new READONLY/alarm-only slot + its UI mirror, never read by staging/commands/modes | ≤ 25 min | feature doc, one writer given the recipe map (`skill/SKILL.md` § Recipe), one focused pure test of the new latch run with the feature ENABLED, touched groups built |
| **P2 Control** | changes a state machine, staging, rotation, protection, defrost | ~45-60 min | the sequence restated in field terms and confirmed first (`types/logic.md` § RT control logic), the Behavior decisions gate (§1), the design-shard checklist (`ORCHESTRATION.md` §3), full TDD, native review |
| **P3 Structural / deploy risk** | a facet/unit, persistence, schema rename, boot path, link-target flags | no cap | P2 + the structural checks before deploy (unit exists on the target, no `READONLY` on a link-in target, consumer-impact notice) + a boot smoke on the target distribution and version |

- Classify BEFORE the first write; reclassify (and say so in the feature doc) when exploration shows the change
  reaches a higher tier. A P0/P1 change that turns out to touch a slot control logic reads is P2.
- A run that exceeds its tier budget records the overrun (planned vs actual, and which phase ate the time) as retro
  input — an overrun is evidence to tune the budgets, not a failure to absorb silently.
- Speed comes from the tier and from reused maps, never from dropping the floor.
  `[ev: retro panccadia-commissioning-lessons Δ14]` `[ev: retro change-tier-time-budgets Δ1]`
- **CI also gates the PR size:** over 400 authored changed lines fails (`scripts/pr-size.sh`; the `size:exception`
  label waives it). The local pre-push check only warns, so plan the chain of small PRs before the push.
- **Size review candidates at planning time:** when the feature forecasts more than ~1000 authored lines (adapter +
  generated slotomatic region count), plan one native review per work-unit commit from the start — review each commit
  from a detached worktree (`git worktree add --detach <wt> <commit>`) against `--base-ref <parent>` — instead of
  discovering a lens context-budget stop at the end on the accumulated diff. `[ev: retro comppan-pressure-staging Δ1]`
- **Review sizing for every candidate, kit docs and retros included:** native review stops a candidate over about
  500 changed lines with `lens_context_budget_exceeded`. Plan large work as a chain of commits of at most ~400
  changed lines; review each one with `--base-ref <exact parent SHA>` (a SHA, never `origin/main`, which moves
  under the review), then open one PR for the chain (PR #270). After review, bring main in with
  `git merge origin/main` into the branch, never a rebase: a rebase rewrites the reviewed commits, so their review
  no longer covers the bytes that merge. `[ev: retro r8-t22-retro-deltas Δ6]`
- **Keep the generated bundle out of a reviewable slice:** commit the generated `dist/` bundle
  (`types/frontend-standard.md` § 5) in its own commit, or exclude it from the review candidate. With the bundle
  inside, a dashboard feature cannot be reviewed whole: its candidate stopped with `lens_context_budget_exceeded`,
  and only the range after the bundle's commit was reviewed. `[ev: issue #919]` (retro R11 ΔB4)

## 1. Design
- State the module's job, its profiles (rt/ux/wb), and the slot/endpoint contract in one paragraph.
- For a dashboard: the facade slots (display link-in + writable config), the servlet routes, the JSON `{v,st}` contract,
  the HMI resolution.
- **New module skeleton:** run
  `toolbelt/scaffold-module.sh <ModuleName> <out-dir> --vendor <v> [--target-version <x.y>] [--plugin-version <x.y.z>] [--type logic|dashboard|driver|library|service|rpc-endpoint|servlet-data|bajascript-data|background-worker|history-chart|third-party|wb] [--with-doc] [--with-offload] [--with-sample export]`
  to emit a pre-slotomatic tree from `fixtures/MinimalPan` (logic, the default), `fixtures/MinimalDash`,
  `fixtures/MinimalDriver` or `fixtures/MinimalLibrary` (a library with no palette, one sample class and its test
  from `templates/library`; its module map declares
  `type: library`, which `lint-structure` L5 needs, `types/utility-lib.md` § 6; `--type history-chart` also starts
  from it, with `templates/history-chart` laid over it, `types/queries.md` § 10; so does `--type wb`, with
  `templates/wb-field-editor`: an `-rt` struct and its component and a `-wb` field editor, rung 1 of
  `types/wb-widgets.md`) `[ev: retro doc-coverage-audit Δ10]`
  `[ev: retro doc-coverage-audit Δ23]`; exits 0 ok / 2 usage (also no `--vendor`, or a version of another shape, before
  anything is written) / 3 env (skeleton missing). `--target-version` defaults to **4.14** (the plugin follows it, see
  `PREREQS.md`): a 4.15 station needs `--target-version 4.15`. `--vendor` has no default: it is the module's vendor
  and, lowercased, its Java package segment. [ev: retro campaign7-tool-integration]
  `[ev: retro build-kit-bench-session Δ11]` Option values are literal text: `--vendor 'A&B'` is emitted as typed, and
  no option value is read as a sed replacement (`go/internal/scaffoldmodule` `TestOptionValueIsLiteral`) `[ev: retro go-scaffold-module-port Δ1]`.
  `--with-offload` (logic only, else exit 2) adds the fixture's async-offload component (`BPanOffload`), its two
  station tests and their `moduleTest-include.xml` entries, the `MANAGE_EXECUTION` request, and the palette, lexicon,
  `module-include.xml` and module-map rows (`types/actions.md` § 2). `--type service` is a minimal service with one
  pure class and no `kitCommon`; `--with-sample export` (service only, else exit 2) emits the export-job sample with
  `kitCommon` instead (`types/service.md`) `[ev: issue #1747]`. `--vendor` is
  validated before anything is written: lowercased it must be one Java package segment (no `/`, `..`, whitespace or
  leading digit), else exit 2 naming the value `[ev: retro go-scaffold-module-port Δ3]`. A failed emit removes the
  partial `<out-dir>/<ModuleName>` it created and says so (`TestFailedEmitRemovesThePartialTree`,
  `TestASignalDuringTheCopyRemovesThePartialTree`) `[ev: retro go-scaffold-module-port Δ4]`. The dashboard `-ux` servlet
  overrides `doGet`/`doPost(WebOp)`, never `doService(WebOp)`, which is not a `BWebServlet` method and failed
  `:<Mod>-ux:compileJava` on 4.14 and 4.15 (`types/dashboard.md` override contract; `tests/scaffold-module.bats`
  TC-DASH3). `[ev: retro r10-scaffold-station-test Δ6]`
- **One-page card per module kind:** `quickref/<kind>.md` (logic, dashboard, driver, library, service,
  background-worker, data-access, third-party, wb) lists the steps, commands, FAIL lints and files to touch of the
  kind. It is generated: `toolbelt/gen-quickref.sh` rewrites the cards and `toolbelt/gen-quickref.sh --check` lists
  the stale ones (advisory: `ci-local` WARNs, nothing fails). The data-access card shows the `rpc-endpoint` scaffold
  tree (`servlet-data` and `bajascript-data` are the other two types of its guide).
  Never edit a card by hand. `[ev: issue #1575]`
- **Matrices:** `toolbelt/kit-matrix.sh` rewrites `matrices/*.md` from their JSON (what each module type has and lacks;
  what changes between 4.13, 4.14 and 4.15) and `--check` fails on a stale table. `toolbelt/kit-matrix.sh cve <version>`
  lists the known CVEs of a station's exact version. `[ev: issue #1772]`
- **Toolbelt launchers that repeat one stanza are generated:** `toolbelt/gen-launchers.sh` rewrites their body (from
  `set -u` to the end; the `#` header stays hand-written) from `toolbelt/launchers.tsv`, and
  `toolbelt/gen-launchers.sh --check` exits 1 naming a hand-edited one (a hard `ci-local` gate). A new plain launcher
  gets a table row; a launcher with its own logic stays out of the table. `[ev: issue #1551]`
- **A dashboard ships its own login:** a `BLoginTemplate` subclass in its `-rt` part, selected through
  `Services/WebService.loginTemplate`; the dashboard scaffold emits it with its activation rule and tests
  (`types/dashboard.md` § The module ships its own login). `[ev: issue #847]`
  `lint-structure.sh` L18 FAILs a `BLoginTemplate` subclass outside a dashboard `-rt` (a separate `<X>Login` module,
  or a login in a `-ux`/`-wb` part); a servlet on Niagara's stock login is not flagged. `[ev: issue #1120]`
- **A module that bundles a third-party Java library:** read `types/third-party-libraries.md` first (embed with
  `uberjar` or a shared library module consumed with `api()`; relocation, signing, licence, Java 8 bytecode, offline
  builds; scaffold it with `--type third-party`). Check the built jar with `toolbelt/lint-third-party-jar.sh`
  (`report-module` runs it) and, before adding a second module that carries the same library, list the packages
  already shared on the target install with `toolbelt/module-package-overlap.sh --counts <niagara_home>/modules`: the
  module class loader never loads a later copy of a class name. `[ev: issue #1581]` `[ev: corpus B1125 §1]`
- **Porting from a sibling module (before copying any file):** a copy carries the sibling's old defects and its
  retired designs into a build that passes `verify-module`.
  1. Run the lints (`lint-structure.sh`, `lint-instance-type-order.sh`, `lint-private-api-import.sh`) on the source
     at the exact revision being copied, not only on the new tree; a finding there is a defect you would import.
  2. Check that the sibling has not retired the design: read the history of its spec and changelog for a later
     version that moved or replaced it (a login module folded into the dashboard `-rt`, a renamed type). Copy the
     sibling's current design, not the old revision's.
  3. Prefer the kit template over a copy: `scaffold-module.sh` and `templates/` (e.g. `templates/dashboard-login`)
     are linted and current; a copy is only a source of the logic that is truly module-specific.
  `[ev: issue #1120]`
- **A module built from an older template: `toolbelt/template-drift.sh <module-root>`.** A fix made to a template
  after a module was scaffolded (the login's first screen, the export's formula-safe cells) never reaches it. The tool
  reads the sources (read-only), fingerprints the template classes and methods, and prints per root the template, the
  shape found (old or current), `kit-common=yes|no` and the kit fixes missing, named by what they do; `--summary`
  prints counts only. Exit 0 current, 1 an old shape, 2 usage, 3 no module root. A hit is fixed by taking the
  current template's adapters and the `kitCommon` module (`templates/kit-common`, with its upgrade note), not by hand-patching
  the copy. Run it on a module you did not scaffold, and before an upgrade, with the lints above. `[ev: issue #1572]`
- **Behavior decisions — HARD gate before the first source write of any rt control, protection, automatic action
  or operator-facing UI change:** list every behavior the code must decide that the user has not stated explicitly
  (generate the list from the question catalog in `METHODOLOGY.md` § Domain correctness, not from memory). Each one
  becomes a question with 2-4 concrete options — the recommended one first and marked, each with its field
  consequence in plain terms — plus a free "your own option" answer (format: `skill/SKILL.md` Execution Steps). No
  behavior on the list is coded until the user answers. Record the answers in a `## Behavior decisions` table in
  the feature doc (question, options shown, answer, who, date). This extends the field-terms confirmation of an
  ambiguous phrase (`types/logic.md` § RT control logic) to EVERY unstated behavior.
  `[ev: retro behavior-decisions-ask-dont-assume Δ1]`
- **Start the feature doc from the template:** copy `templates/feature-doc/feature-doc.md` to
  `odd/tasks/<feature-name>.md`. It carries `## Specs`, `## Behavior decisions` and `## Tasks` in that order, so the
  decisions table exists before the first task is coded and the gate cannot be met only in the `## Log`; it also
  carries the `## Checks skipped`, `## Assumptions still open` and `## Consumer impact` sections that §5, §7 and
  `METHODOLOGY.md` ask for. `[ev: issue #921]` (retro R11 ΔB7)

### 1.a New-module bring-up (before the first build)

`scaffold-module.sh <ModuleName> <out-dir> --vendor <v>` writes the gradle root at `<out-dir>/<ModuleName>`
(`settings.gradle.kts`, `gradlew`, already executable, and a `.gitignore` for `.gradle/`, `build/`, `_backups/` and
`.last-deploy-sha`); the module's parts are one level below, in `<out-dir>/<ModuleName>/<ModuleName>/`. Four steps
MUST happen before running `toolbelt/build.sh` for the first time. (Workbench's New Module wizard instead defaults to
the Workbench user home; point it at the client tree that `orient-guard.sh` accepts, never the user home.
`[ev: corpus B1417 §1417.3 p]`) `[ev: retro build-kit-bench-session Δ18]`

1. **Signing:** the scaffold's second output line asks for it. Set `niagaraSigningAlias` and
   `niagaraSigningProfile` (gradle properties, user-level `gradle.properties` or `build.sh --gradle-prop k=v`) to the
   module's own key before the first build: the emitted root sets `allowDefaultProfile.set(false)`, so `:jar` fails
   without a profile, and the gate checks the signer against that alias (`build-verify.md` § Signing per deploy
   target). A root without the `niagaraSigning {}` block (`templates/signing-root.gradle.kts`) makes `build.sh`
   exit 10 before gradle when an alias is configured. For a first build or a bench,
   `templates/signing-profile.xml` is a throwaway profile to copy outside the repository: the fully qualified
   `profileType` (the short class name fails `:jar` with `Could not determine class for profile`), the store keys and
   the one `keytool` command with the code-signing key usage. `[ev: retro build-kit-bench-session Δ6]`
2. **Set the host build-location keys once per machine, in the user-level `gradle.properties`:**
   `niagara_home`, `niagara_user_home`, `nodeHome`, and `org.gradle.java.installations.paths` go in
   `~/.gradle/gradle.properties` in WSL/Linux, `%USERPROFILE%\.gradle\gradle.properties` on Windows
   (`$GRADLE_USER_HOME/gradle.properties` when `GRADLE_USER_HOME` is set),
   never in the repository; the repository keeps only the machine-independent
   `org.gradle.java.installations.auto-detect=false` (lint-structure L12). Gradle reads that file before the build
   root's `gradle.properties` and a command-line `-P` beats both, so `build.sh -P…` keeps working
   (`[ev: https://docs.gradle.org/current/userguide/build_environment.html, read 2026-10-24]`).
   lint-structure L10 WARNs any of the four keys left in a client `gradle.properties` (and FAILs them inside the kit's
   `fixtures/` or `templates/`, and `user_home` anywhere: `types/structure.md` L10).
   `[ev: retro r10-user-level-gradle-keys Δ1]`
   > **Superseded (2026-10-24, R10-D8):** "copy `niagara_home`, `niagara_user_home`, `nodeHome`, and
   > `org.gradle.java.installations.paths` from an existing sibling … Do NOT leave the scaffold's
   > commented-out (auto-detect) JDK/node block: a commented block … fails reproducibility on a Windows
   > `gradlew` build." The user-level file gives the Windows build its paths without committing them.
3. **Plugin version:** each Niagara installation ships exactly one niagara-module plugin version (its `etc/m2`).
   Scaffold with `--target-version <x.y> --plugin-version <x.y.z>` of that installation, or align
   `gradlePluginVersion` / `settingsPluginVersion` in `settings.gradle.kts` afterwards
   (`build-verify.md §Build target & plugin version`); preflight's `plugin-pin` row FAILs a version the home does not
   hold.
4. **Run `toolbelt/preflight.sh` + first build, then commit:** `preflight.sh <niagara_home> <out-dir>/<ModuleName>`
   validates the environment (§0.b); then
   `toolbelt/build.sh --first-deploy <out-dir>/<ModuleName> <ModuleName> <niagara_home>` (never deployed: no schema
   baseline yet; a real home, not a mirror, also needs `--install-into-home`) runs the first full
   clean+slotomatic+jar+verify cycle. The first build rewrites the scaffolded sources
   (slotomatic adds the generated region), so `git init` (when the tree is new) and commit after it: the deploy
   records the deployed commit in `.last-deploy-sha`, and outside a git work tree it only prints a NOTICE and records
   nothing. `[ev: retro build-kit-bench-session Δ8]`

`[ev: corpus B1016]`

## 2. Build the layers
- Follow `types/<type>.md` + `METHODOLOGY.md`. Keep a facade pure; keep control logic in rt; keep UI in ux/wb. For
  framework-extension authoring (custom service, ORD scheme, point extension, analytics node, job, watchdog): see
  `types/logic-authoring.md` (companion to `types/logic.md`).
- **What to READ for this layer, in priority order: `corpus-index.md`** — the curated map of the niagara-research corpus
  for module builders (B29–B1027). `corpus-nav FIRST` for a term; `corpus-index.md` for what to read by layer/priority
  (P0 before building).
- Apply the slot rules as you write each `@NiagaraProperty` (flags, facets/units, the annotation+generated+imports
  rule).
- **After editing a part's `*.gradle.kts`, Gradle-sync the IDE before you trust its imports:** a new `api(":x-rt")`
  (a module from another Gradle build or the install) or an `uberjar(...)` dependency does not resolve in IntelliJ
  until the sync runs. Keep the dependency block grouped NRE (Niagara Runtime Environment) / module / test. Forms:
  `types/module-wiring.md` §1.
  `[ev: corpus B1418 §1418.5 c]` `[ev: corpus B1419 §1419.4 a]` `[ev: retro course-recordings Δ5]`
- **A path mapped twice belongs in a recipe:** a read-only indicator carried from rt to the dashboard follows the
  cached hop list in `skill/SKILL.md` § Recipe — add a read-only indicator (rt → dashboard); start from the sibling
  slot you are mirroring instead of re-tracing the path. `[ev: retro change-tier-time-budgets Δ2]`
- **Parallel writer checklist (one module, several writers):** each writer, before it reports done:
  1. edits only the paths its brief lists, each under the `<module-root>/MODULE-MAP.md` row the brief names for it
     (`ORCHESTRATION.md` §3.c, Parallel SPA writers);
  2. runs `toolbelt/lint-module-map.sh --base <base-ref> <module-root>` and gets no FAIL row (a new source file in
     no row is MM4; a new test or vendored file in no row is MM8, which needs `--base`, the ref the change began at);
  3. runs the whole `npm test` of the `-ux` part (and the whole Java suite for a Java part), not only its own
     tests, and reports the counts.
  After the merge the parent runs the seam check once: the full suite plus `build.sh`.
  `[ev: retro kit-gzip-bundle-writer-briefs Δ3]`

## 3. Preview (UI types) — BEFORE compiling
- `~/.local/lib/niagara-go/bin/dashboard-preview --rc <mod>/src/rc --prefix /<mount>`
- Open `http://localhost:<port>/hmi` (1280×800 frame). Iterate design here — refresh, no build.
- **Operator preview + explicit OK is a REQUIRED gate before building any `-ux` change (not optional):** seed the mock
  with the state that triggers the new behavior (e.g. `Cuarto3/evapNValveState` to exercise the output LEDs), so the
  operator actually sees it. The mock does NOT run `-rt` logic, so the preview approves the DASHBOARD's behavior, not
  the physical rt effect — say that to the operator. An `-rt`/`-wb`-only change has no preview (approved by design +
  pure tests). [ev: retro self-retro-preview-gate-wsl-tests-live-verify · T5]
- **Look at the preview headless (WSL, no desktop):** `toolbelt/preview-shot.sh --serve <mod>/src/rc <file.png>
  [--prefix /<mount>] [--mock <json>] [--path /hmi]` starts `dashboard-preview` on a free port, waits until it
  answers, takes the shot at 1280×800 and stops that server. `toolbelt/preview-shot.sh <url> <file.png>` shoots a
  preview that is already running (`--size WxH`, `--budget ms`). Do not run the browser by hand with its defaults: a
  WebGL canvas is black without software GL (`--use-gl=angle --use-angle=swiftshader`; `--use-gl=swiftshader` alone
  gave no WebGL on Chrome 151-159), and the shot is taken before the poll fills the cards without
  `--virtual-time-budget`. The script passes both (default 25000 ms; `PREVIEW_SHOT_GL` swaps the GL flags). The
  browser is `PREVIEW_SHELL`, else the newest Playwright `chromium_headless_shell`, else `chrome-headless-shell` on
  PATH; none found is exit 3 with `npx playwright install chromium-headless-shell`. The server's PID is recorded in
  `~/.local/state/niagara-tools/preview-shot/server-<port>.pid` and only that PID is stopped, even when the shot
  fails. When you start a preview by hand, record its PID too and stop it by that PID (`ps -p <pid>`), never by a
  command-line pattern: a port still held by an older preview serves the old code. Open the PNG to review it.
  (issue #1126)

## 4. Build — the ONLY valid build
  An operator manual's screenshots come from one spec file: `toolbelt/manual-shots.sh [--out DIR] [--rc DIR | --base
  URL] [--only NAME]... [--dry-run] <spec>` runs `preview-shot.sh` once per shot and names each failed shot (exit 1
  after the others). `[ev: retro client-e-dashboard-live-check Δ9]`
- **ONE command does everything:** `toolbelt/build.sh <module-root=GROUP dir> <MOD> [niagara_home]` chains all four
  steps automatically: preflight (§0.b env checks) → gradle clean + slotomatic + jar → verify gate → report-module
  punch-list. It also runs the build-location WARN (§4.c) and the deployed-baseline drift gate (§4.c) around the gradle
  step. The agent runs one command, not four. Use `--no-preflight`, `--no-report`, and/or `--no-drift-check` to skip
  those bookend steps for inner rebuild loops where the environment is known-good and a full punch-list is not needed
  yet. `toolbelt/preflight.sh`, `toolbelt/verify-module.sh`, and `toolbelt/report-module.sh` remain available as
  standalone tools.
- **`build.sh` argument order:** the first argument is the GROUP directory (the `<gradle-root>`, the one that holds
  `gradlew`, e.g.
  `<out-dir>/<ModuleName>` of a scaffold, or `<client-path>/<site>/<client>`), NOT the module sub-directory. `niagara_home`
  (arg 3 or the env var `NIAGARA_HOME`) is REQUIRED — the script exits 10 (env) when it cannot resolve it. A client
  multi-project layout places `./gradlew` at the GROUP ancestor, so always pass the GROUP dir, not a profile dir.
  `[ev: retro tree-selection-and-schema-risk-baseline Δ3]`
- Three roles (build-verify.md §Doctrine): `toolbelt/build.sh` is the recommended WSL build (clean + slotomatic for
  every profile with sources + jar, then it calls the gate); `scripts/ng-deploy.sh --strict-slotomatic` is the station
  deploy wrapper (backup→build→prechecks→type-count verify→verify-module gate→copy, so a failing check leaves the
  station untouched; strict aborts if annotations changed without slotomatic; modes A/C only run slotomatic, -rt plus
  -ux in mode A when -ux is annotated; the version-bump precheck runs in every mode, the schema-risk precheck and the
  gate in modes A/C — exits in §5 below); `toolbelt/verify-module.sh` is THE gate, run on the built jars.
- Confirm: bytecode major **52**, jars **signed**, no raw-double facet. (build-verify.md)
- A client module is signed with ITS alias, not the development key: configure `niagaraSigningAlias` so `build.sh` hands
  the gate `--expected-signer` (a different signer FAILs the `signed` row); a
  `build.sh: WARN — no niagaraSigningAlias is configured …` line means the gate accepted any signature.
  An alias with a root that has no `niagaraSigning {}` block is refused before gradle (exit 10): the plugin would
  ignore it and sign with the throwaway key; the message gives the `cat templates/signing-root.gradle.kts >>
  build.gradle.kts` command. `No private key for <alias> found` makes `build.sh` print the profile, its keystore and
  the aliases it holds (never a password; exit stays 30). (build-verify.md)
- **Record the alias once** in the module's `build-state.v1` envelope: `expected_signer: <alias>` (optional;
  `unknown` or no field records nothing; `sweep-build-state.sh` fails a value that is not an alias token). `build.sh`
  reads the envelope of `<MOD>` (`--build-state <file>`, else `<module-root>/BUILD-STATE.md` when that file exists,
  else the kit's `BUILD-STATE.src.md`). With no alias
  configured it hands the recorded one to gradle (and the gate's `signed` row); an alias configured by
  `--gradle-prop`, `ORG_GRADLE_PROJECT_niagaraSigningAlias` or `gradle.properties` that differs is exit 10 before
  gradle, naming both. Precedence: configured alias (must equal the record) > record > deployed jars' signer.
  A malformed record is exit 10 before gradle (the sweep fails the same text, exit 1): a value that is not an
  alias, the key twice in one envelope, two envelopes of `<MOD>` when one sets the field, or a line that mistypes
  the key (`expected_signer : x`, or indented). `ng-deploy.sh` reads the same record with the same precedence
  and the same `--build-state <file>` (a configured alias that differs, or a malformed record, is exit 10 before
  the build and the copy; only with no record does the deployed jars' signer decide), so a build and its deploy
  agree on the signer. `[ev: issue #1131, #1149]`
- **Record the Niagara version of the station with the module** (#1158): the envelope of `<MOD>` in
  `<module-root>/BUILD-STATE.md` (the module's own file, found before the kit's) may carry `niagara_target: 4.15.6.20`
  (2 to 4 dotted numbers) and `plugin_version: 7.6.22`; `unknown` or no field records nothing. `build.sh` fails
  (exit 10, before gradle) when `niagara_home` (for a mirror, also the installation it was made from) is another
  major.minor than `niagara_target`, or when `--target-version` / `--plugin-version` (or `$NIAGARA_PLUGIN_VERSION`)
  differ from the record; with the flags left out they default to it (`--target-version` to the major.minor), so the
  gate's baja `vendorVersion` check runs against the station's line. `ng-deploy.sh` refuses (exit 55, before the
  build) a `STATION_MODULES_DIR` of another major.minor. A malformed record is exit 10 (the sweep: exit 1). A build
  of a module against a mirror of another Niagara version than its station no longer ships as ready to install.
- A `gradle :jar` with the default JDK is NOT a build.

### 4.a Gradle task matrix (`niagara-module` plugin tasks) — when to run each

In the inner loop run only what the tier needs (P0: build the touched group; P1: the new latch test + that module's
existing pure suite); the full builds and the non-skippable floor run once at task close — §5.
`[ev: retro change-tier-time-budgets Δ3]`

Before each work-unit commit that touches a Baja adapter, run
`build.sh --compile-only <module-root> <MOD> <niagara_home>`: javac (`--release 8` when javac is 9 or later, so a Java
9+ API is an error here as it is under gradle's JDK 8; `-source 8 -target 8` for JDK 8's javac, which has no
`--release`; no annotation processing) over `<MOD>-{rt,ux,wb,doc}/src` against `<niagara_home>/modules/*.jar` and
`<niagara_home>/bin/ext/*.jar` (the NRE annotations and the servlet API live in `bin/ext`), with no gradle, no
Slot-o-Matic, no signing, no jar and nothing written to the module or the home; `--profiles` picks the parts. A
compile error prints javac's diagnostics and exits 30 (no source, or no jar in `modules/`, is exit 10). Pure JUnit
never compiles the adapters, so a helper a refactor deleted passes the pure suite and fails only at gradle.
Slot-o-Matic does not run: a property whose generated getter is not in the source yet (a fresh scaffold, or a slot
added since the last gradle build) fails as `cannot find symbol get<Slot>()`, so run one gradle build first.
Third-party jars are not on the class path either, so a clean `--compile-only` does not replace the gradle build. Live
run on a 4.15.6 mirror (2026-12-11): a fresh dashboard scaffold compiles except its two Slot-o-Matic getters.
`[ev: code go/internal/buildmodule/compileonly.go]` `[ev: retro client-e-dashboard-live-check Δ30]`

`run-pure-test.sh` compiles only the test and the pure sources it references, so a helper a refactor deleted from a Baja
adapter passes it and fails only at gradle. Export `NIAGARA_HOME=<mirror>` and it also compiles every source under the
part's `src/` with `javac -proc:none` against the jars of `<mirror>/modules` and the `build/libs/*.jar` of the
module's sibling parts, so a wb or ux adapter that uses rt types compiles once `build.sh` built the rt part (exit 3
naming the file and the sibling jars on an error, before the tests run; third-party jars and generated sources are
not on the class path); without it one NOTICE says the adapters were not compiled and the exit code is unchanged.
Run it with `NIAGARA_HOME` set before each work-unit commit that touches an adapter.
Name the class from the test file's own `package` line, not from its path (`test.com.x.FooTest` compiles but JUnit
cannot load it: exit 3, `class <name> not found; the package line of <file> says <pkg>`); a relative part dir is
made absolute. `run-pure-test.sh --all <part dir>` runs every `*Test.java` under `srcTest/` in one JVM and prints
`run-pure-test: N classes, M tests, F failures`; the exit code is JUnit's. A test that needs a station (TestNG) is
skipped with a notice, and the jars the part declares are on the class path. `[ev: issue #1115]` `[ev: issue #1769]`
`[ev: code go/internal/puretest/adapters.go]`
`[ev: retro client-e-dashboard-live-check Δ30]` `[ev: issue #1075]`

A client's WSL test runner takes `SCRATCH_DIR` (template `templates/run-tests-wsl.sh`), never a literal `/tmp`.
`run-pure-test --scratch` and `build.sh --scratch` take the caller's dir. `[ev: issue #1492] [ev: issue #1493]`
With neither `--scratch` nor `TMPDIR`, both tools still fall back to `/tmp` but print `WARN — TMPDIR is not set and
no --scratch` once, with the hint (a warning, not a refusal, so a caller that never set `TMPDIR` keeps working).
`[ev: issue #1510]`

| Task | Touches | When required |
|------|---------|---------------|
| `clean` | deletes `build/` outputs | always before a deploy build; exits 31 if station holds `modules/<jar>` lock — see station-lock recipe below `[ev: corpus B807]` |
| `slotomatic` | generates slot registry, dispatch, and `_BProxy` sources from `@NiagaraProperty`/`@NiagaraAction`/`@NiagaraType` | any annotation change; `build.sh` always runs it before `jar`; skipping compiles against a stale proxy `[ev: corpus B807]` |
| `compileJava` | compiles `.java` sources (incl. slotomatic output) | implicit; depends on `slotomatic` `[ev: corpus B807]` |
| `jar` | packages compiled classes into the profile jar | always (kit default; `build.sh` uses this, not `build`) `[ev: corpus B807]` |
| `build` | `jar` + `test` (JUnit) | only when JUnit tests must run alongside compile; heavier than `jar` alone `[ev: corpus B807]` |
| `moduleTestJar` | packages test classes for the `niagaraTest` framework | combined with `niagaraTest` only `[ev: corpus B807]` |
| `niagaraTest` | runs the `moduleTestJar` station tests (`BTestNg`) with the install's `test.exe` | only when Niagara-framework tests exist; needs a native Windows Niagara install and no running station (the runner refuses an install a station is using); from WSL run it with `toolbelt/run-niagara-test.sh run`, through `cmd.exe` on a throwaway copy of the install (`types/moduleTest.md` § Running from WSL), since a WSL-side Gradle discovers 0 tests `[ev: corpus B807]` |
| `bajadoc` | Baja API docs | release/on-demand only; not part of the normal build loop `[ev: corpus B807]` |

Safe combinations: `clean slotomatic jar` — the only correct kit build (`build.sh` default, per-profile).
`clean slotomatic build` if JUnit tests must run alongside. Avoid `jar` without `clean` (stale class outputs).
`[ev: corpus B807]`

- **Passing the REPO root instead of the GROUP dir** (a client repo nesting several gradle groups as siblings):
  `build.sh` finds no `./gradlew` in the argument or any ancestor, exits 10, and lists every gradle root up to 3 levels
  BELOW the argument — re-run with the one that holds `<MOD>/`. `[ev: retro comppan-fase2-amps-alarms Δ2]`
- **Dashboard profile pass-through:** `build.sh --ui-profile <hmi|lan|both|unknown> [--legacy]` forwards the module's
  BUILD-STATE `ui_profile` to `report-module.sh --profile` (and `--legacy`), so the automatic punch-list applies the
  same browser floor a standalone `report-module.sh --profile` run would. Without it, rc-scan runs with no profile.
- **JS tests of a `-ux` part run in the punch-list:** `report-module.sh` row `js-tests` runs
  `node --test <file>...` over the part's `srcTest/**/*.test.js` and `*.test.cjs` (files listed by the tool:
  `node --test <dir>` fails on Node 22), FAIL on a non-zero exit, SKIP with the reason when node or the test files
  are missing. By hand, the same form: `node --test <Module>-ux/srcTest/rc/*.test.js` (`types/frontend-standard.md`
  § 11). The specs of a dashboard scaffold are `*Spec.js`, which `js-tests` does not run: `node --test
  <Module>-ux/srcTest/rc/spec/<Module>{Contract,Devices,Session}Spec.js`. `[ev: issue #1124]`
- **Independent gradle groups build in parallel:** when a change touches modules in DIFFERENT gradle roots (e.g. a
  compressor group and a dashboard group), launch one `build.sh` per group concurrently (each in the background, then
  wait for both) instead of serially — each run has its own gradle root, its own jars and its own drift snapshot. Never
  run two builds on the SAME gradle root at once (gradle's project lock and `:clean` collide). Give a delegated writer
  the recipe hops (the files to touch and the sibling slot to copy) in its prompt rather than leaving it to rediscover
  them (the orchestration half is owed to `ORCHESTRATION.md`). `[ev: retro change-tier-time-budgets Δ5]`

**Station-lock recipe (exit 31):** `:clean` fails with "Unable to delete `<niagara_home>/modules/<jar>`" when a running
station holds the lock (`go/internal/buildmodule/patterns.go`, `logCleanLocked`). Fix:
`toolbelt/mirror-niagara-home.sh <niagara_home> <mirror_dir>` creates a writable mirror so the plugin can copy freely
without touching the live install (see §0.b). `[ev: corpus B807]`

**Module dependencies from the install (no station):** `toolbelt/nre-tool.sh deps <niagara_home> <module>` lists the
module parts `<module>` depends on, one per line. It runs the install's own `nre devkit:com.tridium.devkit.util.DependencyChecker`
(read-only, about 35 s to boot the runtime, `bin/nre.exe` from WSL). Exit codes: 1 when the install holds no such module;
3 when there is no `bin/nre` or the module name is bad. Run it after an install to check the `module-include.xml`
dependencies the station will resolve. (issue #851) `[ev: corpus B1453]`

**The type index (no station, no nre):**
`toolbelt/type-index.sh --niagara-home <niagara_home> [--source <docSource-dir>]` reads the install once into
`${XDG_CACHE_HOME:-~/.cache}/niagara-tools/typeindex/<version>.json` (outside the repository, never committed): every
`module:Type` of the `META-INF/module.xml` of `modules/*.jar` with its class, and per class its superclass and its
property, action and topic slots (kind, value class, and the `@NiagaraProperty` default literal when `--source` is
given). 4.15.6.20 gives 8826 types in 552 modules and 7025 properties, 980 actions and 162 topics from the docDeveloper
bajadoc. `type-index.sh check --version 4.15` says whether a version is indexed and
`type-index.sh slots --version 4.15 --kind action <module:Type>` lists the action slots of a type and its supertypes
(what bog-audit needs to know whether a link ends in an action, #1271). With no index the answer is exit 4 and
`type index not available, run type-index`, never a pass. `[ev: issue #1557]`

**The other `nre` build-time tools (`toolbelt/nre-tool.sh list` names them):** one helper runs a named tool with the
install's `bin/nre.exe` wired, so a build step calls `nre-tool.sh <tool> <niagara_home> ...` and fails on its exit.
An unknown tool is exit 3 with the supported list; exit 10 = nre cannot be started (not executable, exec format
error: the message names the nre path and the error) or, for `palette`, `wslpath -w` gives no Windows path; every
other exit is nre's own, passed through. Per tool:
- `deps <niagara_home> <module>`: `DependencyChecker`, read-only (above).
- `palette <niagara_home> <moduleDir>`: `PaletteGenerator` writes `<moduleDir>/module.palette` from the gifs under
  `src/` and REPLACES the file, so a hand-kept palette is lost: run it only on a clean tree, read the file it
  names on stderr, and review the result with `git diff`. It runs only on a module part directory
  (`module-include.xml` beside `src/`, the layout of `fixtures/MinimalDash/MinimalDash/MinimalDash-rt`) and needs
  `bin/nre.exe`: the class joins the path with a literal backslash, so a Linux `nre` writes a stray file, and
  a POSIX path handed to `nre.exe` does too, so with no working `wslpath` it refuses (exit 10) and runs nothing.
- `recompile <niagara_home> <dir|bog> [-alias:<a>] [-tsaUrl:<u>]`: `RecompileTool` recompiles and re-signs the
  Program objects of a bog, or of every bog under a folder. It never takes the password in argv (the process
  list and shell history show it): `-password...` is refused and nre prompts, so run it from a terminal. It exits 0
  after a missing file, a bad signing key or a Program that fails to compile, so when its output is piped the
  helper reads it: an `ERROR` line, or no `--- Processed <file>!` line, is exit 1. On a terminal nre gets the real
  stdout and stderr, so the helper judges by the bog files instead: no `*.bog` under the target rewritten is
  exit 1. Re-sign a bog you can restore from git.
`[ev: corpus B1453 §1453.4]` `[ev: corpus B1453 §1453.5]` (issue #851)

**Lex the BQL strings of a module, guides and dashboards (no station):** `toolbelt/bql-lex.sh [--niagara-home <dir>]
[--query <bql>]... [<file|dir>...]` runs the install's own `com.tridium.bql.compiler.BqlTokenizer` on every BQL string
literal of the `.java` and `.js` it reads, the `bql:` ORDs of `.bog` and `.px` files and the code of `.md` guides, in
one JVM start (a helper class is compiled once into `${XDG_CACHE_HOME:-$HOME/.cache}/niagara-tools/bql-lex/`, never
into the repository). One row per query: `OK` or `FAIL <error>: <query>` (also a `from` name with no module, a query
cut short), then a `SUMMARY` (`skipped` counts a query built at run time and a guide's sketch with `…`, `...` or a
`<placeholder>`:
never lexed, never guessed). The install is `--niagara-home` or `NIAGARA_HOME` (`modules/bql-rt.jar`,
`modules/baja.jar`, `bin/ext/nre.jar`); a JDK on `PATH` or `JAVA_HOME`. Exit: 0 all OK, 1 any FAIL, 2 usage, 3 no
install or a jar missing (never a pass), 4 no `java`/`javac`. It is a lexer only (`types/queries.md` § 10). It is
not a `report-module.sh` member: report-module runs on a bare checkout and this needs an install and a JDK, so run
it beside `verify-module.sh`, on the module's `src/` and its dashboards. `[ev: code BqlLexHelper.java:24-36]`
(issue #1556)

**Restart a lab station from the loop (no console window):** `toolbelt/lab-station.sh start|stop|restart <station>`
runs `<niagara_home>/bin/station.exe <station>` with its console on a named pipe the station holds, and waits for
`*** Station Started`. `stop` writes `quit` to the pipe and waits for `*** Station shutdown ***` (an orderly shutdown,
about 9 s on a 4.14 lab station), so the loop is: `build.sh` installs the jar (the replaced one is kept), then
`lab-station.sh restart <station>`. `console <station> heap|threads|version` reads one console verb; `--dry-run` prints
the plan. It stops only a station it started; a station run as a Windows service needs the platform daemon instead.
(issue #848)

**Observe a runtime behaviour on a lab station (no guess left in a guide):** `labs/README.md` has the `RuntimeLab` test
module (four components, safe when idle) and `go/bin/runtime-lab`, which drives six experiments (two users on one slot,
the thread of `changed()`, which queued ASYNC post wins, fan-out per browser, a monitor deadlock, `-doc` help in the web
profile) through the mcp-n4 writes. It prints the plan by default; a real run needs `--run --station NAME --url URL
--i-understand-this-writes` on a station named lab, test or prueba, and files one JSON report per experiment for the
corpus as `[CERT-live]`. The fan-out and web-help experiments are an operator checklist. (issue #1577)

**Read a platform daemon from the loop:** `toolbelt/plat-read.sh details|liststations|ipconfig` runs the plat verb
(through `plat script`) over TLS (`-secure`, port 5011) with the daemon user and password of a mode-0600
env file (`NIAGARA_PLAT_HOST`, `NIAGARA_PLAT_PORT`, `NIAGARA_PLAT_USER`, `NIAGARA_PLAT_PASSWORD`; default
`~/.config/niagara-private/lab-platform.env`). The password is masked in its output and the NRE boot log is dropped;
`--dry-run` prints the call. plat reads a missing credential with `System.console()`, which is null without a
terminal, so the credential reaches plat on the standard input of `plat script` (`-usr:`/`-pwd:`, with
`-noinput`; issue #1181): plat's command line is only `script`, so `ps` and `/proc/<pid>/cmdline` do not show the
password. The script splits a line on spaces, so a password or `--dest` with a space is refused. Verbs that change
the host or a station are refused. `liststations` lists only the stations the daemon manages, not one
`lab-station.sh` started. plat exits 0 even after a stack trace (a wrong password prints
`AuthenticationException`), so plat-read exits 1 and names the failure when the answer is a Java exception. (issue #850)
plat-read and station-pull kill plat after `--timeout` (default 60 s per call) and exit 4. `[ev: issue #1497]`

**Back up a daemon-managed station before a risky write:** `toolbelt/station-pull.sh --station NAME --dest DIR`
copies `~stations/NAME` with `plat fget -recurse` (same env file and masking as plat-read.sh), checks every CRC
`plat flist -recurse` lists against the copied files, and zips the copy to `DIR/NAME-<UTC stamp>.zip` without the
BackupService defaults (`--exclude-files`/`--exclude-dirs` replace them). It refuses a non-empty `--dest` (exit 3)
and exits 1 naming any missing file or CRC mismatch, because plat exits 0 even after a good copy and prints a
`niagarad version ?` exception, so the files decide, not plat. With `plat.exe` under WSL `--dest` must be under
`/mnt/<drive>`. `--dry-run` prints the two plat calls. It copies a running station: run `n4_save_station` first.
(issue #1169) The daemon serves only its own homes, so a station started by hand or by `lab-station.sh` from another
directory is out of its reach: `toolbelt/station-pull.sh --local <station dir> --dest DIR` skips plat, copies the
directory and zips it with the same exclusions and summary line. The station name is the directory's name; there
is no CRC listing, so instead a file whose size or modification time changes during the copy (a `config.bog`
mid-write) fails the run with exit 1 and its name: run `n4_save_station` first, then pull again. It refuses a
directory with no `config.bog` and a `--dest` inside the station (exit 3); `--dry-run` prints the copy and zip plan
and creates nothing. (issue #1183)

**Restore a station-pull archive:** the zip holds one top-level directory named after the station
(`NAME/config.bog`, `NAME/...`); the restore is an extract, not an installer run. Nothing here is scripted, so
each step that writes is yours to run; do not run a step you have not read. `[unverified: not yet run end to end
on the lab host, issue #1182 acceptance]`
1. *Pick the name and the host.* The directory name becomes the station name. To restore under another name,
   extract, then rename the directory (and nothing inside it). The target is the stations directory of the account
   that runs the station (`<user home>/Niagara4.x/<brand>/stations` for a daemon-managed station, the directory you
   pass to `lab-station.sh` for a lab one). Stop the original first if it runs on the same host: the copy keeps
   its ports.
2. *Never extract over an existing station.* Check first: `ls <stations>/<NAME>` must say `No such file or
   directory`. If it exists, move it aside (`mv <stations>/<NAME> <stations>/<NAME>.old-<date>`) and keep it until
   the restored station has booted. That `mv` is the only destructive step; make it a deliberate decision, never a
   `rm -rf` or an `unzip -o`.
3. *Look before extracting:* `unzip -l <archive>.zip | head` (the first entries start with `NAME/`), then
   `unzip <archive>.zip -d <stations>`. A plain `unzip` stops and asks before it overwrites anything; leave `-o`
   out. For a different name: `mkdir <tmp> && unzip <archive>.zip -d <tmp> && mv <tmp>/NAME <stations>/NEWNAME`.
4. *What the archive leaves out (the BackupService defaults):* `history` (histories are gone, the restored station
   starts empty ones), `alarm` and `*.hdb`/`*.adb` (alarm history), `webFileCache`, `dataRecovery`, `*.lock`,
   `console.*`, `config.bog.b*`/`config_backup*` and anything whose name contains `backup`. To bring histories or
   alarms back, copy them from the original's directory by hand before the first start (stopped station), or
   re-pull with `--exclude-files`/`--exclude-dirs` that omit those patterns (these flags replace the defaults,
   so list every pattern you still want excluded). The licence and the certificates are not under the station directory (`<sys home>`),
   so the archive does not carry them: the target host needs its own `[unverified: check on the lab host]`.
5. *Ports and drivers before the first start on another host.* The restored `config.bog` keeps the original's
   Fox/Web ports and every enabled driver network (serial ports, MS/TP, field buses). Two stations on one host
   cannot share the ports, and a serial or MS/TP network pointed at a COM port the target lacks fails, or worse,
   talks to the real field bus a second time. No kit tool edits `config.bog` offline: for a copy that must not touch
   the field, start it, then in the first minute set the drivers' `Enabled` to false (Workbench, or mcp-n4
   `n4_set_slot` when `config.bog` is yours to change) and `n4_save_station`; change the ports the same way.
   Prefer a target host whose ports and COM ports match the original, with the original stopped.
6. *Check that it booted:* `toolbelt/lab-station.sh start NAME` and wait for `*** Station Started` (it prints that
   line itself; it exits 1 on a timeout, the log is `<state>/NAME/out.log`). Stop it with
   `toolbelt/lab-station.sh stop NAME`. Then open the restored station once (Workbench or mcp-n4) and compare it with the
   original before you retire `NAME.old-<date>`.
   `lab-station.sh start --dry-run NAME` prints the plan without touching anything. (issue #1182)

**Read a backup `.dist` before a restore:** `toolbelt/dist-manifest-report.sh <file.dist> [--facts FILE]` prints
what its `META-INF/dist.xml` will make the installer check (dependencies, host id, directories it empties first)
without extracting anything; exit 1 names each dependency the target does not meet. Details and the names not yet
checked against a real backup file: `types/distribution.md` section 12. (issue #1305)

**Post-jar copy lock (exit 32):** the plugin's LAST step copies the new jar into `<niagara_home>/modules/`; a
Windows-side process (Workbench, a station) holding the old jar open on a `/mnt/c` mount makes that copy fail with
`FileAlreadyExistsException` — invisible to `preflight.sh`'s jar-lock scan, which SKIPs 9p/drvfs mounts by design.
`build.sh` recognizes the signature, exits 32 (not an opaque 30), and names each `build/libs/<jar>` rebuilt THIS run as
the artifact of record (a profile gradle never reached is flagged "not rebuilt"). The verify gate did NOT run: either
close the holder and re-run, or run `verify-module.sh` on the `build/libs` jar before any deploy.
`[ev: retro panccadia-restart-seq-comp-lockout-hours Δ3]` The classifier is route-independent: the Windows `gradlew.bat`
route's backslash paths and Kotlin message (`Tried to overwrite the destination, but failed to delete it`) also exit 32.
Always run QUALIFIED tasks (`:<MOD>-<part>:jar`) — a bare `gradlew jar` builds every subproject and fails on an
unrelated jar the station holds; on Windows identify the holder with `tasklist` (`station.exe`, `wb.exe`): leftover
`java.exe` processes are Gradle daemons (`gradlew --stop`). `[ev: retro n4-course-signed-jars-gate-fix Δ5]` The exit-32
message says what frees the lock: stop the station and close Workbench of THAT installation (on Windows the station is a
service or `station.exe`: stop the service or end the process), then re-run; `ng-deploy.sh` says the same after a copy
or move that a held jar refused (exit 40, or exit 10 for a jar of `<NIAGARA_HOME>/modules`).
`[ev: retro deploy-target-version Δ3]`

**Slot-o-Matic skip (exit 34):** gradle ended BUILD SUCCESSFUL but Slot-o-Matic logged `Could not process <file>.java`
for a generated region whose stamp count is not exactly one, so the jar carries stale generated code. `build.sh` prints
one `FAIL slotomatic-skip <path> (<reason>)` row per file (`go/internal/slotomaticskip`), restores the pre-build
`modules/` jar and skips the gate. Fix: delete that file's generated region and re-run (METHODOLOGY K15).
`[ev: retro r10-slotomatic-skip-fail-open Δ1]`

### 4.b Test layer — BTestNg station-lifecycle tests `[ev: corpus B815]`

A `moduleTest` / `BTestNg` station-lifecycle test exercises the compiled rt code inside a real Niagara container. This
is the DOCUMENTATION layer — it proves that the compiled classes load and behave correctly in a station context, but it
does NOT run from WSL (see `build-verify.md §Unit tests in WSL`).

**When to write one:** any rt component whose correctness depends on the Niagara lifecycle
(started/stopped/atSteadyState, Clock.Ticket arming, slot-change propagation) and whose pure-JUnit test cannot reach
those hooks.

**Recipe (grounded in `BEvaporatorUnit` / ModuleA c66e412):**
1. Create `src<Test>/com/<vendor>/<Module>/BMyComponentTest.java` extending `BTestNg`.
2. Open a station: `try (BTestStation station = createTestStation()) { ... }` (try-with-resources — the station tears
   down automatically).
3. Add the component under test to the station tree and call `start()` or wait for `atSteadyState()`.
4. Drive slots via `component.set(slotName, value)` and read results via `component.get(slotName)`.
5. To assert a `Clock.Ticket` was armed: read the field via reflection
   (`Field f = ... f.setAccessible(true); Clock.Ticket t = (Clock.Ticket)f.get(component)`) — NEVER wait on wall-clock
   timers (a `Thread.sleep` is a flaky gate).
6. Assert the invariants the pure test cannot reach (e.g. defrost PRESERVES the powerOnTicket; `stopped()` cancels all
   tickets AND clears companion flags).

**Build gate:** in WSL, add a `moduleTestJar` compile-gate step (`build.sh` variant or
`./gradlew :MOD-rt:moduleTestJar`). This compiles the test classes inside the Niagara container's compile classpath — a
compile failure surfaces annotation bugs early. `niagaraTest` runs native/JACE only.

**Scaffold gradle:** the `-rt` profile gradle must declare `moduleTestImplementation("Tridium:test-wb")`
so `BTestNg` resolves.  The correct dep key is `moduleTestImplementation` (NOT `testImplementation`) —
using the plain `testImplementation` key makes the dep visible to the standard JUnit runner, not to
`niagaraTest`, so the Niagara framework cannot resolve `BTestNg` at test-container startup.  Lint L11
(`lint-structure.sh`) flags a module that mixes pure-JUnit + Baja test deps without both declarations.

**`moduleTest-include.xml` — separate descriptor for test types:**  test classes annotated with
`@NiagaraType` must be registered in a `<part>/moduleTest-include.xml`, NOT in the production
`module-include.xml`.  The plugin builds a separate `moduleTestJar` from this file; production types and
test types never mix.  A WSL gate step to compile the test jar: `./gradlew :<MOD>-rt:moduleTestJar`
(fails on annotation bugs without needing a running station).  See `types/moduleTest.md` for the full
file schema and gradle dep block. `[ev: corpus B958 §958.3–958.4]`

**From WSL:** a WSL-side Gradle `niagaraTest` (plugin 7.6.17) discovers 0 tests; run `gradlew.bat … :<part>:clean
:<part>:niagaraTest` through `cmd.exe` instead: in place when the gradle root is under `/mnt/<drive>/`, on a Windows
copy only when it lives on ext4 (`build-verify.md` § Raw gradle, `types/moduleTest.md` § Running from WSL), and
count the tests: `BUILD SUCCESSFUL` with 0 tests run is a failure. Workbench Tools → Run Tests is the fallback.
Do not count the compile-only `moduleTestJar` pass as test execution.  `[ev: corpus B961 §961.3]`
`[ev: retro testing-parity-btestng Δ1]`
`[ev: retro n4-course-handson-workflow Δ3]`

### 4.c Version-bump checklist (before any shipped-bytes commit)
- `vendorVersion` (in `module.xml` / `gradle.properties`) MUST be bumped on EVERY change to shipped bytes — a schema
  change (slot add, remove, retype, rename) OR a behavior-only change with no slot touched (Java logic, `rc/` assets,
  resources). Software Manager compares versions, not bytes: a same-version rebuild reports "Up to Date" and is silently
  skipped even when the fix is real. On reload the station re-decodes `config.bog` against the new module's type/slot
  registry; a retype or remove is a schema-risk OUTAGE. `[ev: corpus B807]` `[ev: corpus B795]`
  `[ev: retro panccadia-defrost-sequencing-hmi-reload-deltas Δ2]`
- `bajaVersion` is the Niagara platform API target set in `gradle.properties` / `settings.gradle.kts`; do NOT bump it
  between normal builds — it follows the `niagara_home` chosen at build time and is managed by the plugin.
  `[ev: corpus B807]`
- Restart mandatory for any `-rt` or `-wb` jar change (Java classes loaded at boot); a `-ux`-only change needs no
  restart — browser hard-reload only (§6). `[ev: corpus B807]`
- **`toolbelt/build.sh` carries an automatic deployed-baseline drift gate — you do not have to remember this checklist
  by hand.** Before a rebuild's `:jar` task overwrites `<niagara_home>/modules/<jar>`, `build.sh` snapshots the
  currently-installed jar's shipped-bytes content hash + `vendorVersion`; after the build, if the new jar's content
  differs from that snapshot but `vendorVersion` did not change, the build FAILs (exit 51) with the version-bump
  reminder instead of silently producing a jar Software Manager will call "Up to Date". The content hash covers every
  jar entry outside `META-INF/` in name order: each entry's name, its size and its bytes, so a renamed entry or bytes
  moved between entries count as a change (`META-INF/*` is left out because it changes on every rebuild). The hash is
  taken and compared within one run and is never stored: there is no baseline file to migrate or delete
  `[ev: retro go-build-module-port Δ5]`. A jar the gate cannot read (not a zip, no entry, two entries under one name, an
  entry that fails its CRC) on either side, or a changed jar whose own `vendorVersion` cannot be read, FAILs closed
  (exit 52, `drift gate cannot verify <MOD>-<profile>: <cause>`), never a silent pass.
  `[ev: code go/internal/buildmodule/baseline.go]` A module root that does not exist or cannot be entered exits 10 with
  the path as typed (`build.sh: module root not found: <path>`, `build.sh: cannot enter module root: <path>`).
  The mirror holds builds, not releases: a passing mirror build records `<jar file name> <sha256 of the jar bytes>`
  per installed jar in `<module-root>/.build/mirror-built` (in the checkout, never in `modules/`, which Niagara
  reads; gitignore `.build/`), and a rebuild of the same version whose previous mirror jar has the recorded digest
  is this checkout's own build: one INFO line, drift check skipped, no exit 51. No record or another digest keeps
  exit 51. With `--target <name>` a recorded deploy replaces that record: changed bytes at the version
  `.deploy-targets` records for the module are exit 51 (the station runs it, even when the mirror's jar is your own
  build), and at another version one INFO line skips the check, as no station runs that version. The record holds a
  version and a commit, not bytes, so the bytes compared stay the mirror's jar. `scripts/ng-deploy.sh` with
  `--target <name>` writes that line, `<target> <MOD>@<vendorVersion>=<commit>` (the -rt jar's version, the commit of
  `.last-deploy-sha`), in `<module-root>/.deploy-targets` after a deploy that went through: it replaces the line of
  the same target and module, keeps comments and other lines, and without `--target` writes nothing and says how.
  Mode B leaves it as it is (no -rt jar); the name is yours, one per station, and ng-deploy never picks one.
  `[ev: issue 1139]`
  `[ev: code go/internal/buildmodule/messages.go]` `[ev: retro go-build-module-port Δ2]` `--no-drift-check` opts out for
  a niagara_home that is not the real deploy target. `[ev: retro panccadia-defrost-sequencing-hmi-reload-deltas Δ2]` The
  gate reads an X.Y or X.Y.Z module vendorVersion and compares the two versions numerically per part, a missing part = 0
  (`1.3` == `1.3.0`, `1.03` == `1.3`), so a two-part version such as my-module-rt `1.3` is read, not refused with
  exit 52. `[ev: code go/internal/vendorversion/module.go]` `[ev: code go/internal/vendorversion/version.go]`
- **`toolbelt/build.sh` also WARNs (non-fatal) when the gradle root or `niagara_home` sits on a WSL 9p/drvfs mount
  (`/mnt/<drive>`)** — Gradle's per-file work is far slower there than on ext4 (a measured file walk was 10x slower on
  9p). See `build-verify.md` "Build location — ext4 vs 9p/drvfs".
  `[ev: retro panccadia-defrost-sequencing-hmi-reload-deltas Δ7]`
- Run `toolbelt/schema-risk.sh` before any bump that touches slots; see §6 for the MANDATORY deploy gate.
  `[ev: corpus B795]`
- **Before a production deploy of version N, pre-build a REVERT BUILD:** build and sign the last-known-good source under
  a version ABOVE N (e.g. before loading `x.6.0`, build the `x.5.0` source as `x.6.1`), keep it next to the N package,
  and record its jar sha256 in the feature doc. If N crashes or degrades the station, the operator loads the revert
  build at once (§6 roll-forward) instead of starting a fix-and-build cycle while the plant is down; the real fix then
  ships as the next version up. A revert is new bytes with a new number, never the old bytes.
  `[ev: retro roll-forward-recovery Δ2]`

## 5. Verify gate (before "done")
- Run `METHODOLOGY.md` (common) + the `types/<type>.md` checklist against the built module. Every item pass, or fix it.
- For kit templates, fixtures and Java guide snippets, check the local `stub-compile` verdict. `NOT AVAILABLE` means
  nothing compiled. See `build-verify.md` § Compile against stubs for `stub-gen` setup and how to rerun the gate.
- **Non-skippable floor — survives an explicit request for maximum speed:** the build (`toolbelt/build.sh`),
  `toolbelt/verify-module.sh`, `toolbelt/schema-risk.sh`, one focused RED/GREEN on the changed behavior (a P0 change
  with no behavior — copy, CSS, a comment — records `RED/GREEN: n/a (no behavior change)` instead), and — before
  a production deploy — the cold-boot smoke on a station of the target distribution and version. Every tier runs it
  (§0.c). Run it ONCE at task close, not per edit: speed comes from not re-running unaffected suites mid-loop, never
  from skipping the floor. A session under speed pressure records in the feature doc, under `## Checks skipped`,
  exactly which OTHER checks it skipped and why — never left implicit in the commit history.
  `[ev: retro change-tier-time-budgets Δ3]` `[ev: retro panccadia-commissioning-lessons Δ12]`
  The floor is enforced, not only stated: `report-module.sh` reads a SKIPped floor check (verify-module with no built
  jar, schema-risk with no `<artifact>/.deploy-baseline`) as verdict `INCOMPLETE (module)`, exit 4, never CLEAN, and
  a run that also has a FAIL reads `ISSUES (+INCOMPLETE (module))` (exit 1), so clearing the FAILs never reveals the
  skipped floor late. A member that could not run (an ERROR row: a missing tool) reads `INCOMPLETE (environment)`,
  both causes are listed together when both hold, and the exit codes do not change; its punch-list row names the
  member's first output line as the reason (the missing tool) `[ev: issue 1116]`
  `[ev: retro client-e-dashboard-live-check Δ31]`
  `[ev: retro r10-client-gate-retro Δ4]` — `build.sh` maps it to exit 53
  (`build.sh --schema-baseline-ref <deployed-ref>` extracts the baseline for the run, build-verify.md § Schema-risk
  deploy workflow; `build.sh --target <name>` reads the ref from the `<target> <MOD>@<vendorVersion>=<commit>` line of
  `<module-root>/.deploy-targets` instead, because the mirror holds the last build, not what a station runs, and the
  version WARN of `--schema-baseline-ref` says "the mirror holds", never "deployed");
  `--first-deploy` declares a never-deployed module (schema-risk N/A), `--lint-only` a punch-list run
  that is not the floor. `scripts/ng-deploy.sh` (which calls gradlew directly) blocks a deploy with no verify-module
  gate (exit 50), runs the schema-risk SAFE precheck on `SCHEMA_BASELINE_DIR` (exit 12 without it unless
  `--first-deploy`; OUTAGE/LOSSY exit 53, `--accept-lossy` for LOSSY) and the version-bump precheck against the deployed
  jar (exit 51 same version, 52 unverifiable, 54 downgrade), mirroring the build.sh drift gate, then the target-version
  precheck (exit 55: the Niagara version of the target installation is not the one the jars were compiled against, § 6)
  `[ev: retro deploy-target-version Δ1]`; the type-count verify and the gate itself run on `build/libs` before the copy
  (gate in modes A/C only), so any of these exits copies nothing. Only the bytes the build left are installed: a
  jar of `build/libs` that changed afterwards is exit 40 naming it, and a `GRADLEW_PATH` of another module root than
  the one the run is started in is exit 10. After a killed run, the refusal names the leftover of
  `<NIAGARA_HOME>/modules` and of the station, and every mode puts a probe-renamed jar (`<jar>.ng-probe`) back or
  refuses it. The copy itself is all-or-nothing (exit 40): the jars
  are staged beside their targets (`<jar>.ng-deploy-new`), the station's jars are moved aside (`<jar>.ng-deploy-old`)
  and the staged ones renamed in; a failure is undone from the jars aside, with or without `--no-backup`, and the ERROR
  line says the station holds the jars it held before. Only when a jar aside cannot be moved back does the line name the
  jar that is NEW or MISSING and the `.ng-deploy-old` file holding its previous bytes, to rename back before the station
  restarts. ng-deploy never deletes a `.ng-deploy-old` file it did not create: one left by a deploy that did not finish
  (for the -rt or -ux jar, whatever the mode, beside its jar or not) may be the only copy of the previous module, so the
  next deploy changes nothing and is exit 40 with what the station holds per jar and the two ways out (rename each
  `.ng-deploy-old` over its jar to go back, or delete them to keep what is there). A directory or a dangling link under
  the name of a jar is exit 40 too, before anything is staged, and a SIGINT, SIGTERM or SIGHUP in the copy undoes it
  the same way and exits 130, 143 or 129 `[ev: retro go-ng-deploy-port Δ2]` `[ev: retro go-ng-deploy-port Δ9]`. Two
  exit is not of that kind: 41
  means the jars WERE copied but the deployed commit could not be read or written to `.last-deploy-sha` (or, with
  `--target`, its line to `.deploy-targets`): restart the station as the last line says, then fix the
  record. A `.last-deploy-sha` that is a directory or cannot be written is found before the copy instead (exit 10,
  nothing copied), so 41 is left for a commit git cannot name and a record that
  stopped being writable during the copy `[ev: retro go-ng-deploy-port Δ10]`. A `.last-deploy-sha` holding a full commit
  id that git does not know (another clone, a rewritten history) is a NOTICE and a diff from `HEAD~1`, and exit 15 under
  `--strict-slotomatic`, like a malformed one `[ev: retro go-ng-deploy-port Δ11]`. The command line wins over the env
  file: a flag is not replaced by the option variable of the same name in the file (`--mode C` with `MODE=B` deploys
  mode C), and `NO_GATE=1` or `NO_BACKUP=1` in the file is exit 10 with file and line unless `--no-gate` or
  `--no-backup` is given. The other two ways a file could skip the gate are refused the same way: `MODE=B` (a mode
  without the gate) unless `--mode` is given, and `VERIFY_MODULE_BIN` (any executable in the place of the gate) unless
  `--no-gate` is given; a substitute gate is set in the environment of the command instead
  `[ev: retro go-ng-deploy-port Δ1]` `[ev: retro go-ng-deploy-port Δ12]`. `[ev: retro change-tier-time-budgets Δ3]`
  `[ev: retro go-ng-deploy-port Δ3]` `[ev: retro go-ng-deploy-port Δ4]`
- **A refactor keeps observable output, and a new shared helper is tested first:** before callers move to a shared
  helper, its unit test is written and seen RED, then GREEN; the refactor is proven by an unchanged golden or
  structural test of the callers' output (servlet JSON, rendered HTML, slot values, lint rows). The PR shows both the
  helper's RED→GREEN and an output check that did not change; a dedupe that changes behavior is a regression, not a
  cleanup. Test placement: `types/moduleTest.md` § What to test. `[ev: retro modular-line-efficient-quality Δ4]`
  A PR or retro that claims fewer lines measures them on named commits: `wc -l` of each touched file at the base
  SHA and at the tip it merges from (`git show <sha>:<path> | wc -l`), both SHAs stated, next to that output proof.
  An estimate is not a measurement: one `report-module.sh` refactor was reported as "~900", 882 and 885 lines
  (1610 → 885 at merge 9213b39). Review check: the counts reproduce from the stated SHAs.
  `[ev: retro r10-dedupe-pins-measured-cuts Δ3]` A port's test code is budgeted the same way, against the code it
  replaces, reusing `golden.Runner` before any test-only package (the rule: `go/README.md` § Adding a lint rule,
  step 3). `[ev: retro r10-stored-repack-go Δ3]`
- **Pre-gate (run before `verify-module.sh`) — the lint list is GENERATED, not enumerated here:**
  `toolbelt/kit-state.sh lint-index` prints the generated lint index, which lists every `toolbelt/lint-*.sh` with what
  it checks, its usage, its exit contract, its evidence and whether `report-module.sh` already runs it (**Auto**
  column). `toolbelt/build.sh` → `report-module.sh` runs the Auto=`yes` lints per profile; run each Auto=`no` lint by
  hand on every profile its usage names (e.g. a `<wb-src-root>` lint on each -wb profile with Java sources, an
  `<ux-src-root>` lint on each -ux profile with an rc/ SPA). A new or changed lint updates its own header (line 2
  `# <name> — <what it checks>`, a `# Usage:` line, an `# Exit:`/`# Exits:` line, its evidence tags), and commit the
  lint alone: the index is generated and not committed (`toolbelt/kit-state.sh --write` materializes it), so two PRs
  that each add a lint never conflict on it, and a new `report-module.sh` member (it flips the lint's Auto cell) needs
  no index commit either `[ev: retro issue-459-truth Δ2]`; `toolbelt/gen-lint-index.sh --check` (CI, pre-push) exits 1
  on a broken header. `[ev: retro ledger-generated-not-committed]` The index's **Guide** column lists the
  `types/*.md:<line>` that names the lint and **Doc** the official-help citation within 6 lines of it;
  `toolbelt/gen-lint-index.sh --check-guides` (CI) exits 1 on a lint no guide names, so a new module lint is named
  in the guide section of its rule, and a lint that checks the kit itself declares `# Scope: kit` in its header.
  Never enumerate or count lints in this file — that
  inline list was a merge-conflict hotspot that drifted. `[ev: retro kit-meta-hygiene-2026-10-01 Δ3]`
- **Non-lint pre-gate tools (not in the lint index):** `toolbelt/split-package-check.sh [--strict] <project-root>`
  (PROJECT-level, run on ONE project checkout before a release, never on a folder of several checkouts, which reports
  every package as split (stated in the header of `split-package-check.sh`) `[ev: retro go-split-package-check Δ2]`,
  not per module: a Java package declared under the `src/` of two or more modules is a WARN row — N4 class loading
  is first-dependency-wins, so one copy is silently shadowed; `--strict` exit 1 is the client-repository gate, issue #142:
  install it per client
  clone with `scripts/install-client-hooks.sh [--force] <client-repo>` — copies `templates/client-pre-push` to
  `<client-repo>/.githooks/pre-push` (commit it), sets that clone's `core.hooksPath` and its local `n4kit.toolbelt`, and
  refuses (exit 3, nothing changed) when that would silently stop other hooks — an active hook in `.git/hooks`, or a
  global/system hooksPath — until they are moved into `.githooks/` and it is re-run with `--force`; the hook checks
  every pushed COMMIT and blocks on a split package (exit 1) and on any check it cannot run (exit 3, no toolbelt) —
  never a silent pass; a client repo with GitHub CI copies `templates/split-package-check.yml` instead, which pins the
  kit to a release tag) [ev: retro module-hardening-failure-modes-deltas Δ12];
  `toolbelt/slot-coverage.sh [--strict] [--facade] <module-include.xml> <module.lexicon>` (type-set lexicon coverage;
  empty or missing lexicon with declared types exits 1; a missing `*Panel`/`*Facade` type — every missing type under
  `--facade` — FAILs by default) [ev: retro panccadia-commissioning-lessons Δ9];
  `toolbelt/schema-risk.sh <before-dir> <after-dir>` (two-snapshot slot diff before deploy; verdict SAFE/LOSSY/OUTAGE,
  exits 0/1/2/3/4 — exit 2 means the slot change would break saved data) [ev: retro campaign7-tool-integration]
  [ev: retro campaign7-plano]; `toolbelt/verify-module.sh --plano <ux-profile>/src/rc/index.html` (when a -ux profile is
  present); `toolbelt/rc-scan.sh <ux-artifact-dir> [--strict] [--profile <ui_profile>] [--legacy]` (browser-resource
  lint over rc/ assets: hardcoded ORD/host literals, bare .catch(()=>{}), null display branches, plus the
  frontend-standard checks browser-floor (FAIL under --profile hmi|both), disabled-gate, fetch-no-signal,
  setinterval-async, innerhtml-server, datauri-budget, orphan-page, inline-block-size — check ids and severities in its
  header; exit 1 = FAIL) [ev: retro campaign8-rc-scan] [ev: retro dashboard-frontend-reliability-rules Δ5];
  `toolbelt/generate-wiring-map.sh <facade-src-dir> [--lexicon <module.lexicon>]` (scaffolds `docs/wiring-map.md` from
  the facade @NiagaraProperty OPERATOR-config + SUMMARY-display slots, each row with the Workbench display name from the
  lexicon and a full-ord column, for §6.b commissioning verification) [ev: retro live-commissioning-verification-gaps];
  `go/internal/javasrc` (the shared method-boundary scanner of the Go lints, `Strip` and `Methods`; it replaced the awk
  library toolbelt/lib/method-boundary.sh; fragment rule: edit the shared scanner, never give a lint a parser of its
  own) [ev: retro campaign11-shared-method-boundary]; `toolbelt/eslint.config.mjs` (the kit ESLint flat config for `-ux`
  rc js — ecmaVersion 2020 = the panel floor, `max-lines-per-function` 60, `no-unused-vars`, `eqeqeq`, `no-console`
  except error; run by report-module.sh; pinned install `npm install --prefix toolbelt/eslint`, which also provides
  acorn for `lint-vendor-floor.sh`) [ev: retro dashboard-frontend-standard Δ10];
  `node toolbelt/hmi-sweep.js --url <preview-url> [--scenario name=query] [--subtab <sel>] [--target <sel>]` (HMI
  no-scroll + target-visibility sweep over every nav view at 1280×800; puppeteer-core + Chrome, exit 4 when unavailable)
  [ev: retro comppan-fase2-amps-alarms Δ3];
  `toolbelt/frontend-budget.sh <ux-rc-dir> [--budget <file>]` (loads the page in a fake browser and measures requests a
  minute visible and hidden, overlapping reads, `setInterval` polls, leaked subscriptions, script bytes and time to first
  data against `frontend-budget.defaults.json` or the module's `frontend-budget.json`; node only, no browser; exit 1 over
  budget; `toolbelt/frontend-budget/README.md`) [ev: issue #1578].
- **Lint doctrine the index rows do not carry (rules, not an index — do not append new lints here):** run
  `toolbelt/lint-guard-pins.sh --strict` as the LAST pre-gate step; every lint declares a
  `# Mutation: <fixture-id> -- <what it flips>` guard-pin resolved against a bats `@test`
  [ev: retro campaign11-lint-guard-pins]. `lint-timers.sh` splits usage (exit 2) from env (exit 3) — the K20 per-lint
  contract, stated in the header of `lint-timers.sh` [ev: retro campaign10-lint-timers-scope]. `lint-timers.sh`,
  `lint-silent-protection.sh` and `lint-ext-writable-shape.sh` share the PEAK-depth parser of `go/internal/javasrc`
  [ev: retro campaign11-shared-method-boundary]. `lint-ext-writable-shape.sh` exempts PER SLOT: a `do<Action>()` body
  must write THAT slot (S22 contract change; a newly reported slot is a fixed false negative, not a regression)
  [ev: retro campaign10-ext-writable-per-slot]. `lint-write-path.sh` semantics: uncovered OPERATOR slot FAIL always
  exits 1; STALE (matrix row naming a slot absent from all source names, per-row, `[concept]` exempts only the marked
  row) and DRIFT (a `[concept]` row whose slot IS in the covered set) are advisory, promoted to exit 1 by `--strict`;
  `--bog` adds link-traced dashboard slots [ev: retro campaign8-write-path] [ev: retro campaign10-write-path-stale]
  [ev: retro campaign11-concept-row-drift].
- **Kit tooling doctrine (rules for whoever writes or changes a kit check):**
  - **Go first.** A new tool or check is written in Go in the niagara-tools `go/` module
    (`github.com/angeles725/niagara-tools/go`): `go/cmd/<tool>/` over `go/internal/<pkg>/`, with the `.sh` name kept
    as a thin wrapper that gets its binary from `go/go-tool.sh` (layout and check commands: `CONTRIBUTING.md`
    § 2.2). A bash script gets small fixes only. A check that is not ported yet is written down as an owed
    `Go lint` item in a `ledger.d/` fragment `open_issue:` line — id, scanned files, rule, row format, exit
    contract and the cases that must WARN and stay clean (G1-G7 are the model). `[ev: retro r8-t22-retro-deltas Δ1]`
    `go_tool_bin`'s staleness walk watches what `go build` reads: every file under `go/` except `bin/`, `testdata/`
    and `*_test.go`, `//go:embed` assets included; a `*.go`/`go.mod` filter served a stale embedded asset
    (`tests/go-tool.bats` GT10-GT14). `[ev: retro r10-go-tool-walk-scope Δ1]` Before a cache or stamp replaces such a
    walk, count its stat calls: a check that is fail-safe against later edits stats the same files (a prebuilt stamp
    measured 12.5-16 ms against a 16-25 ms walk), so narrow the walked set instead.
    `[ev: retro r10-go-tool-walk-scope Δ2]` The walk stays the cheap check, but it asks "is a source newer than the
    stamp `bin/.<tool>.srchash`", not "than the binary": when one is, the sha256 of the same files decides, so a
    rebase or checkout that rewrites files with the same content is not a rebuild (GT15-GT18; 5 rebuilds before and 0
    after on a 5-commit rebase, `tests/kit-hooks-rebase.bats`). `[ev: issue #1541]`
  - **A live probe is a Go tool, never scratch Python.** Timing a pulse, probing an API stall or driving the MCP
    server against a live station uses `go/bin/n4-probe` (`stall`: latency histogram; `pulse`: press, then time each
    read-back of the watched fields; one observer, 4 Hz cap, fixed run length of at most 10 min, credentials only
    from the operator env file; `--expect-release D` compares the measured release with D and refuses D under 3 s,
    because Clock tickets can be ~3 s late, so never rely on sub-3 s accuracy) and `go/bin/n4call` for the MCP
    server (`go/cmd/n4call`). Throwaway Python written for a live check counts as a kit gap: write the Go
    tool or file a ticket. `[ev: issue #986]` `[ev: retro client-e-dashboard-live-check Δ27]` `[ev: retro client-e-dashboard-live-check Δ34]`
  - **A BQL predicate a tool ships carries its live-check note.** A BQL where-clause naming a field the station does not
    resolve is an empty answer, never an error, and a fake station accepts any string, so no offline test can tell a
    predicate the station understands from one it silently drops (`status.ok = false` matched nothing on a live 4.14
    while every mcp-n4 test was green; `status.isOk` is the form that selects). A source file that ships a BQL predicate
    says in a comment the station version it was live-checked on (`Live-checked on 4.14.0.162 (<date>)`):
    `go/internal/mcpn4/bql` `TestEveryBqlPredicateInThePackageCarriesALiveCheckNote` fails a predicate literal in a
    file without that note, and a feature whose predicate is not live-checked yet lists it as an open delta in its
    retro.
    `[ev: retro mcpn4-status-isok Δ2]` `[ev: code go/internal/mcpn4/bql/live_check_test.go]`
  - **Signing material is checked before the build, not found by a failed signing round:** `toolbelt/signing-doctor.sh
    --cert <certificate> [--key <private key
    export>]` FAILs a CA certificate, a certificate with no code-signing usage, an
    expired one and an AES-GCM key export (`build-verify.md` § Signing per deploy target).
    `[ev: retro mcpn4-history-batch-tools Δ5]`
  - **Rolling out a new FAIL lint:** it ships with a sweep over the client modules under `<client-path>/` that lists
    the modules it will fail on their next build, and one ticket per module. The public repository records only the
    counts, never a module name. A FAIL lint that lands without the sweep breaks client builds that nobody was
    told about (two modules failed on their next build). `[ev: issue #914]` (retro R9 ΔB6)
  - **Registering a new Niagara version:** `lint-deprecated-api` reads one list per version,
    `data/deprecated-api/<version>.tsv`; `toolbelt/gen-deprecated-api.sh --all <niagara-help-dir>` rebuilds them from
    the `bajadoc/deprecated-list.html` copies (or `gen-deprecated-api.sh <version> <page>` for one), and
    `tests/gen-deprecated-api.bats` GDA4 pins the counts of the committed lists. `[ev: issue #1255]`
  - **What to port.** Port every tool to Go, first the ones that PARSE structured input (Java, XML, jars, ledgers)
    or have had a parsing bug; orchestration glue is ported too (`toolbelt/build.sh` is a launcher over
    `go/cmd/build-module`), and a bash script stays only as a launcher that builds and execs its Go binary.
    Every port proves stdout, stderr and exit code byte-identical to the
    bash version on the real `<client-path>/` trees, records before/after timing, and keeps the existing bats suite as
    its black-box test. `[ev: retro r8-t22-retro-deltas Δ8]` `toolbelt/preflight.sh` was counted as glue until its
    checks proved to parse (settings scripts, the signing block, an `lsof` listing) and two truth bugs surfaced; it
    is `go/cmd/preflight` now. `[ev: retro r10-preflight-go Δ1]` A bats test that runs a Go-wrapped script under a
    restricted PATH builds the binary in `setup_file` with the full PATH and links `find` and `readlink` into the
    restricted one: the wrapper's staleness check is fail-closed and stays so (`tests/retro-loop.bats` RL4).
    `[ev: retro go-kit-ticket Δ1]` Retiring a recorder or a private loop greps every header that names it
    (`toolbelt/new-retro.sh` still named the deleted newretro recorder). `[ev: retro r10-wiringmap-runner Δ2]`
  - **Port byte-identical first, then fix** (steps: `go/README.md` § Adding a lint rule). Record the goldens from
    the bash lint on the current origin/main and re-record at the merge (main moved lint-servlet's walk under its
    port). Keep the bash quirks until old and new agree byte for byte on fixtures and real trees; a difference the
    shared code forces is declared in the port commit and pinned by its own case, never emulated: a raw-text
    emulation of what `xmlsrc` reads is the second tokenizer R8-D12 forbids (bog-audit's malformed bog,
    obix-link-audit's entity-spelled links). `[ev: retro go-bog-audit Δ8]` `[ev: retro go-obix-link-audit Δ1]`
    A bash defect the port cannot reproduce (station-snapshot lost every manifest entry on an unwritable TMPDIR and
    still exited 0; the port keeps no temp files) is a `truth-*` case whose `@kind` states the bash behaviour, so
    the fix is visible, not just the new output. `[ev: retro go-station-snapshot Δ3]`
    Byte identity proves the port faithful, not right: where a sibling parser reads the same input, diff the
    port's parsed graph against it once (bog-audit's env-gated dump against niagara-go `bog-nav` found three
    blind spots the python shared). `[ev: retro go-bog-audit Δ9]` Then fix each truth bug in its own RED-first commit, a
    known
    false negative included (never kept as a "limitation"); a changed golden puts `declared difference: <why>`
    above `-- args --`. Only a cosmetic quirk no real tree hits may stay (split-package-check prints a root
    module's full path). Use the engine, never a private copy: gawk `for (k in a)` order from `rules/awkorder`, a
    layout lint as a `lint.RootRule`, awk_lint_each's unreadable-file text via `Spec.ShortScanError`. An awk `\b`
    stays the backspace byte in the identity port, then is decided per check with real-tree row counts.
    `[ev: retro go-lint-silent-protection Δ1]` `[ev: retro go-lint-servlet Δ1]` `[ev: retro go-lint-config-sanity Δ3]`
    `[ev: retro go-lint-session-store Δ1]` `[ev: retro go-split-package-check Δ3]`
    `[ev: retro go-lint-config-sanity Δ1]`
    `[ev: retro go-lint-structure Δ1]` `[ev: retro go-e2-tiny-lints Δ1]` `[ev: retro go-lint-demand-scope Δ1]`
    A truth fix that tightens an operand checks the format's own grammar first: verify-module's first cut made a
    decimal SVG viewBox (`1920.5`, legal SVG) a usage error, which would have left real dashboards uncheckable
    `[ev: retro r10-verify-module-truth Δ1]`. A bash comparison that carried no tolerance (exact integer
    cross-products) gets a tolerance chosen and named when it moves to floats (`verifymodule` `ratioTolerance`,
    float rounding only) and pinned by a golden, never inherited `[ev: retro r10-verify-module-truth Δ2]`.
  - **An orchestrator port keeps its tests' stubs and its structural pins.** A Go port of a script that calls toolbelt
    members receives the invoked (unresolved) toolbelt directory from its wrapper (`COMMISSIONING_VERIFY_TOOLBELT`),
    because resolving it like `here=` silently runs the real lints instead of a test's stubbed toolbelt copy. At the
    switch, re-point every structural pin that greps the ported script: a bash-idiom grep over a file that is now a
    wrapper passes vacuously (RM45 now covers `report-module.sh` only, mutation RM-setu observed).
    `[ev: retro go-commissioning-verify]`
  - **A test that needs files outside the repository never runs in CI** (`XMLSRC_EXPAT_SUITE`, `XMLSRC_SWEEP_ROOTS`,
    `JAVASRC_DIFF_ROOTS`): the landing PR states that it ran them, with the counts. `[ev: retro go-xmlsrc Δ3]`
    Byte parity on client trees is such a test: the repository is public, so goldens, fixtures and test data come
    from kit fixtures and hand-built edge trees only, and the PR reports the parity as run counts that name no
    client. `[ev: retro go-slot-coverage Δ2]` A port of a tool whose defaults name clients keeps those default
    lines unchanged in its wrapper and passes them in the environment (`TRIAGE_CONSOLE_DEFAULT_*`); the Go test
    reads them from the wrapper, so a drift fails and the Go code gets no client string.
    `[ev: retro go-triage-console Δ4]` A kit default that names a place on disk is derived from `$HOME` (or an env
    override), never spelled with one user's home directory, and an empty `HOME` fails closed (exit 3) instead of
    collapsing the path to `/` (`toolbelt/orient-guard.sh`, `tests/orient-guard.bats` OG10).
    `[ev: retro r10-home-paths Δ1]`
  - **Record the shell's silent input drops as edge goldens before porting** (each is a fail-open the identity
    port keeps and a truth fix removes): `xargs` splits a path on a blank; one unreadable file makes gawk's fatal
    open skip every later file (clean under `2>/dev/null`); an open construct at a file end carries into the next
    file `[ev: retro go-slot-coverage Δ3]`; awk `NR == FNR` is true for the second file when the first is empty, so
    an empty "before" snapshot read every "after" slot as removed `[ev: retro go-schema-risk Δ1]`; grep under
    C.UTF-8 counts a line with an encoding error (Latin-1) but never prints it, a file with a NUL byte prints
    nothing and `$(...)` drops NUL bytes `[ev: retro go-verify-module Δ2]`; a `$(( ))` operand bash cannot evaluate
    (`08`, `2.5`, a bare name) drops the whole top-level command and the script goes on
    `[ev: retro go-verify-module Δ3]`; a `"<dir>"/*/` glob sorts with the trailing slash (`x-worktrees/` before
    `x/`) `[ev: retro r10-preflight-go Δ2]`; `find -path "*V*"` matches V anywhere in the path, the start point
    included, so a version is matched as an exact directory name `[ev: retro r10-preflight-go Δ3]`; the first hit
    of a `find` is readdir order (host-dependent on ext4), so a Go walk reads in bytewise order
    `[ev: retro r10-preflight-go Δ4]`; a `grep` stage outside the awk's `LC_ALL=C` runs in the caller's locale, so
    under UTF-8 a row holding a Latin-1 byte prints `binary file matches` instead of the row, exit 0
    `[ev: retro go-triage-console Δ2]`.
  - **What the all-Go port pass settled** (each rule is a landed delta of a `go-*` port retro; the code and test it
    names are the evidence). *Git and files.* One git runner: `go/internal/gitcmd` returns the exit status and takes an
    environment, and `installtools`, `kitresolve` and `prepush` run git through it, so "what if git fails" has one
    answer `[ev: retro go-install-tools-port Δ2]`. The build chain does its file work itself, not through `cp`, `mkdir`,
    `mktemp`, `unzip` or `df` (copy with mode and times, directories, temporary paths under `$TMPDIR`, the jar's module
    version and content hash through `archive/zip`, the filesystem type from the mount table: `go/internal/buildmodule`
    `hostfiles.go`, `fstype.OfPath`); a test injects a fault with the file system, never with a stub of one of those
    commands on `PATH` (`TestTheChainDoesItsFileWorkItself`, `TestAJarTheGateCannotReadIsNeverEqualToItself`). Left on
    external commands: `git` and `tar` for `--schema-baseline-ref`, and the deploy's `unzip` and preflight's `df`, which
    belong to their own ports `[ev: retro go-build-module-port Δ3]`. *Doctrine cites.* Live doctrine cites a Go symbol
    or a test name, never a line number of a script (a launcher shortens a script and the line moves);
    `kit-cite-resolve --strict` also reads the `file:line` pairs of backticked prose, a list that repeats the colon
    (`f:15,:82-88`) included, and reports a line past the end of the file `[ev: retro go-build-module-port Δ4]`.
    *Launchers and their tests.* A launcher needs no tool its Go command does not use: `install-skill.sh` and
    `check-skill-drift.sh` ask for a Go toolchain (exit 3 without it, `tests/install-skill.bats` IS5, IS5b,
    `tests/check-skill-drift.bats` SD8), not for `sha256sum` `[ev: retro go-install-tools-port Δ1]`. A bats case that
    runs an install script gives `--home` or overrides `HOME` (lint SH2, `tests/shell-hygiene.bats`)
    `[ev: retro go-install-tools-port Δ3]`. Every suite that runs a Go launcher under a changed or unset `HOME` builds
    the binary once in `setup_file` with the real environment (a fresh `HOME` is a fresh Go build cache);
    `go/internal/batshome` refuses a suite that does not (`TestEverySuiteOfTheRepositoryPrebuilds`)
    `[ev: retro go-toolbelt-small-port Δ4]`. The `PF-jarlock-*` cases of `tests/preflight.bats` are safe under
    `bats -j 4` (each has its own narrowed `PATH`; the file passed 41 of 41 under `-j 4`, twice), so the parallel batch
    rule needs no exception for it `[ev: retro go-scaffold-module-port Δ2]`. *A port refuses a false success inside the
    port.* A port stays byte-identical except where the differential finds the old tool exiting 0 over a result it did
    not check: that is turned into a refusal inside the port, declared in the changelog fragment and pinned by a named
    test; any other fix is its own commit (`CONTRIBUTING.md` § 2.2) `[ev: retro go-install-tools-port Δ4]`. *The deploy
    port.* The deploy's verify, backup and cache-buster steps are Go tests (`go/internal/ngdeploy` `jar_test.go`,
    `backup_test.go`); the launcher keeps no `BATS_TEST_MODE` or `NG_DEPLOY_STEP` shim
    `[ev: retro go-ng-deploy-port Δ6]`. The bash libs `vendor-version.sh` and `slotomatic-skip.sh` (once under
    `toolbelt/lib`) are deleted; `go/internal/vendorversion` and `go/internal/slotomaticskip` are the one reader of a
    module version and the one scan of a Slot-o-Matic skip `[ev: retro go-ng-deploy-port Δ7]`. Cosmetic and timing
    defects of the bash deploy are fixed together: the `build:` and `gate:` lines join names with spaces,
    `--with-slotomatic` satisfies strict mode, backup names are unique within one second
    (`TestBackupNamesAreUniqueWithinOneSecond`), a trailing carriage return of an env value is stripped with a warning
    `[ev: retro go-ng-deploy-port Δ5]`. The flag, exit-code and env surface of `scripts/ng-deploy.sh` is a SemVer
    surface (`CONTRIBUTING.md` § 4): a port outcome that refuses a former success, changes an exit code or reads the env
    file differently is a behaviour change, and the release that carries it bumps `VERSION`
    `[ev: retro go-ng-deploy-port Δ8]`. *The push gate and the small tools.* A failing `git rev-parse --show-toplevel`
    refuses the push with git's error, except in a bare repository, named in a one-line notice (`go/internal/prepush`
    `TestOutsideAWorkTreeRefusesWithTheGitError`, `TestABareRepositoryIsNamedInANotice`)
    `[ev: retro go-pre-push-port Δ1]`. The retro promotion exit compares the header flip with `git diff --no-renames`,
    so only a flip inside the same path counts (`go/internal/prepush/retro.go`) `[ev: retro go-pre-push-port Δ2]`. The
    live-doctrine set has one home, the two patterns of `go/internal/prepush/paths.go` (the shell copy
    `live-doctrine-set.sh` is deleted; `doctrine_test.go` pins the set) `[ev: retro go-pre-push-port Δ3]`. Comments and
    test titles describe the hook as the Go gate (`scripts/changelog-gate.sh`, `tests/build-retro-sync.bats`,
    `tests/changelog-gate.bats` name neither `pass_early` nor "the bash hook") `[ev: retro go-pre-push-port Δ4]`.
    `mirror-niagara-home.sh` judges a mirror dir that is not there yet by the longest existing ancestor plus the rest of
    its text (`orientguard.Reachable`) before it creates anything, refuses one it cannot resolve (exit 20), and treats a
    symlink at the mirror dir, whatever its spelling, as a guard B refusal (exit 20); nothing is created before every
    check has passed, and a source or mirror dir starting with `-` is a usage error (exit 1)
    `[ev: retro go-toolbelt-small-port Δ2]`. The live cards hold to 120 characters a line where a line can be wrapped: `BUILD-LOOP.md`
    and `skill/SKILL.md` are wrapped, and `go/internal/cardwidth` fails a card with more overlong lines than its count
    in `baseline.txt`, a number that may not go up `[ev: retro go-toolbelt-small-port Δ5]`.
  - **A network tool's bats run against a local `127.0.0.1` stand-in** (plain http and a throwaway self-signed
    https), never a stub of the client binary: curl stubs pinned argv/stdin plumbing the port no longer has, while
    the stand-in cases passed on the bash script and the port alike (`tests/obix-link-audit.bats` `_station`).
    `[ev: retro go-obix-link-audit Δ2]`
  - **XML and `.bog` lints port onto `go/internal/xmlsrc` only** (R8-D12, `go/README.md` § XML rules). Its first
    consumer is lint-agent-on-shape; split-package-check reads no XML. Change `Open`'s allocation (about 23 bytes
    per input byte) only after a measured slow sweep. `[ev: retro go-xmlsrc Δ1]` `[ev: retro go-split-package-check Δ1]`
    `[ev: retro go-xmlsrc Δ2]` schema-risk and slot-coverage take the module type from the first `<type>` element
    through it (a grep reader missed a tag over two lines, counted a commented-out one and named a `<dependency>`),
    and a slot annotation that never balances is an UNKNOWN row, never dropped. `[ev: retro go-schema-risk Δ3]`
  - **A lint header claims only what a test pins.** A promised suppression marker or fallback with no code behind it
    is deleted, not kept as advice (lint-config-sanity LCS-doc). `[ev: retro go-lint-config-sanity Δ2]`
  - **Never splice source text into a regexp, never pass a path with `awk -v`.** A dynamic awk regexp built from
    source text (`ln ~ expr "..."`) that is not a valid ERE kills gawk on that file while the lint keeps exit 0/1:
    quote it or use `index()` (none left in the three bash lints, 2026-10-24). `awk -v FILE="$f"` reads the path's
    backslash escapes and mangles the row: use `ENVIRON` or `FILENAME`
    (none left in the toolbelt scripts; `verify-module.sh` is a launcher, its checks are Go).
    `[ev: retro go-lint-delays Δ1]` `[ev: retro go-lint-ext-writable-shape Δ1]`
  - **One layered Go lint stack (user requirement).** `internal/javasrc` is the Java scanner only;
    `internal/lint` holds the `Rule` interface, the registry, the shared `Finding` type, the one output formatter
    and the one walker that parses each file once; each lint is `internal/lint/rules/<lint>/` (the rule and its
    tests); `cmd/<tool>/` stays a thin `main.go`, as in `go/cmd/gen-retro-index` and `go/cmd/check-facets-card`
    (PRs #288, #296). Adding a lint is one rule file plus its registration — never a copied walker, formatter or
    stripper. The version comparator and the Slot-o-Matic skip detector follow the same rule: one Go package each
    (`go/internal/vendorversion`, `go/internal/slotomaticskip`), never a private copy; no bash lib is left
    (`lint.Walk` and the runner in `go/internal/lint` hold them). `[ev: retro r8-t22-retro-deltas Δ9]` A scanner helper
    only one
    rule needs stays in that rule; the second rule that needs it moves it into `javasrc` with a test.
    `[ev: retro go-lint-session-store Δ2]` `internal/lintheader`
    `Lines` is the one reader of a lint header (its leading run of `#` and blank lines, no line cap: the former
    fixed lines 1-60 window cut off header lines, `[ev:]` tags included) and `internal/gen` `File.Run` is the one
    check-or-write flow of a generator; a second copy of either is a finding. `[ev: retro r9-lintindex-header Δ1]`
    `[ev: retro r9-guardpins-header Δ1]` `[ev: retro truth-ported-rules Δ3]` `[ev: retro r9-m2-gen Δ1]`
    `internal/ktssrc` `Tokens` is the one Kotlin-script reader. `[ev: retro go-lint-uberjar-api Δ2]` lint-structure
    L15 (signing block) and L14 (plugin pin) match their patterns on its `Code` line view (comments dropped, literal
    contents removed), never on raw `*.gradle.kts` text, and a script it cannot read is a visible WARN or exit 3;
    split-package-check reads no gradle content (file-name markers only). `[ev: retro r10-ktssrc-gradle-lints Δ1]`
    `[ev: retro r10-ktssrc-gradle-lints Δ2]`
  - **Pin every shared helper with a sync test.** A PR that moves copies into one `toolbelt/lib/*.sh` file or one
    shared function also adds a bats test that fails when a caller stops using it or a private copy comes back.
    Models: `tests/lint-structure.bats` LS15-sync (the one signing-block table,
    `go/internal/signblock`, pinned entry by entry by its own test and read by lint-structure L15, the preflight port
    and the build.sh port) and `tests/report-module.bats` RM-row-parser (one row parser in
    `report-module.sh`). Without the pin, "never a private copy" is prose and the next quick fix pastes the copy
    back. Review check: the PR names the pinning test and shows an OBSERVED mutation (re-inline one copy, the test
    goes red). `[ev: retro r10-dedupe-pins-measured-cuts Δ1]` `[ev: retro r9-m3-report Δ1]`
  - **A table-driven pin gives each row a positive control.** Each row carries a sample its pattern must match,
    checked before the absence, so a mis-escaped regex cannot pass silently (`tests/kit-packaging-pins.bats` PINS,
    #463). `[ev: retro r10-close-process-meta-lessons Δ6]`
  - **A test that edits a tool's source text to prove a guard is a finding.** The guard is tested through the
    command's interface with the data injected (an input, a fixture tree, the table the command runs over), never by
    `sed` over the script inside the test: such a case pins a spelling and is lost at the port (the bats case
    `VF-disjoint` was; its rule is pinned by `go/internal/vendorfloor` `TestSharedMethodNameIsAnEnvFault` and
    `TestDefaultTableIsDisjoint`). An observed mutation stays a review-time proof run by hand: `CONTRIBUTING.md` § 2.
    `[ev: retro go-lint-vendor-floor Δ2]`
  - **A dedupe stops at a call site that a generator or lint reads.** Before repeated call sites become a table,
    a loop or a generic runner, grep the kit for a generator, lint or test that matches them literally. Example:
    `toolbelt/gen-lint-index.sh` marks a lint Auto only when a non-comment line of `report-module.sh` invokes
    `"$TOOLBELT/<lint>.sh"`, so a generic `"$TOOLBELT/$tool.sh"` runner would turn the whole Auto column to "no"
    (PR #352 kept a two-line call site per member: the literal invocation, then the shared `lint_rows`). When such a
    reader exists, keep the literal call and share everything after it. The site-data table rule
    (`METHODOLOGY.md` § Domain correctness) does not override this. Review check: a refactor that turns literal
    invocations into data shows that grep and an unchanged `gen-*.sh --check`.
    `[ev: retro r10-dedupe-pins-measured-cuts Δ2]`
  - **No fork per input line.** A shell `while read` loop whose body pipes `printf`/`echo` of the record into
    `grep`/`sed`/`awk` (or reads it with `<<<`) costs a clone and an exec per line: 35-97 s on a client tree
    against 0.13-1.25 s for one awk per file with byte-identical output. Write the lint as a Go rule on
    `go/internal/lint` (the shared runner reads each file once; line helpers in `rules/linescan`); a bash script
    that must stay runs one awk per file. `tests/lint-fork-per-line.bats` scans every `toolbelt/lint-*.sh` and fails on
    a fork
    not in its frozen baseline (`tests/fixtures/lint-fork-per-line/baseline.txt`); a fixed fork deletes its
    baseline row, a new one is never added there. `[ev: retro r8-t22-retro-deltas Δ2]`
    `[ev: retro line-loop-lint-forks Δ1]`
    The same class covers a fork per ITEM over a listing captured once: `for jar in …; do printf "$LSOF_OUT" |
    grep -qxF "n$jar"` grows with items times listing size and hung `preflight.sh` for more than 10 minutes on
    410 jars (#432). Load the item set and the listing into one awk (set lookup, one pass). The guard above
    covers only `while read` loops in `lint-*.sh`, so any other script pins this with a bounded-time bats case
    at a realistic item count (hundreds), as `tests/preflight.bats` PF-jarlock-bulk-timeout does.
    `[ev: retro r10-fork-per-line-again Δ1]`
  - **Literal-aware and scope-aware Java scanning.** A lint that reads Java text never matches inside a string,
    a char or a text block, and never lets a nested lambda or anonymous class end the enclosing method. Use the
    Go Java scanner `go/internal/javasrc` (`Strip` for comments with literals kept, `Methods` for method
    bounds; the awk lib toolbelt/lib/method-boundary.sh it ported is retired) (T8k-1, #297); a private stripper is a
    finding. Four fail-open bugs in
    one round came from private strippers (lint-driver-scaffold #277/#283, lint-service-types #279/#285,
    `mb_strip` itself #278). `[ev: retro r8-t22-retro-deltas Δ3]` `[ev: retro truth-ported-rules Δ1]` The
    lint-write-path and lint-arbitrary-ord
    ports read `linescan.Code`. `[ev: retro go-lint-delays Δ2]` `[ev: retro go-lint-arbitrary-ord]`
    Match on blanked source (comments and literal contents removed: `go/internal/javasrc` `Strip` then
    `BlankLiterals`) and on the whole statement, not the raw line: raw lines flag a call inside a comment or a
    string (lint-delays, lint-timers, lint-no-system-out) and miss a call split over lines
    (lint-null-context-write). A finding row carries `file:line` with a real line number, never an empty line
    or a rule ID in that position (lint-timers file-level rows, lint-structure L10/L14); `Line` 0 is only for a
    finding about the whole file (`go/README.md` § Adding a lint rule). `[ev: retro truth-ported-rules Δ2]` A flag
    test over joined `@NiagaraProperty` text reads comment-stripped code too: lint-config-sanity CS2 and the
    slot-coverage OPERATOR set read raw text, so a READONLY slot whose annotation comment says "not OPERATOR" was
    flagged; both read stripped text now, as statusparity and facets-req already did. A golden recorded from the bash
    can pin such a false positive: the truth fix updates that want and names the difference.
    `[ev: retro r10-lint-fp-459-rcscan-slotcov Δ1]` Owed engine item G51. `[ev: retro go-lint-structure Δ3]`
    `[ev: retro truth-audit Δ3]` An awk regex never uses `\b`: in gawk and POSIX awk it is a backspace (0x08), the
    word boundary is `\y`, so `/\bclass\b/` never matches and the lint can never fire (lint-demand-scope, fixed by
    its Go port). Prefer the Go engine. `[ev: retro truth-audit Δ8]` `[ev: tests/awk-word-boundary.bats AWB1]`
    A backward walk (the binding or guard "N lines up") stops at the enclosing method or class-level lambda body
    (`javasrc.Scopes`, `Enclosing`), never at a line budget alone: lint-delays took an earlier method's floor and
    lint-servlet an earlier method's `try {`. A change to the shared scanner re-runs every rule's goldens and
    declares each changed row (#405 wrapped signatures: lint-size, lint-ws-placement). `javasrc.Methods` now reads two
    shapes (wrapped signatures, body depth) unlike `mb_parse`; a bash lint on `mb_parse` keeps the old reading until
    ported.
    `[ev: retro go-lint-delays-method-scope Δ1]` `[ev: retro go-lint-delays-method-scope Δ3]`
    `[ev: retro go-lint-servlet-try-scope Δ2]`
  - **Fix a lint false positive by modeling the framework, never by suppressing it.** Encode the framework behavior
    that makes the code correct, with a RED truth fixture (Baja's equal-value skip in `hotwrite.Hot`, #445); an
    allow-list or a suppression is a finding. `[ev: retro r10-close-process-meta-lessons Δ4]` lint-servlet
    cache-nofinger models the request contract: a `max-age` that only a `?v=`-fingerprinted request receives (the
    then-branch of a fingerprint-test ternary, or a private helper's boolean parameter that every caller passes such a
    test) is no row, while a build-time token the servlet cannot see stays one
    (`go/internal/lint/rules/servlet/fingerprint.go`). Before the RED test for an issue checklist, run
    `git log origin/main --grep '#<issue>'`: eight of the nine #459 bullets were already fixed.
    `[ev: retro r10-lint-fp-459 Δ1]`
  - **A truth case is RED on the old code for the reason it names** (METHODOLOGY.md § Kit maintenance, observed
    flips): a case that only exercises the bug can pass before the fix (a brace in a literal where the body already
    acts; a short zip payload stored, not deflated, so the old byte read found it). Pick the input that flips the
    outcome and assert the test's own precondition. A mutation spot check likewise uses a case that reaches the
    guarded code. `[ev: retro go-lint-license-gate Δ1]` `[ev: retro go-lint-bformat-call Δ1]`
    `[ev: retro go-lint-wb-threading Δ3]`
  - **Golden cases come from the recorder or `golden.Run`'s replay, never a second tree builder:** a rebuilt tree
    lost a final newline and moved an error position (3:1 vs 2:11). A shape the format cannot hold (an empty
    directory replays as a missing root) gets a direct Go test (`rules/licensegate` `TestEmptyDir`). The recorder
    copies every root argument (file roots too) so no machine path enters a golden: `grep -l /tmp/ testdata/*.txt` is
    empty before a golden commit. `[ev: retro go-lint-agent-on-shape Δ2]` `[ev: retro go-lint-license-gate Δ2]`
    `[ev: retro go-lint-link-target-flags Δ2]` Record the trees under a path with no segment the tool matches on:
    rc-scan's `-path '*/rc/*'` matched the recorder's own scratch directory. `[ev: retro go-rc-scan Δ2]`
    A command that reads jars records them as `(jar)` sections (entries in archive order with their method, stored
    or deflated), fixture class headers as `(class N)`, any other binary as `(base64)` and an empty directory as
    `(dir)`; record only the paths an argument names, so a jar's source tree does not double the golden.
    `[ev: retro go-verify-module Δ1]`
    A write-side tool's case pins every file the run leaves (the whole tree after the run, never a chosen file
    list), so a stub left behind or a write outside the target directory fails it; new-retro's out-of-dir write
    showed up only as an extra `@expect` file. Inject the clock into the command (`Command(today)`) and fake `date`
    in the recorder, never read the real clock in a case `[ev: retro go-new-retro Δ3]`. The golden harness has no
    update flag: a `declared difference` golden is copied from the `go test` "got" block, so the commit that
    declares it is reviewed line by line `[ev: retro r10-verify-module-truth Δ3]`.
    A Go port's goldens replay through `golden.Runner` and record through `golden/record/record.sh`
    (`go/internal/lint/rules/golden/record/README.md`): hermetic environment, the whole post-run tree (`@after`,
    `@gone`), modes, symlinks, directories, the exact case count and `@kind` pinned to `record.env`; no package keeps
    a private loop or recorder. `[ev: retro r10-golden-runner Δ1]` `record.env` `EXTRA` pins every file the script
    sources, not only the script (a preflight recording ran without `lib/signing-block.sh`, a bash table since
    retired: recording again needs the toolbelt of the pinned `COMMIT`).
    `[ev: retro r10-golden-runner Δ3]` A case's environment is only what it declares (`PATH`, `HOME` and `LC_ALL`
    defaulted), and the wrappers' Go binaries are built once before the cases, never under the case PATH.
    `[ev: retro r10-golden-runner Δ4]` A clock or a pid the bash exposes is faked in the case tree and injected in Go:
    a fake `date` prints the stamp `Host.Now` returns, so the manifest stays a plain recorded golden
    `[ev: retro go-station-snapshot Δ1]`; a recording that leaks `$$` becomes a `truth-*` case with the pid replaced
    by the injected `Host.Pid`, stated in its `@kind`, never dropped `[ev: retro go-kit-ticket Δ3]`. An external
    command is pinned with a fake in the case tree that echoes its argv and the files it is handed, never the host
    binary on the case PATH (the host gh sat in `/usr/bin`). `[ev: retro go-kit-ticket Δ2]` A golden that mirrors a
    bats run reads the bats fixture in place (`@REPO@/tests/fixtures/...`), never a copy that can drift or carry a
    client string. `[ev: retro go-triage-console Δ5]` A file name holding a tab cannot be a recorded entry: the
    recorder's snapshot index is tab-separated and loses it. `[ev: retro go-station-snapshot Δ2]` A new Go tool with
    no bash source still replays through `golden.Runner`: hand-written cases, no `record.env`, each `@kind` a
    `truth:` line, and a `testdata/README.md` naming where the fixtures' shapes come from
    (`go/internal/niagaratest`). `[ev: retro r10-run-niagara-test-go Δ1]` A golden-format conversion is proved by
    re-recording from the pinned bash and `diff -r`, not by re-reading: a converter bug that changes an input changes
    the bash output too `[ev: retro r10-golden-runner Δ2]`; the converter reads bytes, not text (Python text mode
    turned CRLF into LF, and a UTF-8 decode failed on a non-UTF-8 case): binary mode or latin-1, split on `\n`
    only. `[ev: retro r10-wiringmap-runner Δ1]`
  - **A write-side tool validates every operand before its first write and lands all or nothing**
    (`go/internal/newretro`, the Go port of `toolbelt/new-retro.sh`). The whole slug is checked, not a prefix
    (the bash glob read 6 characters, so `abcdef/../../x` reached `cp`) `[ev: retro go-new-retro Δ1]`; `--date`
    must be a calendar date and `--deltas` a count, both before the stub is written (exit 3), because `--date ../x`
    wrote outside retros/ yet flipped the envelope `[ev: retro go-new-retro Δ2]`; a section that is missing or has
    no `retro_pending` exits 3 before anything is written, and an already-true envelope is reported as such, never as
    a flip `[ev: retro go-new-retro Δ5]`. A shared file is rewritten through a temporary file and a rename, and a
    later failure removes the stub and restores the index `[ev: retro go-new-retro Δ4]`. Never size a loop, slice or
    builder from an input whose parse error was dropped: `strconv.Atoi` on an overflow returns the clamped maximum
    with its error, and one such golden (`--deltas 99999999999999999999`) took the host to 37 GB RSS; bound the value
    (0-99) and check the error in the parser `[ev: retro go-new-retro Δ6]`. A tool that read-modify-writes a
    committed file holds one exclusive `flock` on a directory that is never replaced, from its first read through
    its last rename (generators included): new-retro locks `retros/` itself, because a lock on BUILD-STATE.src.md
    or INDEX.md, which it replaces by rename, can land on a stale inode, and the kernel drops the lock when the
    process dies. Its race test forces the interleaving with a barrier after the read, never a sleep
    (`go/internal/newretro/concurrent_test.go`). `[ev: retro r10-new-retro-flip-lock Δ1]`
  - **Reuse the engine before adding to it:** a per-file rule may set `Finding.Path` to any subject (the runner fills
    only an empty one); a rule that needs literal text and code positions together reads `javasrc.MaskLiterals` (same
    line lengths) instead of mapping `BlankLiterals` columns back. An engine option a port does need (`Spec.IntFlags`)
    lands as its own green commit, then the port with its goldens. `[ev: retro go-lint-status-parity Δ2]`
    `[ev: retro go-lint-ws-placement Δ3]` `[ev: retro go-lint-size Δ3]` A tool whose contract is not a lint (its
    operand is not a source root, or its rows and arguments fit no engine mode) is its own `go/cmd/<tool>` over the
    shared packages, reusing the engine's walk, `Finding.Row` and `golden.Read`; its retro records the misfit
    (rc-scan, bog-audit, obix-link-audit, schema-risk with its verdict exits, slot-coverage, verify-module,
    preflight). Its goldens replay through `golden.RunMain` (`golden.Run` for a `cli.Main`), extended rather than
    copied when a port needs a section it lacks. `[ev: retro go-rc-scan Δ1]` `[ev: retro go-slot-coverage Δ1]`
  - **An XML or `.bog` lint reads through `internal/xmlsrc`** (`go/README.md` § XML rules): a station `config.bog`
    is zipped, so a text read sees compressed bytes and passes clean; a malformed file is one positioned error,
    printed once. `[ev: retro go-lint-bformat-call Δ2]` `[ev: retro go-lint-agent-on-shape Δ1]`
    A well-formedness rule the kit enforces on a `.bog` is checked against Niagara's reader first: where XML 1.0
    and `javax.baja.xml.XParser` disagree, the station's reader is the truth. `XWriter.safe` saves a NUL in a String
    slot as `&#x0;` and `XParser` reads it back, so `xmlsrc` reads U+0000 in a `bajaObjectGraph` with one named
    WARN (`Doc.Warnings`, `XML  WARN  <bog>:<line>:<col>  U+0000 in N places`) and keeps refusing it in any other
    document; never exit 3 for the whole file, never a silent pass. `[ev: retro r10-xmlsrc-nul-per-niagara Δ1]`
  - **A bash `while IFS= read -r x` loop drops an unterminated last line** (7 of the 13 Tridium lexicons end without
    one): a byte-identical port keeps the drop and its truth fix removes it; a bash lint that stays reads
    `while IFS= read -r x || [ -n "$x" ]`. `[ev: retro go-lint-lexicon-ascii Δ1]`
  - Owed code from the round-10 lint ports (client findings, rule gaps, engine fields) stays an `open_issue:` in
    the port's `ledger.d/2026-10-24-*` fragment (or `ledger.d/2026-10-24-r10-fold-late.md`), not doctrine:
    `[deferred: retro go-bog-audit Δ1]` `[deferred: retro go-bog-audit Δ2]` `[deferred: retro go-bog-audit Δ3]`
    `[deferred: retro go-bog-audit Δ4]` `[deferred: retro go-bog-audit Δ5]` `[deferred: retro go-bog-audit Δ7]`
    `[deferred: retro go-lint-arbitrary-ord Δ1]` `[deferred: retro go-lint-arbitrary-ord Δ2]`
    `[deferred: retro go-lint-arbitrary-ord Δ3]` `[deferred: retro go-lint-uberjar-api Δ1]`
    `[deferred: retro go-rc-scan Δ3]`
    `[deferred: retro go-lint-delays-method-scope Δ2]` `[deferred: retro go-lint-duplicate-helper Δ2]`
    `[deferred: retro go-lint-duplicate-helper Δ3]` `[deferred: retro go-lint-hot-write Δ1]`
    `[deferred: retro go-lint-hot-write Δ2]` `[deferred: retro go-lint-hot-write Δ3]`
    `[deferred: retro go-lint-inert-coordination Δ1]` `[deferred: retro go-lint-inert-coordination Δ2]`
    `[deferred: retro go-lint-inert-coordination Δ3]` `[deferred: retro go-lint-inline-site-literal Δ3]`
    `[deferred: retro go-lint-js-pair Δ1]` `[deferred: retro go-lint-js-pair Δ2]` `[deferred: retro go-lint-js-pair Δ3]`
    `[deferred: retro go-lint-lexicon-ascii Δ2]`. Moving the Python `str` helpers (`internal/htmltext/unicode.go`) to
    their own package waits for a second consumer (one today): `[deferred: retro go-lint-manual-labels Δ4]`
  - **Fail-closed input listing.** A toolbelt script never feeds a loop from a raw `find`; it lists its files once
    with the Go engine's walker (`lint.Walk` in `go/internal/lint`, which the shared runner calls), because `find` read
    through `< <(...)` or a pipe hides its exit status and an unreadable sub-directory becomes a clean pass. Review
    check: `grep -n 'find "' toolbelt/*.sh` outside `lib/`. A new lint never pastes the parse/walk/exit
    skeleton: it is a Go rule under `go/internal/lint/rules/<lint>/` that declares its `lint.Spec` (argument
    `Mode`, `Select`, `EmptyError`) and leaves parsing, the walk and the exit code to the shared runner; a private
    walk or exit tail is a finding. The bash skeleton these rules were first written for (`awk_lint_parse`,
    `awk_lint_run`, `awk_lint_list`, `awk_lint_exit`) is removed with its lib.
    `[ev: retro awk-lint-skeleton Δ1]` `[ev: retro awk-lint-line-loops Δ1]` `lint.Walk` never prunes its start point
    (as `find -mindepth 1`); the Go lint-structure still does (`dotName`, kept for byte identity, so
    `lint-structure.sh .`
    skips L10), owed. The bash list was newline-separated, so a path holding a newline became two missing paths; the NUL
    separation that was owed is closed by the removal of `lib/scan-files.sh` and its `while read` callers
    (changelog fragment `2026-11-13-remove-dead-bash-lint-libs`): `lint.Walk` returns a Go slice.
    `[ev: retro go-lint-structure Δ2]`
    `[deferred: retro go-e2-tiny-lints Δ2]` A root with no input files is an ERROR (exit 3), never a
    silent pass (35 of 40 lints exited 0 on an empty root, 2026-10-22; Go engine switch `lint.Spec.EmptyError`,
    owed item G50; the four bash lints with a private empty-root row are Go rules with `EmptyError` now, and
    lint-vendor-floor exits 0 on an rc dir with no `vendor/` by its header). `[ev: retro r9-m1-walkers Δ1]` A walk
    follows a symlinked root like `find -H` (Go: `os.Stat` on the root), never a symlink below it and never `-L`
    (`go/internal/lint` `TestWalkOrderAndSelection`, mutation WALK-symroot). `[ev: retro symlink-root-walk Δ1]`
    lint-vendor-floor keeps a
    walk of its own (it enters dot directories) under the same rules: a symlinked `vendor/` is followed, and an
    unreadable sub-directory, a `vendor/` link that leads nowhere or an rc dir that cannot be searched is exit 3
    before any tool is asked (`go/internal/vendorfloor` `TestListVendoredFollowsASymlinkedRoot`,
    `TestUnreadableSubDirectoryIsAnEnvFault`, `TestDanglingVendorLinkIsAnEnvFault`,
    `TestUnsearchableRcDirIsAnEnvFault`). `[ev: retro go-lint-vendor-floor Δ1]` A per-file read fails closed too:
    `grep … "$f" 2>/dev/null || true` reads an unreadable file as no hit and `xargs awk` splits a path on
    whitespace: the slot-coverage and schema-risk ports exit on an unreadable input now `[ev: retro go-schema-risk Δ2]`;
    verify-module's `--src` reads stay owed (phase B). `[deferred: retro r9-m1-walkers Δ2]` Go tools: `CONTRIBUTING.md`
    § 2.2 "Fail closed on I/O"; shell `exit` inside `$( )`:
    `CONTRIBUTING.md` § 6. `[ev: retro fail-closed-walks Δ1]` `[ev: retro truth-audit Δ2]` A tool that judges a log
    fails closed on a cut read: a line past `bufio.Scanner`'s cap (`bufio.ErrTooLong`) is a FAIL reason at its line
    number, never a silent end of input, because a failure after it would go unseen (`go/internal/niagaratest`).
    `[ev: retro r10-run-niagara-test-go Δ2]` A results-file verdict fails on skips and on any FAIL test-method, config
    methods included: TestNG's root counts leave `is-config` methods out, so a failed `@BeforeClass` reads failed=0
    with skips (`go/internal/niagaratest/testdata/testng-config-skips.txt`).
    `[ev: retro r10-run-niagara-test-testng Δ2]`
  - **A path filter in a gate skips only paths no check applies to.** A gate that picks its checks from the
    changed or staged paths (a hook, a CI step, a wrapper) states, for each class of path it can see (code, tool,
    doc, data, generated), which check runs or why none applies. An early exit is proven by a test that changes
    ONLY a skipped class, with a defect the gate's checks would catch, and asserts the outcome; a skip test that
    changes a clean file proves nothing. A data class that has a check gets one that fails closed: data paths
    configured with no check is an error, not a pass (niagara-research PR #46, `GATE_DATA_PATHS` +
    `GATE_DATA_CHECK`). Kit instance: `.githooks/pre-push:44-50` skips `sweep-build-state.sh` for a
    `retros/`/`ledger.d/`/`BUILD-STATE.md`-only range, the files sweep checks; CI runs sweep unfiltered, and the
    hook fix is an owed `open_issue`. Review check: the PR names the data-only test and shows it red on the old
    filter. `[ev: retro r10-path-keyed-gates-skip-data Δ1]`
  - **A hook that computes a push range handles both all-zero shas.** A new remote branch (all-zero remote sha) is
    gated from its merge-base with `origin/main`, never by diffing the lone local sha against the working tree; a
    delete (all-zero local sha) has nothing to gate; every git call refuses on failure (`.githooks/pre-push`,
    `tests/build-retro-sync.bats` H19-H21). `[ev: retro r9-m1-walkers Δ4]`
  - **An identity pin between shared copies does not skip where drift happens.** A test that keeps copies in two
    repositories byte-identical compares with the upstream's committed `origin/main`
    (`git -C <upstream> show origin/main:<path>`), not a sibling working tree, and skips only when the upstream
    repository is really absent, naming what it looked for. The niagara-research hook pins skipped in every
    worktree, and both downstream copies drifted unseen (module-navigator #11, niagara-help #10). Review check:
    the pin fails in a scratch layout with an old copy, and the message names the sync command.
    `[ev: retro r10-path-keyed-gates-skip-data Δ2]`
  - **Citation pre-filter.** `toolbelt/kit-cite-resolve.sh [--strict] <card>...` (`go/cmd/kit-cite-resolve`)
    resolves every evidence pointer of the given cards and prints one row per pointer with its status
    (RESOLVED, MISSING_FILE, MISSING_SECTION, MISSING_DELTA, LINE_OUT_OF_RANGE, DRIFT, BARE_ID, UNPARSED, AMBIGUOUS,
    TOOL_ERROR)
    and an excerpt of the cited line; a bare or partial path is searched in the repo, organized/, the versioned source
    and the client checkouts (`--clients`), every copy checked, and AMBIGUOUS lists the candidates, never a guess.
    RESOLVED means the cited place exists, never that it says the claim: a reviewer
    still reads the excerpt. Not findings: HISTORICAL_DRIFT (a moved target on a history card: retros/, ledger.d/,
    BUILD-STATE, CHANGELOG), UNVERIFIABLE_KIND (engram, live, VCS, command-run or decision evidence) and
    SKIPPED_TEMPLATE (`<stem>` placeholders); the summary counts LIVE and HISTORY apart. Exit 0 / 1 on a finding
    under `--strict` / 3 usage or an unreadable root. `[ev: retro go-kit-cite-resolve]`
    `[ev: ledger.d/2026-10-24-r10-kcr-status-split.md]`
    `[ev: ledger.d/2026-10-24-r10-kcr-paths-kinds.md]`
    OUTSIDE_REPO is a finding: an `[ev: …]` token naming a `~/` or absolute path, which resolves on one machine only
    (cite a repo-relative path, or `[ev: live read of …]`). On a live card a backticked `toolbelt/`, `scripts/`, `go/`
    or `tests/` path of prose must exist under the kit or the repo (MISSING_FILE otherwise; the generated
    `toolbelt/INDEX.md` and `go/bin/` pass), so deleting a file fails the gate until the doctrine naming it is reworded.
    `[ev: retro remove-dead-bash-lint-libs Δ1]` `[ev: retro remove-dead-bash-lint-libs Δ2]`
    A `guides-clean` line pointer carries a quoted anchor right after its lines (`` `G/<page>.txt:12` "a phrase of line
    12" ``
    or the same after a tag's `guide <page>.txt:12`): the rendered guide copies shift on every re-render, so a bare line
    number
    drifts while still resolving. The phrase must sit on a cited line, give or take 2 lines; otherwise the pointer is
    DRIFT, naming the lines that hold it now (HISTORICAL_DRIFT on a history card). An anchor outside guides-clean is
    shown, not checked. `[ev: retro r10-kcr-guide-anchor-drift Δ1]` An ignored, regenerated tree (`versions/*/`) keeps
    no history, so a re-render erases what an old pointer read; write the anchor at citation time (the #511 sweep had to
    rebuild the old rendering with the renderer from git to recover it). `[ev: retro r10-kcr-guide-anchor-drift]`
    A pointer grammar matches every character a real file name uses: a pattern that rejects one (the dot inside
    `BUILD-STATE.src.md`) does not fail, its leftmost match silently reads a shorter, wrong name. Each such grammar
    pins a case per legal name shape (`go/internal/citeparse` `TestCardSources`), and a pointer that resolves only
    after a rewording is a parser bug, not a doctrine edit. `[ev: retro r10-citeparse-dotted-section-path Δ1]`
    The parser (`go/internal/citeparse`) reads `x.jar!entry` as a `jar` pointer (the jar resolved, the entry noted
    unchecked), `§ 11.1-11.3` as its two ends, every number of `§ 3, § 5.2` and `§§ 3, 5`, a backticked path with
    spaces (the course tree is a path base), and an unclosed `[ev:` inside a code span that closes on its line as
    literal code. Measure a parser fix with a kit-wide before/after diff of row keys, not only on the card that
    exposed it, and give each shape a wider pattern admits a negative test for the prose it must still reject
    (the first GREEN run added 4 MISSING_FILE rows and read backticked `code x-rt …` labels as paths).
    `[ev: retro r10-kcr-false-positives Δ1]` Round 2 reads elided placeholders (`…Δk`, `retro YYYY-MM-DD-…`) as
    SKIPPED_TEMPLATE, the `javap x.jar[!entry]` tag clause like the prose `javap of <jar>` form, a niagara-help
    relative path from `versions/<ver>/` first, and `x.zip!entry` after `code` or `course` as an `archive` pointer
    (the zip resolved, the entry unchecked). A triage class is a hypothesis until a kit card shows it: grep the kit
    and the pinned tests before writing code (two of six classes had no instance, or a test pinning the behaviour as
    intended), and diff the excerpt column with the status, because the version-first read changed excerpts but no
    status. `[ev: retro r10-kcr-false-positives-round2 Δ1]`
- Provenance of the former inline lint enumeration (frozen; new lints cite in their own header, which the index
  carries): [ev: retro umbrelladashboard-module-creation] [ev: retro dashboard-status-state-modeling Δ3]
  [ev: retro apillm-headless-servlet-rt-4.14-deltas Δ8] [ev: retro apillm-wb-subscription-refresh-and-points-deltas Δ3]
  [ev: retro campaign8-lint-delays] [ev: retro campaign8-lint-servlet] [ev: retro campaign8-structure]
  [ev: retro campaign8-wb-audit] [ev: retro campaign9-demand-scope] [ev: retro campaign9-ext-writable-shape]
  [ev: retro campaign9-silent-protection] [ev: retro live-diagnosis-hardening-deltas Δ1]
  [ev: retro live-diagnosis-hardening-deltas Δ3] [ev: retro live-diagnosis-hardening-deltas Δ5]
  [ev: retro module-hardening-failure-modes-deltas Δ11 BLD2] [ev: retro module-hardening-failure-modes-deltas]
  [ev: retro new-lints] [ev: retro panccadia-defrost-sequencing-hmi-reload-deltas Δ1]
  [ev: retro panccadia-defrost-sequencing-hmi-reload-deltas Δ5] [ev: retro wb-vendor-ux-wave3-vendor-drivers-deltas].
- Every lint that ships in a campaign carries a REAL-TREE smoke on the four client module roots: exact COUNT + SUBJECT
  of each finding + one ABSENCE pin (a slot that must NOT be flagged) — a bats fixture alone is not acceptance
  (METHODOLOGY K22). `[ev: retro campaign8-close-process-meta-lessons §lesson 11]` Any new checker runs once on the real
  tree before its first push, and each false-finding class it shows becomes a pinned case before release
  (kit-cite-resolve: green fixtures, then 2046 non-RESOLVED rows on its first real run, 9 classes false).
  `[ev: retro go-kit-cite-resolve Δ1]`
- **Before releasing a new ADVISORY lint, smoke it read-only on one real client checkout and on decompiled vendor
  code,** and record the row count and one sample verdict (genuine / false) in the feature doc — the cheapest
  evidence of its noise level, and the place a scope rule (one checkout, not a directory of checkouts) shows up.
  Report counts only in this public repo. `[ev: retro deferred-lints-2026-10-03-close Δ5]`
- **A lint row is a lead until it is read:** before reporting a row as a defect, read the code at the installed
  commit and what the framework does there, and report what you read; two round-10 sweep rows were already guarded
  or named the wrong failure. `[ev: retro r10-close-process-meta-lessons Δ2]` A false-positive report names the
  client line and the rule clause that fires; the fixer re-runs the rule at the reported commit before choosing the
  fix (#459 named a silent-protection clause that was not the one firing). `[ev: retro issue-459-truth Δ1]`
- **A client-tree FAIL count is current only over live roots:** stale checkouts and `_salvage/` copies keep old
  defects (all 21 Cliente lint-link-target-flags rows came from them; the live tree had 0), so name the live module
  roots, or prune those, before reading a count as current. `[ev: retro go-lint-link-target-flags Δ1]`
- The automated half of the gate is `toolbelt/verify-module.sh <jars…>` (bytecode 52, signature, type resolution;
  `--target-version` / `--stored` / `--src` opt-in). A jar that has not passed it does not go to a station. `--src`
  sub-checks: `typecount`, `facets` (raw-number MIN/MAX), `facets-req` (OPERATOR numeric without facets key;
  setpoint/count-like without UNITS/PRECISION — WARN), `ord-literal` (hardcoded station:|slot:/ string — WARN)
  [ev: retro campaign8-facets-lint].
- **No test type ships in a production jar:** a moduleTest compile can append the part's `srcTest/` types to the
  production `module-include.xml` (`types/moduleTest.md` § `moduleTest-include.xml`, plugin-version trap). The guard
  is two FAIL rows, and either one blocks "done": `lint-agent-on-include-sync` sub-check `test-type-in-prod` (run
  by `report-module.sh`) and the `moduletest` row of `verify-module.sh --src`, which FAILs once per production
  `<type>` whose class is declared under the part's `srcTest/` or listed in its `moduleTest-include.xml` (a
  malformed XML file is exit 3, never a PASS). `[ev: retro r10-lint-test-types-in-prod Δ2]`
- **Aggregated punch-list before hand-off:** run automatically by `toolbelt/build.sh` at the end of every successful
  build (pass `--no-report` to skip for inner loops). To run standalone:
  `toolbelt/report-module.sh <module-root> [--target-version x.y] [--console-dir <dir>] [--profile <ui_profile>] [--legacy] [--wiring-map <file>] [--niagara-home <dir>]`
  — composes the non-lint checks above per profile artifact (schema-risk per D9a, rc-scan per -ux artifact with the
  module's `ui_profile` from its BUILD-STATE envelope as `--profile` and `--legacy` for a deployed module not yet
  restructured, ESLint on -ux rc js, optionally triage-console) plus every lint marked Auto=`yes` in the generated lint
  index (`toolbelt/kit-state.sh lint-index`) (per-artifact or once per module-root, as its usage names) — the index, not
  this bullet, is the list of what it runs `[ev: retro kit-meta-hygiene-2026-10-01 Δ3]`; the link-target-flags lint gets
  the wiring map (`--wiring-map`, else `docs/wiring-map.md` in or beside the module root), a slot-coverage
  facade/empty-lexicon FAIL is a FAIL row, and ADVISORY rows (console-only trips) are relayed with their own count,
  never as PASS or FAIL `[ev: retro panccadia-commissioning-lessons Δ9]` `[ev: retro alarm-console-design Δ3]`; the
  template lint `lint-ntpl-manifest-deps` runs once per module root with the installation `build.sh` passes
  (`--niagara-home <niagara_home>`, else `NIAGARA_HOME`), so a stock module a station template lists is no finding and a
  module nobody declares or ships is a FAIL row; with no installation its `ntpl-deps` rows are WARN
  `[ev: retro ntpl-lint-walk-k-rows Δ4]`; `build.sh --feature-doc <file>` forwards the feature doc, whose
  missing steps are ADVISORY rows; `lint-vendored` runs on a -ux part's `src/rc` next to `vendor-floor` (WARN rows for
  a vendored file at a version the kit's defects table lists, no row without `vendor/`; issue #1145);
  exit 1 = punch-list has FAILs that block hand-off.
  [ev: retro campaign7-report-module] [ev: retro campaign8-report-integration] [ev: retro report-module-orphan-wiring]
  [ev: retro build-sh-auto-chain]
- **Baseline punch-list (`.report-baseline`):** a module that already carries FAIL rows keeps them in
  `<module-root>/.report-baseline`, committed with the module, so a change that adds none is hand-off-ready:
  `toolbelt/report-module.sh <module-root> --write-baseline` writes it from the run's FAIL rows (sorted,
  de-duplicated; the exit code is the run's). One key per line, `<artifact>  <check>  <detail>`: the row without
  its status, a path cut to its file name and a number standing alone (line number, count) read as `N`, so the
  key survives unrelated edits. With the file, the report prints the FAIL rows in two groups, NEW and BASE, the
  summary reads `f FAIL (n new, b base in <file>)` (never a bare "0"), and the verdict and exit code read the NEW
  rows only: zero NEW is exit 0, which `build.sh` maps to hand-off as before (`build.sh` itself is unchanged; it
  reads the exit code). The floor is never baselined: a verify-module gate row or a schema-risk row counts as
  NEW even when listed (a WARN row names the line) and `--write-baseline` leaves it out; a SKIPped floor check
  still reads INCOMPLETE (exit 4); the row of a member that "exited N with no FAIL row" (a crash) is NEW and
  left out the same way, for any member; triage-console lines are always NEW. A line no FAIL row matches is a WARN
  `stale baseline line` row with no exit change: delete it, the baseline only shrinks. `--no-baseline` ignores
  the file for one run. Rows that differ only in a line number or a count share one key, so a second site of an
  already listed finding in the same file is BASE: review the diff of the BASE group when that matters.
 (source: delta B7 of an external session retro, 2026-11-13)

## 6. Deploy (station) — operator
- **A jar is delivered only to `<installation>/modules` of its target version.** Do not create a delivery folder (no
  per-build or per-sha copy, no hand-off or `Downloads` copy); `build/libs` is gradle's scratch output. The installation
  is the one whose Niagara version the jar was compiled for (`toolbelt/check-target-version.sh <jar> <niagara_home>`).
  `[ev: issue #1485]`
- `compileModuleTestJava` appends test types to the production `module-include.xml`. `build.sh`, `ng-deploy.sh` and the
  client pre-push hook refuse that (exit 10 before gradle, exit 1 on push). Run
  `git checkout -- <part>/module-include.xml` after each moduleTest compile; moving the line does not stick.
  `[ev: issue #1491]`
- **MANDATORY before a live-station deploy — the §5 schema-risk verdict must be SAFE:** a **LOSSY/OUTAGE** verdict means
  the new jar's slots no longer match the station's saved `.bog` and it will fail to load. Proven LIVE: an OUTAGE-class
  retype (`BStatusNumeric`↔`BDouble`, `BRelTime`↔`BComplex`) crashed client A after a ModuleA reload —
  `SEVERE [sys] Cannot load station`, a full outage, not a warning. NEVER deploy a LOSSY/OUTAGE change to a station
  holding saved data without a bog migration. `[ev: corpus B800 §800.8]` `[ev: corpus B795]`
- Sign for the target (whether a dev-signed jar loads depends on its `niagara.moduleVerificationMode`: read it,
  build-verify.md §Signing per deploy target), stop station, replace jars in `<niagara_home>/modules/`, start. Place
  components at their fixed ORDs;
  link points. Open the URL.
- **Save the station and stop every running write batch before a module install:** installing or upgrading a module
  restarts the station, and a batch still running (links, copies, slot writes) is cut mid-way with the unsaved part
  lost. Finish or pause the batch, save, then install; after the restart re-read what the batch wrote. A field job lost
  the station at link 77 of 105 this way. `[ev: retro field-commissioning-notes Δ1]`
- Which profile jars a host needs and which Software Manager install/upgrade steps stop the station or reboot the host:
  `types/platform.md` § 1-2.
- **Pre-deploy gates for a PRODUCTION station — all MANDATORY, before the first jar is loaded:**
  1. **Boot smoke on the TARGET distribution and version.** The jars boot cleanly on a station of the same vendor
     distribution (OEM overlay or stock) and the same Niagara release as the production station — a matching test
     station, or a container/snap image of that release. Build, verify and schema-risk gates run against the build
     `niagara_home`; they cannot see a vendor/version mismatch (any static-init exception, not only a bad unit id), so a
     smoke on a different overlay or release does not satisfy this gate.
     `[ev: retro panccadia-commissioning-lessons Δ10]`
  2. **Full station backup before any `-rt` install.** Take a platform/station backup (a Backup `.dist`: the station
     folders, platform config and module refs, **no histories and no alarms** when made online, taken with Backup
     Station so it saves first — `types/distribution.md` § 12), not only the module
     jars that `ng-deploy.sh` copies; write where it is stored and the restore path into the deploy notes. A module-jar
     backup protects code, not the operator's persisted state. `[ev: retro station-backup-before-deploy Δ1]`
  3. **Revert build ready** (§4.c) and **every shipped jar archived under a VERSIONED file name outside `modules/`**
     (e.g. `deploy/<Module>-rt-<version>.jar`) with its sha256. The station never needs an old file name back, but the
     team must know exactly which bytes each version was, to rebuild a revert reproducibly and to match a crash to the
     bytes that caused it — the build emits the same jar file name for every version (the version lives only in
     `META-INF/module.xml`). `[ev: retro roll-forward-recovery Δ3]`
  4. **The deploy checklist names, explicitly:** (a) for every opt-in (default-off) feature in the release, the exact
     enabling slot and its CURRENT live value — otherwise a feature ships inert and nobody notices
     `[ev: retro comppan-auto-lock-indicator Δ5]`; (b) every `BComponent`-only flag lifecycle the change touches
     (restart gates, lockout and re-entrancy flags on adapter classes), BY NAME, as a station-smoke item — a
     `BComponent` cannot be instantiated in WSL JUnit, so these flags are proven only on a live station after the
     restart (§6.a), never left as "should be tested" in a feature doc's prose
     `[ev: retro panccadia-restart-seq-comp-lockout-hours Δ10]`.
  5. **Observed build→deploy handoff when the build and the deploy side are different checkouts** (e.g. a
     Linux-filesystem build clone and a Windows-side working tree the deploy machine reads): push the branch from the
     build clone to the deploy-side origin, switch the deploy-side tree to it (clean apart from known untracked
     archives), then re-verify `defaultModuleVersion` in each touched group and one new UI string there. What the deploy
     machine receives is then an observed fact, not an assumption. `[ev: retro comppan-auto-lock-indicator Δ7]`
- **Recovery from a bad deploy is ROLL-FORWARD, never a downgrade.** A version that crashes or degrades the station is
  replaced by a HIGHER `vendorVersion` — a fix, or the last-known-good source rebuilt under a new version (the §4.c
  revert build) — never by reinstalling the older version. Software Manager can only "Downgrade to <version>" when that
  older version is still in the local software database, and same-named jars erase it when the new jar is copied over
  the old one; an up/downgrade also forces a station stop + host reboot, so it saves nothing over a roll-forward. This
  supersedes the older "rollback = redeploy the previous jar + restart" wording of the 2026-09-03 slot-type-change retro
  (pointer recorded on its `retros/INDEX.md` row). `[ev: retro roll-forward-recovery Δ1]`
  `[ev: retro roll-forward-recovery Δ4]`
- **Remote access for a deploy or commissioning session has preconditions — check all before connecting:** explicit user
  authorization for the destination, the operation and the credential/session to use (availability of a tunnel or a
  session is not permission); the local port map of the tunnel written down (which local port reaches which remote
  service); the LOCAL station stopped when its ports collide with the tunnel's; no credentials, keys or session files
  copied into any repository. `[ev: retro kit-meta-hygiene-2026-10-01 Δ5]`
- **A CHANGED module needs Workbench and the station restarted; a brand-new one builds with Workbench open:** a module
  Workbench has not loaded yet is not locked, so its first build copies into `modules/` while Workbench runs; once
  loaded, the next version of it loads only after Workbench (and a station running it) restarts.
  `[ev: corpus B1417 §1417.3 n]` `[ev: retro course-coverage Δ11]`
- **A `-ux`-only change needs NO station restart — browser hard-reload only; `-rt`/`-wb` needs a restart:** the servlet
  serves `rc/` from the classloader per request, so a new `-ux` jar is picked up on reload, but Java classes need a
  restart. Batch rt changes; iterating UI in production is cheap. [ev: retro ux-only-deploy-no-station-restart · D1]
- **The production station may run on a DIFFERENT device (e.g. an ATLAS snap) at a different NRE than the build PC —
  verify what runs via LIVE slots (oBIX / Slot Sheet), not the PC's `modules/` jar:** identify the station's real
  `niagara_home` from its boot log first; a PC `modules/` jar is only what Workbench can push. Device-side deploy = push
  to the device (Software Manager / Provisioning) + restart the device's station.
  [ev: retro station-corre-en-atlas-snap-no-en-el-pc-de-deploy · D2]
- **After a panel redeploy, power-cycle the HMI (the WebView caches the old page) before suspecting code:** a "blank
  after redeploy" is usually stale WebView state — disconnect/reconnect the panel first.
  [ev: retro dashboardpan-detail-render-doors · D3]
- **Before running `niagara-tools/scripts/ng-deploy.sh`, `cd` to the gradle root** (where `gradlew` / `settings.gradle`
  live — e.g. a `<Group>/` directory such as `Dashboard/`): it runs gradlew from the CWD, not from `GRADLEW_PATH`'s dir.
  Its sibling `niagara-tools/scripts/install-skill.sh` installs the kit skill; both live in the `niagara-tools`
  repository's `scripts/`, not in this kit's `toolbelt/`. [ev: retro ng-deploy-type-count-and-cwd · B9]
  `[ev: retro kit-meta-hygiene-2026-10-01 Δ4]`
- **`ng-deploy.sh` builds against a mirror, like `build.sh`:** gradle's `:jar` step installs the built jars into
  `<NIAGARA_HOME>/modules` before any check runs, so a `NIAGARA_HOME` that names no directory or names a file
  `[ev: retro build-kit-bench-session Δ25]`, and one that is a real installation (a directory without
  `.niagara-mirror`), is exit **10** before the backup and before gradle unless `--install-into-home` is given on the
  command line. In a mirror, or with the opt-in, a build, check or copy that fails (and a SIGINT/SIGTERM before the
  copy) leaves `<NIAGARA_HOME>/modules` as it was before the build, with a NOTICE; a jar that could not be put back is
  an ERROR line naming it. When `STATION_MODULES_DIR` is `<NIAGARA_HOME>/modules` itself the deploy says so and the copy
  step only verifies what the build installed; `--no-deploy` there is exit **10** before gradle, since it would leave
  unchecked jars in the station's directory `[ev: retro build-kit-bench-session Δ23]`. Messages and exit codes:
  `scripts/ng-deploy.sh --help`; mechanics: `build-verify.md` § Station deploy. Pinned by
  `TestAHomeThatIsNotAMirrorIsRefusedBeforeGradleRuns`. `[ev: code go/internal/ngdeploy/home_test.go]`
  `[ev: retro build-kit-bench-session Δ1]`
- **`ng-deploy.sh`'s gate expects the signer `build.sh` expects:** the configured `niagaraSigningAlias` (for the deploy:
  `ORG_GRADLE_PROJECT_niagaraSigningAlias` in the env file, or `gradle.properties`), else the signer of the module's
  jars `STATION_MODULES_DIR` holds before the copy, else (those give none: unsigned, two signers or only `NIAGARA4`) of
  those that were in `<NIAGARA_HOME>/modules` before the build; a station jar whose signer cannot be told (an
  interrupted copy) does not decide: the home's jars give the signer, with a WARN
  `[ev: retro build-kit-bench-session Δ24]`; a jar signed with another key is exit **50**. With neither, the deploy is
  refused (exit **10**, before the build): record the signer (`expected_signer` in the module's build-state.v1
  envelope, or `niagaraSigningAlias`), or confirm a deploy with no signer to expect with `--accept-any-signer`,
  which then prints `WARN no niagaraSigningAlias is configured …` after the gate; the deploy only reads the record,
  it never writes it.
  `[ev: code go/internal/ngdeploy/gate.go]`
  `[ev: retro build-kit-bench-session Δ2]`
- **A second `ng-deploy.sh` run with no source change is not refused:** two builds of the same sources differ only in
  `buildMillis` and `buildHost` of the root element of `META-INF/module.xml`, the manifest digests and the signature
  files, and the version-bump precheck leaves exactly those out when the vendorVersion is the same
  (`version-bump ok (<jar>: vendorVersion still <v>, and the same content …)`). Any other difference under the same
  version is still exit **51** (bump `defaultModuleVersion`, §4.c), and a jar whose content cannot be read, or that
  declares more than 2 GiB of content (8 MiB for `MANIFEST.MF` or `module.xml`), is exit **52**.
  `[ev: code go/internal/ngdeploy/jarcontent.go]` `[ev: retro build-kit-bench-session Δ3]`
- **A module is installed into the installation of the Niagara version it was compiled for — `ng-deploy.sh` and
  `toolbelt/check-target-version.sh` refuse another one:** after the build and the version-bump precheck, `ng-deploy.sh`
  reads the version of the target (the `vendorVersion` of `baja.jar` in `STATION_MODULES_DIR`, e.g. `4.15.6.20`) and,
  for every jar of the mode, the version the jar was compiled against (the highest Tridium
  `<dependency vendorVersion="X.Y"/>` floor in its `META-INF/module.xml`, e.g. `4.14`); a different major or minor is
  exit **55** before the schema-risk precheck, the gate and the copy:
  `target-version precheck: <jar> was compiled against Niagara 4.14 but the target installation <dir> is Niagara 4.15.6.20; nothing was copied: build it against an installation of 4.15 (mirror-niagara-home.sh), or deploy into one of 4.14`.
  A jar that records no Tridium floor, or a `baja.jar` that cannot be read, is exit 55 too (never a pass); a
  `STATION_MODULES_DIR` with no `baja.jar` is not an installation's modules directory, so one NOTICE says the version is
  not checked; `--no-deploy` and a station directory that is `<NIAGARA_HOME>/modules` are not checked. The deploy has no
  flag that skips it: build against the installation that matches the target. A copy made by hand (the `build/libs` jar
  into an installation's `modules/`) runs the same check first: `toolbelt/check-target-version.sh <jar> <niagara_home>`
  prints one PASS or FAIL row with both versions (exit 0 / 1; exit 2 when a version cannot be read). Pinned by
  `TestADeployIntoAnInstallationOfAnotherNiagaraVersionIsRefusedBeforeTheCopy` and
  `TestMainFailsOnAnInstallationOfAnotherNiagaraVersionAndSaysBoth`; how each side records its version:
  `types/platform.md` § 4. `[ev: code go/internal/ngdeploy/target.go]`
  `[ev: code go/internal/niagaraversion/version.go]` `[ev: retro deploy-target-version Δ1]`
- **A mirror build installs nothing in the installation the mirror was made from — the last line says so:** a passing
  `build.sh` against a mirror ends with
  `==> mirror: <mirror> was made from <installation> (Niagara <version>); the jars built this run were NOT installed in <installation>/modules — to install them, stop the station and close Workbench of that installation, then run: <toolbelt>/check-target-version.sh <jar> <installation> && cp <jars> <installation>/modules/`.
  The installation is the `source=` line of the mirror's `.niagara-mirror` marker and its version that of its `baja.jar`
  (`unknown` when unreadable). Pick the installation whose version is the one the module was compiled against (the line
  names it), stop its station and Workbench, run the printed command; the copy of a deploy that goes through
  `ng-deploy.sh` is the other route (it also backs up and verifies). Nothing is printed for a real `niagara_home`, a
  marker with no source, or a build that did not pass. `[ev: code go/internal/buildmodule/mirror_source.go]`
  `[ev: retro deploy-target-version Δ2]`
- **A mirror build cannot be installed — the warning comes first:** `build.sh` runs a mirror build with `user.home`
  isolated to `<mirror>/.mirror-user-home`, so the signing plugin never sees your `~/.tridium` profile and signs with a
  throwaway key it creates there. Every mirror build therefore opens (before gradle) with
  `build.sh: WARN — mirror build: the jar is signed with the throwaway key of the mirror user home (…), not your signing profile, so it cannot be installed on a station.`
  and names the route that works: the same gradle tasks (clean, slotomatic, jar, Java 8 toolchain) with
  `-Pniagara_home=<mirror>` under your real `HOME`, which signs with your profile. A mirror build proves the module
  compiles; it is not the jar to deploy. `build.sh --sign-with-user-profile <module-root> <MOD> <mirror>` runs that
  route: the same gradle tasks under your real `HOME` with no `user.home` isolation, so the plugin signs with your
  own profile; it prints `==> signing with your own profile…` instead of the isolation line and the throwaway-key
  WARN, then the verify gate and report-module run as in any build (`--expected-signer` still applies; with no
  profile the plugin signs with its default key, which only an expected signer catches). Do not re-sign by hand
  with jarsigner. It cannot be combined with `--compile-only` (exit 2).
  `[ev: code go/internal/buildmodule/signing_mirror.go]` `[ev: code go/internal/buildmodule/mirror.go]`
  `[ev: retro client-e-dashboard-live-check Δ28]`
- **A plugin pin the niagara_home does not ship is replaced, or refused naming both sides:** each install ships ONE
  niagara-module plugin, and the module's own pin (`gradle.properties`, else the `settings.gradle.kts` default) may name
  another. Without `--plugin-version`, when the pin is not under `<niagara_home>/etc/m2/repository`, `build.sh` (before
  preflight, whose `plugin-pin` check would fail it) uses the one plugin version the home ships and says so
  (`build.sh: NOTICE — niagaraPluginVersion=<pin> is not under <home>/etc/m2/repository; using <shipped>, …`); that
  version is what preflight and gradle get. With several shipped versions, or none, it is exit 10 naming the pin and
  the versions found: pass `--plugin-version` or point `niagara_home` at the installation the module is pinned for.
  An explicit `--plugin-version`, a module with no pin and a pin the home ships are left as they are.
  `[ev: code go/internal/buildmodule/plugin_mirror.go]` `[ev: retro client-e-dashboard-live-check Δ29]`
- **One deploy at a time per modules directory — the run lock:** a run holds `.ng-deploy.lock` in
  `<NIAGARA_HOME>/modules`, then in `STATION_MODULES_DIR` when that is another directory and the run deploys, from
  before it looks at either until it has ended, however it ends (success, failure, SIGINT, SIGTERM). The file says
  `pid`, `host` and `started`. A second run is refused with exit **10**
  (`another ng-deploy run holds <file> (pid … on host …, started …, … ago)`): without the lock two runs on one home each
  put back or remove the jars the other moved, and the previous module is lost. **A lock is never removed for the run
  that made it:** after a run was killed (SIGKILL, power loss) its lock stays and every deploy refuses; check that no
  process with that pid runs on that host (`ps -p <pid>`), delete the file, deploy again (a `.ng-deploy-old` file the
  killed run left is refused next, with its own way out). The move aside itself never replaces a file already aside
  (`moveAside`), and when a deploy stops, a jar the home did not have is removed only when it is the jar this run built.
  Code: `lock`, `unlock`; pinned by `TestASecondRunOnTheSameHomeIsRefusedAndTheJarsOfTheFirstSurvive`,
  `TestTheLocksNameTheRunAndAreGoneWhenItEnds` and `TestALockAKilledRunLeftIsRefusedAndLeftAlone`.
  `[ev: code go/internal/ngdeploy/lock.go]` `[ev: retro build-kit-bench-session Δ22]`
  `[ev: retro go-ng-deploy-port Δ13]`
- **`ng-deploy.sh` does not look at whether a station is running, and stops or starts none:** it replaces jars in a
  directory. A deploy that went through (exit 0) ends with what to do next, after the restart or hard-reload line:
  `done:` (the jars copied and their directory), `signer:` (who signed each jar; the gate checks who signed, the station
  decides whether it trusts that signer when it loads the module), `next:` twice in modes A and C (restart the station;
  the `toolbelt/triage-console.sh` command to run on its console after the restart, § 6.a step 2), and `undo:` (how to
  remove the module again). A run that deployed nothing, and one that could not record its commit (exit 41), print none
  of them. The lines are one table, `nextSteps`. `[ev: code go/internal/ngdeploy/nextsteps.go]`
  `[ev: retro build-kit-bench-session Δ13]`
- **First deploy of a NEW module — the short path:** (1) mirror the installation and point the deploy at the mirror:
  `toolbelt/mirror-niagara-home.sh <niagara_home> <mirror_dir>`, `NIAGARA_HOME=<mirror_dir>`; (2) write `.env.local` at
  the gradle root (`scripts/ng-deploy.sh --help` lists the variables): `EXPECTED_RT_TYPES` / `EXPECTED_UX_TYPES` are the
  real type counts, and the signing alias goes in `gradle.properties` or as `ORG_GRADLE_PROJECT_niagaraSigningAlias`;
  (3) the gradle root is a git work tree with at least one commit, because the deploy records `HEAD` in
  `.last-deploy-sha` (or set `SLOTOMATIC_DETECTION=off`, which makes the record optional); (4) from the gradle root run
  `scripts/ng-deploy.sh --mode <A|C> --first-deploy` (`--first-deploy`: no deployed baseline for the schema-risk
  precheck; the backup step prints `nothing to archive`); (5) read the closing lines, restart the station, then § 6.a.
  Land the module's `build-state.v1` envelope in `BUILD-STATE.src.md` with the first deploy and push it:
  `new-retro.sh` refuses a module with no envelope on `origin/main` (`no build-state.v1 section for module ...`),
  so the module cannot get a retro, and an envelope left on an unpushed branch is lost. `[ev: issue #986]`
  The pre-deploy gates above still apply to a production station. `[ev: code go/internal/ngdeploy/usage.txt]`
  `[ev: retro build-kit-bench-session Δ13]` `[ev: retro client-e-dashboard-live-check Δ11]`
- **Removing a module again:** first take its components out of the station and save it (a station whose `.bog` still
  holds types of a module that is gone reports them at load, `[sys.registry] Missing class`, § 6.a step 2); stop the
  station; delete the module's jars from its `modules/` directory (the `undo:` line of the deploy names them); start the
  station. This removes a module that was new. For a module that replaced an older version, the `_backups/` archive
  restores the previous jars only while the station has not loaded the new version; after that, recovery is roll-forward
  (above). `[ev: code go/internal/ngdeploy/nextsteps.go]` `[ev: retro build-kit-bench-session Δ13]`
- **`ng-deploy.sh` backs up LIGHTWEIGHT by default (only this module's own `-rt/-ux/-wb` jars) and purges to keep-N
  (default 3, `--keep N`) only after a deploy that succeeded:** the old default tarred the WHOLE modules dir
  (~240 MB/deploy) and never purged (8 deploys →
  ~1.9 GB). `--no-backup` skips it (prints a git-rollback WARN; the script does not gate it — on a live station use it
  only when the pre-deploy full station backup above exists `[ev: retro station-backup-before-deploy Δ1]`),
  `--full-backup` / `FULL_BACKUP=1` restores the whole-dir backup (through a linked modules folder, the files behind
  the link; never the lock file). A refused, failed or `--no-deploy` run removes no backup, what the station refuses is
  refused before one is written, the archive is `<name>.part` until complete, and a backup that cannot be purged is a
  WARN with exit 0.
  [ev: retro ng-deploy-backup-liviano-y-autopurga · B10] (as of niagara-tools 0.12.0) The archives are
  `_backups/<MODULE_NAME>-pre-<YYYYMMDD-HHMMSS>.tar.gz` in the module root (the directory of `GRADLEW_PATH`, absolute in
  every line that names one, never the directory the deploy is run from); the step names an
  archive only when it writes one (a module with no jar in the station gets
  `backup: no existing <MODULE_NAME>-{rt,ux,wb}.jar in <dir>; nothing to archive` and no `_backups/`). Restore, station
  stopped: `tar -xzf _backups/<archive> -C "$STATION_MODULES_DIR"` (lightweight) or
  `-C "$STATION_MODULES_DIR" --strip-components=1` (`--full-backup`). Extracting deletes nothing: then delete the
  jars the station did not hold before the deploy (`backup record: <dir> did not hold <jars> ...`). Once the station
  has loaded the new version, recover by
  roll-forward (above), not by this restore. A restore of the jars also puts the records back: right after `backup ok`
  the step prints what `.last-deploy-sha` and the `--target` line of `.deploy-targets` held before the deploy
  (`backup record: ...`), and a rollback writes that commit back and replaces that one line (there is no `--restore`:
  the archive holds jars only; `ng-deploy.sh --help` § Backups has the steps). A repeat of a deploy whose jars the
  station already holds byte for byte writes no backup (`backup skipped: ...`), so it cannot purge the pre-change one.
  Pinned by `TestBackupOfAModuleNeverDeployedArchivesNothing`, `TestABackupSaysWhatTheRecordsHeldBeforeTheDeploy` and
  `TestBackupIsSkippedWhenTheStationHoldsTheBuiltBytes`.
  `[ev: code go/internal/ngdeploy/backup.go]` `[ev: retro build-kit-bench-session Δ12]`
- **`ng-deploy.sh`'s `verify_jar` counts `<type ` (WITH a space), so the `<types>` wrapper is NOT counted →
  `EXPECTED_*_TYPES` = the real type count, same as `verify-module.sh`, no `+1`:** real counts are ModuleA-rt 6,
  ModuleB-rt 2, ModuleB-ux 1. [ev: retro ng-deploy-type-count-and-cwd · B8] (fixed in niagara-tools 0.12.0;
  before, it counted `<type` and you had to set real-types + 1)

- **Before and after a live-station deploy — snapshot the audit surface first:**
  `toolbelt/station-snapshot.sh <station-dir> <out-dir>` copies `config.bog` + `console*.txt` into `<out-dir>`, records
  history/alarm db pointers (paths + sizes, never the db files), and writes `manifest.json` with sha256 per file; source
  dir is never opened for write; exit 0 ok / 1 copy failure / 3 usage. Keep the pre-deploy snapshot as a baseline for
  `schema-risk.sh` and `bog-audit.sh` after the deploy. [ev: retro campaign8-station-snapshot]
- **After a reload (rt or full station restart), triage the console before closing the session:**
  `toolbelt/triage-console.sh --package com.vendor <station-dir>/console*.txt` surfaces own-module exceptions and
  load-time failures that the framework swallows silently (three attribution channels: own frame, own logger tag,
  [sys]/[sys.xml] load-fail shape). exit 1 = rows found; investigate before calling the deploy clean.
  [ev: retro campaign8-triage-console]
- **Audit the station bog for ghost slots, dangling links, orphan handles, proxy-link safety, and station-logic
  wiring:** `toolbelt/bog-audit.sh <config.bog|file.xml> --module <MOD> [--source-dir <src-dir>] [--strict]`
  (CHECK1-CHECK20; exit 1 = any FAIL). Runs from the bog alone for CHECK1/8/9/10/11/12/13/14/15/16/17/18/19/20; add
  `--source-dir` for the source-coupled checks (CHECK2-7), pointed at ONE checkout's module sources: over a client
  folder every `B<Class>.java` copy (live, stale, salvage) merges into one class, last write wins
  `[ev: retro go-bog-audit Δ6]`. Proxy-link-safety (CHECK11) fires when an own-module output is linked to a
  BooleanWritable/NumericWritable with no explicit fallback — the writable holds last state on station stop/reload,
  masking the fault. Station-logic checks (CHECK13-19): relay-double-source, own-output-unlinked,
  sensor-crossed-by-name, hasDefrost<->DefrostController sibling, roomN-index-mismatch, tile-number consistency,
  link-direction. Numeric-to-boolean-direct (CHECK20): a multi-state/enum slot (name contains Mode/Command/Cmd) linked
  directly into a boolean gate (BOrLogic/BAndLogic/BNotLogic) with no Equal(x,N) intermediate — the `!=0`-as-true
  coercion silently merges HAND and OFF states; add an `Equal(slot, value)` block between the numeric source and the
  gate. [ev: retro campaign8-bog-audit] [ev: retro campaign8-station-logic]
  [ev: retro control-model-limits-live-commissioning Δ4]

### 6.a Post-deploy verification (after hot module reload or station restart)

Ordered steps — run within ≤5 min of a hot module reload (Out-of-date: Module changed). `[ev: corpus B811]`

0. `scripts/ng-deploy.sh` ends a deploy that went through with `done:` / `signer:` / `next:` / `undo:` lines (§ 6): it
   has not restarted anything and did not look at whether a station is running; the restart is the operator's, and the
   steps below follow it. `[ev: retro build-kit-bench-session Δ13]`
1. `toolbelt/station-snapshot.sh <station-dir> <out-dir>` — snapshot the station before the deploy; keep `<out-dir>` as
   the deploy baseline (`schema-risk.sh <out-dir> <post-deploy-snapshot>` compares before vs. after).
   `[ev: corpus B811]`
2. `toolbelt/triage-console.sh --package <com.vendor> <station-dir>/console*.txt` — scan for own-module load failures
   ("Cannot load station", "Missing frozen property", "ClassCastException", "Missing class for \"<own-prefix>:\""); exit
   1 = rows found, investigate before calling the deploy clean. `[ev: corpus B800]`
3. `toolbelt/bog-audit.sh <config.bog|file.xml> --module <MOD>` — ghost slots, dangling links, orphan handles,
   proxy-link safety (CHECK11); exit 1 = any FAIL. `[ev: corpus B795]`
4. `toolbelt/report-module.sh <module-root> --console-dir <console-dir>` — aggregated punch-list; exit 1 = FAILs block
   hand-off. `[ev: retro campaign7-report-module]`
5. `toolbelt/verify-live.sh --module <MOD> --station <NAME>=<https URL> --jar <built jar>... [--spec <spec.json>]
   [--module-root <module-root>]`, after the restart — the read-only live check, through mcp-n4 (`n4call`; the server
   starts without `--allow-writes` and only read tools are called): connect; each part of the jars' `module.xml` that a
   station loads (`-rt`, `-ux`; never `-wb`) is listed with the deployed version (a station that did not restart still
   lists the old one); every `<type>` of it has a page in the type registry; every component of the spec exists with its
   slots (and type, when given); no severe log record of the module's categories in the last `--log-window` (30m; a log
   that cannot be read is a SKIP). It writes the receipt `live_verify: <UTC ts> <station> ok|fail <summary>` into the
   module's own `BUILD-STATE.md` envelope (replacing the last one, changing no other byte; a record with no envelope of
   the module is a WARN and no write), so a later session reads "is it running" from the record. Credentials are
   `MCP_N4_USER` / `MCP_N4_PASSWORD` in the environment (`--credential-env PREFIX`), never an argument and never printed;
   `--insecure-tls` needs `--allow-insecure-tls-credentials <NAME>` too. Exit: 0 every check passed · 1 a check failed ·
   2 usage or an unreadable spec / module.xml / jar · 3 no station, no credentials, or no n4call / mcp-n4 · 4 the station
   could not be reached or refused the session (no receipt). The same codes are in `EXIT-CODES.md` (`n4kit verify`).
   `scripts/ng-deploy.sh --verify-live <NAME>=<URL>` runs it as the last step of a deploy that went through (exit 56 when
   it does not pass, after the closing lines; mode A, C or D reports FAIL until the station restarted: run it again
   then); without the flag a deploy is unchanged. `[ev: issue #1573]`
- The proxy-link safety row (CHECK11) must be clean before operator hand-off. `[ev: corpus B810]`
- **Attribute before fixing:** for any RECURRING console or field fault, record a verdict — own module / site device /
  platform / unknown — with its evidence (console rows, oBIX reads, device addresses) BEFORE changing code. An unknown
  cause stays `unknown` until evidence moves it; a site-device or platform fault is never "fixed" with a module change.
  `triage-console.sh --site` separates the repeating NON-own shapes (device offline, duplicate device id, comm timeout,
  history flood) into a `SITE` list with counts and first/last seen, so a known site fault is recorded once instead of
  being re-diagnosed every session; `SITE` rows never change the exit code.
  `[ev: retro site-fault-triage-and-incident-journal Δ2]` `[ev: retro site-fault-triage-and-incident-journal Δ1]`
- **Scenario-based live check per behavior decision:** for each row of the feature doc's behavior-decisions table, name
  the live scenario that exercises it (e.g. "nightly defrost window: zones with every valve closed do not call the
  plant") and read it read-only over oBIX WHEN that scenario occurs — an arbitrary-time read after the deploy does not
  exercise a window-specific behavior. Record the scenario, the read time and the observed values in the feature doc.
  `[ev: retro behavior-decisions-ask-dont-assume Δ5]`

## 6.b Commissioning-verify requirement (modules needing station rewiring) `[ev: retro live-commissioning-verification-gaps Δ7]`

The kit verify gate (§5) is **code-level and blind to live commissioning.** It confirms: bytecode 52, signed jars, types
resolve, lint rules pass, pure JUnit green. It does NOT verify: facade↔rt link wiring, config values, per-instance
control/status parity, or whether the station actually controls the plant correctly.

**A module that requires station rewiring is NOT "done" until a commissioning-verify pass confirms the following:**
1. Every facade display slot is linked from its DECLARED control point — not merely from some valid source:
   `toolbelt/obix-link-audit.sh --map docs/wiring-map.md --obix <base> --component <facade-path>` (read-only GET;
   credentials from `OBIX_USER`/`OBIX_PASS`; `--xml <saved-response>` offline) diffs the wiring map's source column
   (slot and, when the map names one, the source component instance) against the component's live links → one
   `MATCH`/`MISMATCH`/`MISSING`/`SKIP` row per slot, exit 1 on any MISMATCH/MISSING. A link from a wrong-but-valid
   source (a status slot fed by a raw relay command instead of the proven running flag) is structurally fine, so
   `bog-audit.sh` CHECK7/9/11 cannot see it. `--table 1` audits the facade → control rows against the control component.
   `[ev: retro panccadia-commissioning-lessons Δ4]`
2. Every facade config/setpoint slot is linked TO the corresponding control slot (not to a display slot or a link-target
   side).
3. Config values make physical sense: `interval > duration`, setpoint ≠ 0 on a cooling unit, `hasDefrost=true` AND
   `airDefrost=true` on an air-defrost unit, `duration` above a floor (e.g. ≥ 60 s).
4. Per-instance control/config surfaces have matching per-instance status slots (N configs → N status slots, not 1
   scalar).
5. After a hot reload: `triage-console.sh` clean + `bog-audit.sh` CHECK11 clean.
6. **Persisted operator state survives the first restart:** HOA modes, setpoints, run hours and any new
   backup/persistence slot are SEEDED from the live values (or saved) BEFORE the first restart after the feature ships,
   and re-read after it. A brand-new backup starts empty on its first boot by construction — the first restart after a
   new hours backup reset a wear counter to ~0 — so either seed it or record the one-time reset as accepted in the
   feature doc. Mechanism: `types/logic.md` § Restart & persistence. `[ev: retro panccadia-commissioning-lessons Δ5]`
   `[ev: retro station-backup-before-deploy Δ3]`
   A dashboard write is operator state too: `lint-dashboard-write-save` (run on the module root) FAILs a `-ux` part that
   writes with the request Context while nothing in the module requests a station save and its
   `<module-root>/MODULE-MAP.md` declares no `persistence:` line; pattern: `types/dashboard.md` § Write path.
   `[ev: retro lint-dashboard-write-save Δ1]`
7. **Alarm routing is proven end-to-end:** every alarm source has an alarm class and at least one recipient, and a test
   alarm per class reaches the console and is acknowledged there. Which faults are console alarms and which are flags:
   `types/logic.md` § Flag vs console alarm. `[ev: retro alarm-console-design Δ2]`
   Size the store at the same time: the file alarm DB keeps 500 records by default and overwrites the oldest
   (4.15.6.20 guide `Alarms/Alarm-FileAlarmDbConfig-92D9119A.txt:10` "1–250,000 records (defaults to 500)"); every
   module history ext is enabled, named by
   script and sized (`types/logic-authoring.md` § Logging a point to history).
   `[ev: retro devguide415-r2-control-alarms-schedules Δ4]`
8. **Consumer impact notified:** every point whose MEANING changed (proof threshold, predicate, mode semantics, default,
   reset by a first boot — see `METHODOLOGY.md` § Schema / upgrade safety, Consumer impact) was notified to its
   downstream consumers (web viewers, oBIX/cloud readers, other stations), with the date it takes effect.
   `schema-risk.sh` SAFE proves decode survival, not semantic stability.
   `[ev: retro panccadia-commissioning-lessons Δ8]`
9. **Values owed by the field — a table that stays open until filled:** every slot shipped at a "disabled / no value
   yet" default because the field has not supplied the real value (a nameplate current limit, a low-pressure cutout)
   gets a row in `docs/values-owed.md` (`| Slot | Owed by | Unit | Safe default | Status |`; Status `owed` until
   `filled <date>`/`provided`). `commissioning-verify.sh` prints a `MANUAL values-owed` row per still-owed slot, so the
   debt cannot age out when the feature doc is archived. Where the client keeps a version ledger, its `Open items`
   appendix aggregates these rows across features (together with pending manual links and open behavior assumptions) —
   cross-reference the module table, do not restate it. `[ev: retro panccadia-commissioning-lessons Δ11]`
   `[ev: retro panccadia-version-defect-ledger Δ4]`
10. **One operator change, one station save:** make ONE operator config write (from the dashboard, then one from
    Workbench) and read the station log for the debounce window plus the save time. It must show exactly one
    `Saved .../config.bog`. Two is a FAIL of this live check: a second module requested its own save for the same
    change. None is a FAIL too: the write is not on disk and a crash loses it. A green build and a working feature
    do not show a duplicated write; only the station log does. Before the deploy, read the `station-save` row of
    `toolbelt/verify-module.sh --src <module-dir>` for every module the station carries: it names each class that
    calls `Sys.getStation().save()` at file:line. None or one in a module is a PASS row and two or more a WARN
    row; the row is reported and is never a FAIL, with or without `--strict`, so an existing module keeps
    building. Two modules on one station with one requester each are still two requesters unless both use the
    reference scheduler, whose ticket skips when a save started after the change. Rule and reference:
    `types/logic.md` § Restart & persistence. `[ev: retro double-station-save Δ3]`
11. **A dashboard API live check has a fixed shape and always cleans up:** (a) put the station in a known start
    state through the kit and record it (`n4_read_slots`, `n4_list_links` of every slot the check touches); (b) run
    the checks; (c) remove every temporary link in a `finally` block, since a crash left a link behind until a
    manual `n4_rollback`; (d) read the same state again and compare it with (a). Every such suite also fires two
    writes at one equipment at once: exactly one gets 423 busy (the per-Ord lock, `types/dashboard.md` DWS1 gate 4)
    and the partner invariant (low < high) holds after both. A timing claim (a pulse release) is measured at the
    dashboard's own points snapshot with a timestamp per request, at most 4 Hz and ONE observer: a 10 Hz probe
    with two observers itself caused 3 s API stalls (`types/dashboard.md` § Write path; `types/logic-authoring.md`
    § Watchdogs and timers). `toolbelt/live-write-check.sh --spec <spec.json>` runs this shape from a spec file
    (fixture points, links, checks, races). By default it prints the fixture plan and touches nothing;
    `--run --station NAME=URL --i-own-this-station NAME --env-file FILE` makes the fixture through mcp-n4
    (`go/bin/n4call`), runs the checks, rolls the fixture back in a trap (on failure and interruption too, newest
    batch first) and fails unless the end state equals the start state. `go/bin/mcp-n4` and `go/bin/n4call` are made
    current by `go_tool_bin` on every run, the dry run included (a build that fails is only a note there, exit 3 in a
    real run), unless `--mcp-n4` / `--n4call` name one. It has not yet run against a live station.
    `[ev: issue #986]` `[ev: issue #1366]` `[ev: issue #1368]` `[ev: retro client-e-dashboard-live-check Δ13]`

**The kit — not the operator — owns the watchdog role.** Run
`toolbelt/commissioning-verify.sh <module-root> [--bog <config.bog>] [--module <MOD>] [--values-owed <file>] [--wiring-map <file>] [--strict]`
to close this gap: it orchestrates the Wave 3 lints (lint-config-sanity.sh CS1-CS4, lint-status-parity.sh,
lint-recovery-path.sh, lint-link-target-flags.sh with the wiring map — default `<module-root>/docs/wiring-map.md` — so
its Table 2 link-in targets are checked `[ev: retro panccadia-commissioning-lessons Δ1]`) over every `-rt/src` dir and
folds bog-audit.sh CHECK11 (proxy-link-safety) + CHECK13-19 (station-logic) + CHECK20 (numeric-to-bool-direct) into a
single §6.b punch-list. Rows: `STATUS  commissioning  <check>  <detail>`; exit 0 clean / 1 any FAIL / 3 usage or
environment. Without `--bog`, the station checks emit SKIP rows with a note that a live config.bog is required. The
script is the thin wrapper over `go/cmd/commissioning-verify` (bog-audit runs in process) and its verdicts fail closed:
a bog-audit exit 3 is a SKIP row that names an unreadable or malformed bog or no component of the module, never a
missing interpreter `[ev: retro go-commissioning-verify Δ1]`; the station fold relays a fixed status set, FAIL, WARN and
PASS, for every folded check, so the WARN-only CHECK15 sensor-crossed and CHECK19 link-direction rows reach the
punch-list (a fold that lists statuses per check drops whatever status a check later starts emitting)
`[ev: retro go-commissioning-verify Δ2]`; an orchestrated lint that exits non-zero with no row (126, 127, a crash) is a
FAIL, never a PASS `[ev: retro go-commissioning-verify Δ3]`; and a values-owed table that exists but cannot be read is
exit 3 before any row `[ev: retro go-commissioning-verify Δ4]`. A `MANUAL` footer lists the steps this tool cannot
statically verify (hot-reload console, plant control, per-instance runtime values, persisted state across the first
restart, alarm routing, consumer impact, the `obix-link-audit.sh` link-source audit); the values-owed table (default
`<module-root>/docs/values-owed.md`) adds one `MANUAL` row per owed slot, or one asking for the table when none exists.
Run `toolbelt/generate-wiring-map.sh <facade-src-dir>` first to scaffold `docs/wiring-map.md`.
`[ev: retro commissioning-verify Δ1]` Usage and exit contracts of the lints it orchestrates are rows of the generated
lint index (`toolbelt/kit-state.sh lint-index`); a lint added to `commissioning-verify.sh` is documented by its own
header, not by extending this paragraph. `[ev: retro kit-meta-hygiene-2026-10-01 Δ3]`

## 6.c Spyder Full Download — field runbook `[ev: retro mcpn4-spyder-commissioning Δ1]`

A Honeywell Spyder download can fail without a word in the station: the Workbench job says `Failed`
only in Window > Side Bars > Jobs, and the first Full Download of a Spyder commonly fails and leaves it
disabled. A Spyder is not done until its state is read back:

1. Full Download, then open the `Spyder Download` job in the Jobs side bar: `Success`, or read its step log.
2. On a failure: set `Enabled=true`, Ping, and download again.
3. Read back with `n4_commissioning_report(scope=<the BACnet network>, sections=["spyder"],
   spyder_spec={...})`: `disabled`, `device_status` (want `deviceStatus=1`), `compile_status` (want
   `compileStatusFlag=0`) and `error_status` (want `sErrorStatus` empty) must be empty, and
   `io_mismatch` must be empty against the job's IO table (`spyder_spec`: per Spyder and point, the
   sensor type, input/output range and terminal). `ModifiedFlag` and `nvModifiedFlag` stay set after a
   good download and say nothing about it.
4. A check `not_checked` (a station without the Spyder modules, an IOComp query the station refuses) is
   work left: verify that Spyder's IOComp by hand and say so in the job notes.
5. Over mcp-n4 (`n4_invoke_action` `compile` / `spyderDownload`) a job that fails is a `mismatch` and its read-back says
   why: the job `log`, `log_error` (the station's own error when the log itself could not be read, which is how a broken
   compile lost its message live), `device_state` (the Spyder's `deviceStatus`, `compileStatusFlag`, `sErrorStatus`) and
   a hint naming the known cause, a renamed `BacnetNIFolder` slot (rename the BACnet `objectName`, never the slot).
   `[ev: retro mcpn4-spyder-commissioning-over-box Δ3]` `[ev: code go/internal/mcpn4/writeops/spyder_download.go]`
6. A Spyder's `ControlProgram` unloads on its own; a write whose path is below it then fails with only the path as the
   station's error, and mcp-n4 names that cause in the error (load the program again, then repeat the call).
   `[ev: code go/internal/mcpn4/plan/observe.go]`

## 6.d Health delta — a reading of the lab station before and after installing N instances `[ev: issue #1206]`

A module that doubles the engine scan time or leaks threads passes every gate in § 5, so a module's own cost is read
once, on the lab station, before the hand-off. The step compares the station with itself: no threshold exists for these
figures `[ev: corpus B1474 §1474.7]`, so the author judges the difference and writes the judgment down. Lab station
only; never a production station.

1. Before the first install, with the lab station idle, take the BEFORE reading (the list below) and write it in the
   feature document's `## Health delta` table (`templates/feature-doc/feature-doc.md`), row `before`.
2. Install N instances of the module on the lab station (N is the count the site will run; one instance proves
   nothing about a count) and let it run through at least one full `interval` cycle of each instance.
3. Take the AFTER reading the same way, at the same idle state, and write row `after`. Record N, the station's name
   and both reading times in the same section.
4. Optional, for a module that writes control points: `n4_behavior_snapshot` before step 2 and
   `n4_behavior_diff` (omit `after` to read the live station) after it; a changed point outside the module is a
   regression to explain.

| Reading | Read from | Where in the reply |
|---|---|---|
| engine scan average | `n4_station_health` with `engine=true` | `engine.scan.average_ms` (and `last10_average_ms`) |
| engine scan peak | same | `engine.scan.peak` (`ms`, `at`) |
| interscan peak | same | `engine.scan.peak_interscan` (`ms`, `at`) |
| action-queue peak | same | `engine.queues.actions.peak` |
| top engine hogs (to see this module's components) | same, with `top` (1 to 100, default 10) | `engine.hogs.items`: cumulative since the last reset or start, not a rate |
| heap low point | `n4_station_health` with `platform=true` for the heap in use now | `platform.heap.used_kb`: a reading of now, not the low point; write the low point only if you read it, else `not read` |
| thread count | same | `platform.threads.current` (and `peak`, `total_started`) |

- `engine=true` reads two spy pages and needs a super user: a user who is not one gets `engine` null with an
  `engine_note`, and the engine cells read `not read`, never 0.
- The heap low point is the lowest heap in use after a garbage collection. `spy:/util/gc` forces a collection, so it is
  never opened on a station that is running, by hand or by a tool. A heap in use that is not a low point is written as
  such.
- A figure the station did not answer is `not read` in its cell, never a guess `[INFER]`.
- **Stop:** the hand-off stops on a regression the author cannot explain: a scan average or interscan peak that rose
  with the instance count more than the module's work accounts for, an action-queue peak that grew, or a thread count
  that rose by more than the threads the module starts (named; `types/actions.md` § 2 for an executor thread).
  An explained rise is written next to the table with its cause. There is no pass/fail number.
- The module's own view of its cost is the three READONLY | TRANSIENT slots the `logic` scaffold ships
  (`lastCycleMs`, `maxCycleMs`, `cycleCount`; `types/observability.md` § 5), readable by an operator without a super
  user: add them to the AFTER reading.
- No tool reads the two readings yet (the step is UNCHECKED in the skill's table `Steps no tool checks`): the reviewer
  reads the feature document's `## Health delta`.

## 7. Retro + close (HARD close gate — not optional)
- **Lead merge/settle order:** merge ff-only → verify `git log -1` equals the blessed tip → THEN settle the ledger; a
  ledger settle on a reported-but-unverified merge records the wrong evidence revision. For parallel workers: rebase
  onto the new main tip before the QA ping so the blessed tip is the one that merges, not the pre-rebase base.
  `[ev: retro campaign8-close-process-meta-lessons]`
- **Every run ends by writing its retro** — run `toolbelt/new-retro.sh <module|kit> <slug>` and fill the stub (§1); a
  defect in a KIT CHECK or DOCTRINE additionally opens `toolbelt/kit-ticket.sh "<one line>"`. The retro is a
  PRECONDITION for "done", not an at-STOP afterthought — `toolbelt/sweep-build-state.sh --age` at orient (BUILD-LOOP
  §0.a) surfaces the accrued retro debt so it cannot be skipped across a continuous chain.
  [ev: retro campaign8-retro-loop]
- **Assumption register at close:** every behavior still decided without an explicit user answer (deferred by the
  user, or discovered late) is listed in the feature doc under `## Assumptions still open` and repeated in the close
  message as "Assumptions I made — confirm or change". An empty register is stated explicitly ("none"), never
  omitted. `[ev: retro behavior-decisions-ask-dont-assume Δ4]`
- **Version ledger (client):** a feature doc does not close until it has appended its version row(s) — module, version,
  date, status, what changed, and any defect with its root cause, class and prevention — to the client's
  `odd/VERSION-LEDGER.md` (scaffold `templates/VERSION-LEDGER.md`; `toolbelt/scaffold-module.sh` emits it for every
  type), written at the build/deploy hand-off together with the module's deployed-baseline fields in
  `BUILD-STATE.src.md`, never reconstructed later from `git log`; `toolbelt/ledger-check.sh odd/VERSION-LEDGER.md`
  checks the rows against the template (status vocabulary, dates, declared classes, a defect with its class) and must
  exit 0 before the close. `[ev: retro panccadia-version-defect-ledger Δ1]`
  Set the row's `Niagara` cell to the build's `niagara_home` version (e.g. `4.14.0.162`; `—` if unknown);
  `preflight.sh` WARNs `ledger-niagara` when the latest row names another version than the current `niagara_home`.
- **Repeated root-cause class = escalation:** when the ledger already holds a live hit of the class this session hit
  again on the same client, and that class's prevention delta has not shipped, the delta is PRIORITIZED — apply it in
  the current work or open it as the next work unit, ahead of its normal promotion queue; re-citing it as evidence is
  not enough. `[ev: retro panccadia-version-defect-ledger Δ3]`
- **Operator manual in lockstep:** any operator-visible label, default, unit or behavior change updates the operator
  manual — its source and its rendered PDF — in the SAME commit, and the commit trailer or the retro states
  `manual: updated` or `manual: n/a (no operator-visible change)`. Before closing, run
  `toolbelt/lint-manual-labels.sh <manual.html|md> <ui-dir>...` (advisory: every quoted UI label of the manual must
  exist in the UI source; WARN-only, `--strict` promotes) and read each WARN. `[ev: retro operator-manual-lockstep Δ1]`
  `[ev: retro operator-manual-lockstep Δ3]`
- **Edit `BUILD-STATE.src.md`** (the committed source of the generated `BUILD-STATE.md`) for the module: refresh the
  `build-state.v1` envelope (`last_build`, `verify_gate`, `deployed`, `bytecode_major`, `signed`, `last_commit`,
  `last_session`, `open_issues`), set `retro_required` honestly, and set `retro_pending`.
- **Kit-infrastructure work** (changing the kit itself — toolbelt, type guides, methodology — not building a module) has
  no module build to record: update the `kit` self-section instead (a `ledger.d/` fragment, plus `BUILD-STATE.src.md`
  for a hand-kept kit field), under the same close gate.
  - **The kit ledger is GENERATED from fragments** — never hand-edit the kit block's `last_change:` line, its
    `open_issues:` items or its session log (the lines after `last_session:`). Add ONE file
    `ledger.d/<YYYY-MM-DD>-<slug>.md` per change (`<!-- ledger: kit -->`, `<!-- date: YYYY-MM-DD -->`, optional
    `<!-- last-change-note: … -->`, exactly one `log: YYYY-MM-DD · <text>` line, zero or more `open_issue: <text>`
    lines) and commit the fragment ALONE: `BUILD-STATE.md` is generated (`toolbelt/kit-state.sh build-state` prints it)
    and `.gitignore`d, so two PRs that each add a fragment never conflict. `toolbelt/gen-build-state.sh --check` (CI,
    pre-push) fails closed on a malformed fragment or on a generated line pasted into `BUILD-STATE.src.md`. The fragment
    IS the ledger update of every exit below. The pre-fragment ledger is `ledger.d/0000-archive-pre-2026-10-23.md`; edit
    an old entry there. Module blocks and the other kit fields (`version`, `retro_*`, `last_commit`) stay hand-kept in
    `BUILD-STATE.src.md`. Regions are found by structure, so a non-log line after `last_session:` is an error.
    `[ev: retro ledger-fragments Δ1]` `[ev: retro ledger-fragments Δ2]` `[ev: retro ledger-generated-not-committed]` A
    kit doc may name the generated files: `tests/kit-links.bats` L1 resolves each one through its committed source, so a
    fresh clone with no hooks and nothing materialized passes. `[ev: retro ledger-generated-not-committed Δ1]` Module
    envelopes stay hand-kept, so two PRs that edit the SAME module envelope in `BUILD-STATE.src.md` still conflict (real
    content); when module sessions start colliding there, give module envelopes per-module fragments as `ledger.d/` did
    for the kit block. `[deferred: retro ledger-generated-not-committed Δ2]` The kit envelope's `last_session:` line is
    a placeholder for the log below it (the last log line is the last session); dropping the field waits for a decision
    and a `go/internal/buildstate` change. `[deferred: retro ledger-generated-not-committed Δ4]`
  - **A kit behaviour change carries its CHANGELOG entry in the same range:** a `changelog.d/<YYYY-MM-DD>-<slug>.md`
    fragment or a `Changelog: none (<reason>)` trailer. A line added inside `## [Unreleased]` of `CHANGELOG.md`
    counts as the entry only in a release range (one that deletes a fragment or changes `VERSION`: the fold and the
    bump) and is refused anywhere else. `scripts/changelog-gate.sh` refuses a range that changes `go/`,
    `build-n4-module-kit/`,
    `tools/` or `scripts/` (minus `go/bin/`, `BUILD-STATE(.src).md`, `ledger.d/` and `retros/`) without one, in
    `.githooks/pre-push` and in CI, so release notes are never rebuilt from the merge log (`CONTRIBUTING.md` § 6.2).
    `[ev: retro r10-changelog-gate Δ1]`
  - **Before every kit PR run `scripts/ci-local.sh -j 3`** from the niagara-tools root: it replays
    `.github/workflows/ci.yml` step by step with the pinned shellcheck 0.10.0; a local shellcheck 0.11 passed the
    SC2015 that CI failed in PR #273 (`CONTRIBUTING.md` § 6). `[ev: retro r8-t22-retro-deltas Δ4]`
    Its shellcheck step covers `.githooks/*` with `scripts/`, `toolbelt/` and `tests/`, so a hook is never checked by
    hand. `[ev: retro ledger-generated-not-committed Δ3]`
    Its bats step installs the pinned npm tools first (`toolbelt/eslint/package.json`) and ends with
    **`scripts/check-bats-skips.sh <bats.tap> tests/bats-skip-allowlist.txt`**: a test that skips for a reason no
    allowlist line matches fails the run (exit 1), so a lost tool install or a guard that now always skips cannot
    read green. A new legitimate CI skip gets its own commented allowlist line in the same PR (audit A6). An allowlist
    line is a POSIX extended regular expression as Go `regexp.CompilePOSIX` reads it (the dialect is stated in the
    header of `tests/bats-skip-allowlist.txt`): a line using `\w`, a back-reference or `\<` is exit 3, never matched
    (`go/internal/checkbatsskips` `TestMainRefusesALineOutsideTheDialect`) `[ev: retro go-check-scripts-ports Δ3]`.
  - **Shared host:** when other sessions run on the same machine, cap test parallelism at `-j 3` (at load 28 a
    wider run made `verify-module.bats` flake). GNU `parallel` children inherit an open `flock` fd and hold the
    lock after the parent exits: start a locked parallel run with `setsid` and stop it with `kill -- -<PGID>`.
    `[ev: retro r8-t22-retro-deltas Δ7]` bats 1.14 has no `--keep-order` (a GNU parallel flag): `bats -j 4
    --keep-order` printed zero oks, so count what ran (`ORCHESTRATION.md` § Count what ran).
    `[ev: retro r9-m1-walkers Δ3]`
    - **Host pids budget:** on WSL every session shares the `init.scope` cgroup (`pids.max` = systemd
      TasksMax, 15% of `threads-max`; 48,129 here). When it fills, every fork fails and all sessions abort
      together. Before a heavy suite (`bats`, `make check`, a mutation run) read
      `/sys/fs/cgroup/init.scope/pids.current` and wait while it is above 20,000; run under `ulimit -u 4000`.
      `scripts/ci-local.sh` refuses to start (exit 4) while any cgroup is above 50% of its `pids.max`.
      `[ev: retro r8-t41-host-safety Δ1]`
    - **One read:** `toolbelt/host-budget.sh` (wrapper of `go/cmd/host-budget`) reports pids, threads, GOCACHE
      and `/`, `/mnt/c` in one run (exit 1 on a FAIL row); use it for the pids and disk reads here.
      `[ev: retro r8-t47-host-budget Δ1]`
    - **Writer cap:** at most two writers per session run a heavy suite at the same time; the others edit,
      read or wait. The integrator runs the full `ci-local.sh -j 3` once, at the end.
      `[ev: retro r8-t41-host-safety Δ2]`
    - **Disk at round close:** Go never caps `~/.cache/go-build` (84 GB after five days of multi-worktree
      builds; 91 and 108 GB later, which filled the disk until the pre-push host budget refused pushes, exit 4).
      `scripts/gocache-trim.sh` bounds it: files unused for 7 days go, then the oldest until it is under 15 GB, and
      the shared kit binaries unused for 7 days; a pull runs it at most once a day (`.githooks/post-merge`,
      detached; `GOCACHE_TRIM=0` turns that off) and `scripts/ci-local.sh` prints what it freed. `--dry-run` shows
      the plan, `--days N` and `--max-gb N` change the limits. Prefer it to `go clean -cache`, which wipes the hot
      entries and forces a full rebuild. At round close run it and `df -h / /mnt/c`; stop heavy work while C: is
      above 90%, because WSL then fails to start (`Wsl/Service/E_UNEXPECTED`).
      `[ev: retro r8-t41-host-safety Δ3]` `[ev: issue #1542]`
    - **WSL disk maintenance (operator hygiene, outside the agent's reach):** the `ext4.vhdx` of a WSL2 distro does
      not give freed space back to Windows, so every GB the cache grew stays used on C: until it is compacted.
      Delete orphan `swap.vhdx` files and crash dumps, then: (1) in WSL `sudo fstrim -av`; (2) in Windows
      `wsl --shutdown`; (3) `diskpart`: `select vdisk file="<path to ext4.vhdx>"`, `attach vdisk readonly`,
      `compact vdisk`, `detach vdisk` (or `Optimize-VHD -Path <ext4.vhdx> -Mode Full` where Hyper-V is installed);
      (4) once, so the disk shrinks by itself afterwards: `wsl --manage <distro> --set-sparse true` (Windows 11
      WSL 2.0+; it needs the distro stopped, and Microsoft marks it experimental). Run it after a large trim.
      `[ev: retro r8-t41-host-safety Δ7]` `[ev: issue #1542]`
    - **Binaries and worktrees:** `go/bin/<tool>` is a link into the shared cache `~/.cache/niagara-tools/bin/<hash>/`
      (worktrees on the same Go sources share one binary instead of ~75 MB each); `scripts/worktree-merged-report.sh`
      lists the worktrees already merged into origin/main with their size (report only: it never removes one), and
      `ci-local.sh` prints the count. `[ev: issue #1542]`
  - **Empty loose git objects:** after a `git add` in a worktree on a full or interrupted disk, a loose object can be an
    empty file, and git fails later (`error: object file … is empty`, `fatal: loose object … is corrupt`) at commit,
    push or in the pre-push hook, far from the cause. Find them with `host-budget.sh --git <work-tree>` (opt-in; the
    row `FAIL git-objects <n>/0` names the first five empty files and the way out; a linked worktree is followed to the
    main checkout's object store), or by hand: `find "$(git rev-parse --git-common-dir)/objects" -type f -size 0`
    (any line is a damaged object). Way out: free the disk first, delete
    the named empty files, run `git fsck`, then re-add the files from the work tree (a missing blob is rewritten by
    `git add`; a missing commit or tree needs the remote copy). `[ev: issue #1495]`
  - **Push timeout:** the pre-push gate (client-identifier guard, citation gate, `ci-local.sh --changed`, changelog
    gate, retro gate) took about two minutes on the host that reported it, and the first push in a worktree also
    builds `go/bin/pre-push` and the tools it calls. A wrapper that gives `git push` a shorter timeout kills the hook
    mid-run and leaves the outcome unknown. Give `git push` at least 5 minutes, never pipe it (the pipe hides its exit
    status), and after a timeout read `git ls-remote origin <branch>` before retrying: the ref is pushed only when it
    shows the local sha. `ci-local.sh` prints the seconds of each step and the total, so a run sizes the budget of your
    host. A bounded push that does the `ls-remote` read by itself:
    ```bash
    # push_bounded <remote> <branch>: bound the push, read the remote after a timeout
    push_bounded() {
      local remote="$1" branch="$2" rc=0
      timeout "${PUSH_TIMEOUT:-300}" git push "$remote" "$branch" || rc=$?
      if [ "$rc" -eq 124 ]; then
        echo "push timed out after ${PUSH_TIMEOUT:-300}s; the remote has:" >&2
        git ls-remote "$remote" "refs/heads/$branch" >&2
        echo "local $(git rev-parse "$branch")" >&2   # the same sha means the push landed: do not push again
      fi
      return "$rc"
    }
    ```
    The hook prints `pre-push: <stage> <seconds>s` per stage and a total; `scripts/land.sh <remote> <branch>` is this
    function as a script (CONTRIBUTING.md § 8). `[ev: issue #1496]`
  - **Landing scripts:** poll `gh pr checks <n>` in a bounded loop instead of `gh pr checks --watch` (it hung
    15 minutes on a PR whose only check had passed). Resolve every path argument to an absolute path before
    any `cd` (a relative `--body-file` failed after `cd` into the worktree). Keep helper scripts in the
    repository or the session scratchpad, never in `/tmp`, which a WSL restart wipes. Toolbelt entry points
    resolve their own real path (#315, `fix/r8-wrapper-real-path`), so call them by path or through a symlink.
    `[ev: retro r8-t41-host-safety Δ4]` `[ev: retro r8-t41-host-safety Δ5]` `[ev: retro r8-t41-host-safety Δ6]`
- A session that changed KIT files is NOT "done" until ONE of:
  - (a) it wrote a retro at `retros/<date>-<module>.md` (line 1 `<!-- review-status: pending -->`, lessons as PROPOSED
    kit deltas — propose-never-apply), its header is its retro-index row, and set `retro_pending: false` in
    `BUILD-STATE.src.md`; OR
  - **The retro index is GENERATED** — the generated `retros/INDEX.md` is never hand-edited. Each retro carries its row
    as header comments (`<!-- review-status: pending|folded -->` on line 1, then `<!-- module: X -->`,
    `<!-- deltas: N -->`, optional `<!-- index-comment: … -->`); edit the retro header; `INDEX.md` is generated
    (`toolbelt/kit-state.sh retro-index` prints it) and `.gitignore`d, so it is never in a commit and never conflicts.
    `toolbelt/gen-retro-index.sh --check` (CI, pre-push) fails closed on a malformed header. A stated delta total is
    counted, not summed by hand: `toolbelt/count-retro-deltas.sh <retro-file>...` compares each retro's delta rows with
    its `**Delta count**`, its `deltas` header and its INDEX row and prints the TOTAL to quote.
    `[ev: retro review2-signing-build-route Δ6]` `toolbelt/new-retro.sh` writes that header block into its stub and
    regenerates the local index (it never appends a row). `[ev: retro generated-retro-index Δ1]`
    `[ev: retro generated-retro-index Δ2]` `[ev: retro ledger-generated-not-committed]`
  - **Every mcp-n4 or kit delta is a GitHub issue** — `toolbelt/retro-issues.sh <retro>...` (dry run; `--apply`
    files them, `--write-back` appends `#N` to the row) searches open and closed issues first: one issue per root
    cause, a probable duplicate gets a comment instead. `--check` lists the open ones (CONTRIBUTING.md § 6.3).
  - (b) it declared the change TRIVIAL: `Retro: none (trivial: <reason>)` in the commit trailer AND
    `retro_required: false` in the envelope. A push that only records evidence in a feature doc (`odd/tasks/*.md`) is
    this case: `.githooks/pre-push` counts every kit file except `BUILD-STATE.src.md`, `ledger.d/**` and `retros/**`,
    plus `scripts/**` and `go/**` (not `go/bin/`), as build-relevant, so it carries
    `Retro: none (trivial: feature-doc evidence only)`. `Retro: promotion` does not fit it — with no in-range header
    flip or ledger anchor the gate rejects that trailer. `[ev: retro retro-fold-campaign-close Δ3]`; OR
  - (c) it is a PROMOTION of already-filed lessons into the core: `Retro: promotion (folds <ids> from existing retros)`
    in the commit trailer AND a STRUCTURAL ANCHOR — either an in-range retro header flip `review-status: pending` →
    `folded` (a FULL promotion; its generated INDEX row follows) OR an in-range `BUILD-STATE.src.md` or `ledger.d/`
    fragment change (a PARTIAL promotion folds content while its source retro stays `pending` for owed halves, so it
    flips no header — it stamps the owed `open_issue:` line in its fragment instead). The trailer ALONE is not a blanket
    escape; with NEITHER anchor it fails. Either anchored path still runs `sweep` for ledger coherence. A promotion PR
    folds existing retros, so it owes no NEW retro.
- **Envelope-pairing rule (all exits):** every close-exit — (a) new retro, (b) trivial trailer, (c) promotion — MUST
  pair its retro anchor with a kit ledger update (a `ledger.d/` fragment or a `BUILD-STATE.src.md` edit) in the SAME
  push range; a branch push is not proof — the hook evaluates the whole PR on `main`.
  [ev: retro campaign6-doctrine-fold] [ev: retro campaign6-types-fold] [ev: retro campaign6-close-process-meta-lessons]
  [ev: retro campaign7-retro-fold]
- The **Output Contract MUST print** `retro: <path> (N deltas, review-status: pending)` — or
  `retro: none (trivial: <reason>)` — as an explicit line. A written-but-invisible retro reads as a missing one.
- Do NOT silently rewrite METHODOLOGY — propose; a human folds it in. This is how the kit matures from seed to solid.
- **Sweep at close** over fresh `toolbelt/kit-state.sh build-state` / `retro-index` output written to a temp dir `$T`
  (the files are not committed; CI does the same):
  `toolbelt/sweep-build-state.sh "$T/BUILD-STATE.md" <retros-dir> "$T/INDEX.md"` (envelope content check);
  `toolbelt/sweep-fold-audit.sh --strict --deltas-since 2026-09-24 "$T/INDEX.md" <kit-root>` (fold-citation audit; from
  the Δ-citation convention on, every Δ1..Δn of a folded retro is cited as `[ev: retro <stem> Δk]` or parked as
  `[deferred: retro <stem> Δk]` — the committed form of the per-retro reconcile check).
  CI's step adds `--no-research-probe` (CI has no niagara-research checkout; its local twin must match). A manual
  run omits it and keeps the operator-facing `DEGRADED external-roots-unconfigured` line.
- **Installed-skill drift (close gate):** run **`scripts/check-skill-drift.sh`** (read-only; `--skill <name>`,
  `--home <dir>`). A FAIL means the launcher an agent actually follows (`~/.claude/skills/<skill>/SKILL.md`) differs
  from the tracked `skill/SKILL.md` — the session is not closed until `scripts/install-skill.sh --force` restores
  parity. It is a session-close check, not a CI step (CI has no installed skill). `scripts/install-skill.sh --check`
  checks every skill in every harness at once; run it from the session-start hook too, so drift warns before the
  first tool call. `[ev: retro client-source-of-truth Δ3]` `[ev: retro client-e-dashboard-live-check Δ35]`
- **Source of truth moved?** If the authoritative checkout, branch or commit of a module changed this session, update
  its `source_of_truth` field in `BUILD-STATE.src.md` (its module envelope) in the same close — never only in session
  memory. `[ev: retro client-source-of-truth Δ2]`
- Machine enforcement (opt-in, per-clone, reversible): activate with **`scripts/install-hooks.sh`** (sets
  `git config core.hooksPath .githooks`; `--uninstall` restores the default; it REFUSES to clobber a pre-existing custom
  `hooksPath` unless `--force`). Once active, `.githooks/pre-push` blocks a build-relevant push that skips the close
  gate, delegating the ledger check to `toolbelt/sweep-build-state.sh`.
  - **A local-only gate skips only on a named, matched absence.** A check CI cannot run (its inputs live only on a
    developer machine) runs in the local hook, before every early exit. Its one skip matches the tool's exact
    message for an absent input and prints a named stderr line; every other non-zero exit refuses, the same exit
    code for another cause included. The pre-push live cite check (`kit-cite-resolve --strict` on
    `go/internal/prepush/paths.go`) skips only on `cannot read <research|modules|clients|memory> root …: no such
    file or directory`. `[ev: retro r10-live-cite-prepush-gate Δ1]`
