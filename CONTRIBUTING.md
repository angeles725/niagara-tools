# Contributing to niagara-tools

This file is the recipe book for future Cristian and Claude Code cold-starts. `CLAUDE.md` is the
agent-facing decision tree ("when to invoke `ng-deploy.sh`", "invariants"); this file is the
procedure manual ("how to bump version", "how to add a KB topic", "how to commit"). Where the two
overlap, `CLAUDE.md` carries one-liners and pointers; this file carries the full recipe.

**Scope**: solo developer + AI agents. External-contributor formalism (CoC, issue/PR templates,
governance) is deliberately out of scope while the project is solo. The GitHub remote now exists
(`origin` = github.com/angeles725/niagara-tools) and work lands via pull request (§8), but there
are no public consumers yet, so that formalism stays deferred.

---

## 1. Quick path (4 steps)

1. Make your change (edit code, docs, KB topic, etc.).
2. Run the gate: `bats tests/*.bats && shellcheck scripts/*.sh build-n4-module-kit/toolbelt/*.sh tests/*.bats tests/helpers/*.bash`. Both must exit 0.
3. Commit using Conventional Commits (see §6 Pre-commit checklist).
4. If the change touches `scripts/ng-deploy.sh`'s flag/exit/env surface OR you've accumulated
   2+ MINOR features, run the Release process (§5).

---

## 2. TDD requirement for `scripts/*.sh`

Strict TDD is active for this repo (per `sdd-init/niagara-tools` artifact). Any change to a
script in `scripts/` follows red → green → refactor:

1. **Red**: write the failing bats test FIRST in `tests/<script-name>.bats`. Run
   `bats tests/<script-name>.bats` and confirm it fails for the right reason.
2. **Green**: make the minimum change to the script that turns the test green. Re-run bats;
   all tests (new + pre-existing) must pass.
3. **Refactor**: clean up the script if needed; bats must stay green after every edit.
4. **Lint gate**: `shellcheck scripts/<script>.sh tests/<script-name>.bats` exits 0.

**grep dialect.** On the dev host the `grep` on PATH may be ugrep, which rejects some patterns GNU grep only warns
about (a `^*` right after the anchor). A test or a check that compares with GNU grep calls `/usr/bin/grep` or
checks `grep --version` first. `[ev: retro bats-skips-client-source-k5-k9 Δ4]`

The PATH-injected fakebin pattern (see `tests/ng-deploy.bats setup()`) is the standard for
stubbing external commands (`gradlew`, `unzip`, `tar`, etc.). Do not call real commands that
touch a station, a build, or the filesystem outside `$TMPDIR_T`.

The same rules apply to the kit toolbelt (`build-n4-module-kit/toolbelt/*.sh`): its suites are
`tests/verify-module.bats`, `tests/build-sh.bats`, `tests/mirror-niagara-home.bats`,
`tests/stored-repack.bats` and `tests/kit-links.bats`. Jar/class/`niagara_home` fixtures are
generated at test time by `tests/helpers/n4-fixtures.bash` (`load helpers/n4-fixtures`) — never
commit a binary TEST fixture (generate via `tests/helpers/n4-fixtures.bash`); a scaffolder's shipped
template under `build-n4-module-kit/fixtures/` may carry the gradle wrapper jar when ≤100 KB
[ev: retro campaign7-scaffold]. `tests/ng-deploy.bats` does not load the helpers.

**Pointing the suite at a different client tree (C11 T2):** The ONE blessed client read root is
defined in `tests/lib/client-root.bash`, which exports `CLIENT_READ_ROOT`, `C9_CLIENT_ROOT`,
`C9_CLIENT_REPO`, and `C8_CLIENT_REPO` (all default to the frozen worktree
`Leon-Guanjuato-worktrees/main-ff1b659`). Every bats that needs a client tree does
`load lib/client-root` at file scope — never hardcode the path in the bats body. To run against a
different tree, set the relevant variable in the environment before invoking bats:
`C9_CLIENT_ROOT=/path/to/tree bats tests/` — the `:=` default is skipped when the variable is
already set. [ev: retro campaign11-client-root; openspec/changes/archive/2026-09-06-build-n4-module-campaign11/design.md D3a D3b]

- **In a gawk toolbelt script, call `delete arr` in `BEGIN` before `length(arr)`:** checking array length without initializing triggers a gawk warning on some platforms; `delete arr` at the top of `BEGIN` ensures a clean start. [ev: retro campaign7-schema-risk]
- **Diff heredoc-embedded reference tables against an oracle file as a named mutation:** embed the reference CSV/table as a heredoc, store the same bytes in `tests/fixtures/<name>.csv`, and assert byte equality as a named mutation — the oracle file is the contract. [ev: retro campaign7-schema-risk]
- **Place `shellcheck disable` directives BEFORE the entire compound command, not inside its body:** a disable inside a `while ... done` body triggers SC1123 ("ShellCheck directives are only valid in front of complete compound commands"); the correct form is one line immediately before `while ... do`. [ev: retro campaign7-logic-split]

- **Quote every pattern-substitution replacement: `${v//pat/"$rep"}`.** Under bash 5.2 `patsub_replacement` an
  unquoted `&` in the replacement (or in the value of an unquoted `$rep`) expands to the matched text, so a path with
  `&` is garbled silently. Pin a value that contains `&`. `tests/shell-hygiene.bats` SH1 fails on an unquoted `$` or
  `&` in a replacement under `scripts/`, the toolbelt and `tests/helpers/`. [ev: retro polish-2026-10-02-close Δ3]
- **Never use `! cmd` as a bats assertion line.** A `!`-negated command that is not the last one cannot fail the
  test (shellcheck SC2314 flags it; CI runs shellcheck at every severity). Write `run cmd; [ "$status" -ne 0 ]`
  (or `run ! cmd` on bats >= 1.5) or `if cmd; then return 1; fi`, and prove the negative branch with a mutation.
  [ev: retro polish-2026-10-02-close Δ4]
- **One assertion per command line in bats.** An `[[ a ]] && [[ b ]]` list that is not the test's last command
  never fails on `a` (bats errexit ignores a failing `&&` list member); write `[[ a ]]` and `[[ b ]]` on their own
  lines. [ev: retro r8-t23-parked-advisories Δ1]
- **A committed test never edits a tool's source text to prove a guard: that is a finding.** A test that runs `sed`
  over the script (or over a patched copy) pins how the tool is spelled, not the rule, and cannot survive a port.
  Prove the guard through the command's interface with the data injected: an input, a fixture tree, or the table
  the command is built over (`go/internal/vendorfloor` `TestSharedMethodNameIsAnEnvFault` runs the command over a
  table that breaks the rule). Editing a FIXTURE the tool reads is data, not the tool. `[ev: retro go-lint-vendor-floor Δ2]`
- **A bats case that runs a `--home` script passes `--home <throwaway dir>` or a `HOME=` override on that command.**
  `scripts/install-skill.sh` and `scripts/check-skill-drift.sh` default to the real home of whoever runs the suite,
  `--dry-run` and `--help` included. `tests/shell-hygiene.bats` SH2 fails on a case that runs one of them (by path or
  through a variable assigned the path) with neither; a here-document body is not scanned.
  `[ev: retro go-install-tools-port Δ3]`
- **An observed mutation is a review-time proof, run by hand outside the suite; shape it so it neutralizes the guard
  and nothing else.** Neutralize a status check as
  `if ! { cmd || true; }; then` or by deleting its `had_err=1` / `exit 3` line — never `if ! cmd || true; then`, which
  parses as `(! cmd) || true` and is always true. A check that exits from inside a function is neutralized by replacing
  the call, not by `|| true` after it. A mutation counts only when the mutated script still parses and the failing
  assertion is the targeted one; run the mutated script once by hand when the RED looks too easy.
  [ev: retro deferred-lints-2026-10-03-close Δ2]

### 2.1 Test runner setup

The gate needs `bats` (bats-core) and `shellcheck` on `PATH`. Install once:

```bash
# Debian / Ubuntu (WSL default)
sudo apt-get install -y bats shellcheck

# linuxbrew (no sudo; the form used on the dev WSL, bats-core 1.14)
brew install bats-core shellcheck
```

Check: `bats --version` prints `Bats 1.x` and `bats tests/ng-deploy.bats` reports 51 cases.

### 2.2 Go module (`go/`)

New tools and ports are written in Go when possible, in the dependency-free module at `go/`
(`github.com/angeles725/niagara-tools/go`, stdlib only): one `go/cmd/<tool>/` per tool, a thin `main.go`
over shared `go/internal/` packages (`internal/cli` holds the injectable stdio). Needs `go` on `PATH` at the
`go/go.mod` version.

- Check: `cd go && test -z "$(gofmt -l .)" && go vet ./... && go test ./...` (CI fails on any file `gofmt -l`
  lists, then builds into `go/bin/`).
- A ported toolbelt script keeps its `.sh` name as the stable entry point: a thin wrapper that builds
  `go/bin/<tool>` when it is missing or its Go sources changed in content, then execs it (exit 3 when `go` is missing).
  `go/bin/` is gitignored. First port: `toolbelt/gen-retro-index.sh` → `go/internal/retroindex`, output byte
  for byte the same as the bash version. `[ev: retro go-module-gen-retro-index Δ1]`
- Every wrapper gets the binary from `go/go-tool.sh` (`. go/go-tool.sh; bin="$(go_tool_bin <go-dir> <tool>)" || exit 3`),
  never from its own copy of the rebuild logic; `tests/go-tool.bats` pins the rebuild paths. The first call after
  a source change pays one `go build`; staleness is the content of the sources (`go/bin/.<tool>.srchash` holds their
  sha256), not their mtime, so a rebase or checkout that rewrites files with the same content never rebuilds
  `[ev: issue #1541]`. A source as recent as the stamp triggers a hash check, including an exact timestamp tie.
  Without a precise timestamp from `find`, stamped binaries take the hash path on every call.
  The binary is built once per source hash into
  `${XDG_CACHE_HOME:-~/.cache}/niagara-tools/bin/<hash>/` and `go/bin/<tool>` is a link to it, so worktrees on the same
  sources share it (`tests/go-tool-cache.bats`; `scripts/gocache-trim.sh` ages the cache out, README § Build cache and
  disk) `[ev: issue #1542]`. `go/go-tool.sh` sits in `go/` so a fixture that symlinks `go/` next to a
  copied wrapper still finds it. Second port: scripts/lib/ci_steps.py → `go/cmd/ci-steps`, used by
  `scripts/ci-local.sh`. `[ev: retro go-ci-steps Δ1]`
- Third tool, `toolbelt/gen-build-state.sh` → `go/internal/buildstate`: generates `BUILD-STATE.md` from
  `BUILD-STATE.src.md` + `build-n4-module-kit/ledger.d/` (§ 6.1). `[ev: retro ledger-fragments]` The reader
  command over the generators is `toolbelt/kit-state.sh` → `go/internal/kitstate` (§ 6.1).
- The install and bootstrap scripts of `scripts/` (`install-skill.sh`, `check-skill-drift.sh`, `kit-resolve.sh`,
  `install-hooks.sh`, `install-client-hooks.sh`) are launchers too. A launcher whose command must know where the
  script lives (the repository it installs from, its header as the `--help` text) passes its own path in
  `INSTALL_TOOLS_LAUNCHER`; the usage text is never copied into Go. `install-skill.sh` keeps the `SKILLS` table as
  data (Go reads that line from the script). They are run for their effect or their stdout, never sourced.

Tool-authoring rules for a Go tool or port (what to port and the lint stack: `build-n4-module-kit/BUILD-LOOP.md`
§ 5 "Kit tooling doctrine"):

- **Port in two steps.** The first commit is byte-identical to the old tool, fail-open quirks included; capture
  old vs new on edge inputs (unterminated last line, unreadable file, empty and odd cells) so the diff both proves
  equivalence and finds silent passes. Each known false result (a silent pass or a false finding) is then fixed in
  its own droppable commit with a seeded RED test, and the PR lists them. A port is not done while it keeps a known
  lie: an unfixed one is an owed `ledger.d/` item. `[ev: retro go-check-facets-card Δ1]`
  `[ev: retro go-sweep-fold-audit Δ1]` `[ev: retro truth-audit Δ1]`
  One exception: a false success the differential finds (the old tool exits 0 over a result it did not check) is
  turned into a refusal inside the port commit, declared in the changelog fragment and pinned by a named test. Any
  other fix (a false finding, a wrong message, a cosmetic or timing defect) stays a separate droppable commit.
  `[ev: retro go-install-tools-port Δ4]`
- **Compare finding counts across a port.** A port can reveal a dead rule. Run old and new on the real trees,
  compare the finding counts, and explain every new or lost row in the PR (a fixed dead rule, or a regression).
  Example: the lint-structure L10/L14 truth fixes took the real-tree output from 56 to 86 rows, each with a line
  number (as reported). `[ev: retro truth-audit Δ9]`
- **Fail closed on I/O.** An unlistable directory, a failed listing or an unreadable input is exit 3 with nothing
  rendered or reported; only a vanished entry or a dangling symlink may be skipped. An empty input set is the same
  error for a lint (BUILD-LOOP.md § 5). `[ev: retro go-ci-steps Δ2]` `[ev: retro go-lint-guard-pins Δ1]`
- **Data is never a pattern.** A name read from an archive, a tree or a file is matched literally in Go, never
  handed to an external tool that globs or regex-parses it (`unzip -p <jar> 'Foo[1].class'` matched nothing and
  the jar passed). `[ev: retro go-lint-bundled-jar-class-version Δ1]`
- **Pin the contract, not the old implementation.** A test that fakes an external binary on `PATH` tests the bash
  tool; when the tool is ported, restate it as the behaviour the binary stood for (an unreadable header is exit
  3, nothing written). `[ev: retro go-gen-lint-index Δ1]`
- **A gate calls another kit tool's Go package in process, never its wrapper script:** same messages, no
  sibling-script lookup, no second build or process. `[ev: retro go-sweep-build-state Δ1]`
- **A row's free-text note never contains a status word** (PASS/WARN/FAIL), so a caller can grep the status
  column; write thresholds as prose (`fail above 50%`). `[ev: retro r8-t47-host-budget Δ2]`

### 2.3 Limit local builds across parallel worktrees (optional)

Start with one build, then compare elapsed time and total memory use with two running together.
If the host starts swapping, run fewer builds at once. Each worktree can start its own compilers,
JVMs and test processes; their memory use adds up. These examples affect one invocation, not
CI (`.github/workflows/ci.yml`) or your global settings. Keep the same checks.

**Java.** Compare the reported maximum heap with and without a limit on the JDK you plan to use:

```bash
java -XshowSettings:vm -version
java -Xmx512m -XshowSettings:vm -version
```

Read `Max. Heap Size` on stderr. `-Xmx` limits that JVM's heap, not native memory, process size
or a separate Gradle daemon. CI may use a different JDK.

**Go.** From `go/`, limit build parallelism before running the tests in §2.2:

```bash
GOMAXPROCS=2 GOMEMLIMIT=512MiB go build -p 2 ./cmd/...
```

`-p 2` runs at most two build programs in parallel. `GOMAXPROCS` controls parallel Go execution
within each process. `GOMEMLIMIT` is a **soft** target for Go-managed memory per process, not a
hard cap or a shared budget. These settings aren't baked into the binaries.

For repeated local checks of a pure package, try `go test -trimpath ./internal/livedoctrine` in
both worktrees. With the same Go toolchain, inputs and `GOCACHE`, look for `(cached)` on the
second run. The first build with different flags can cost more. Don't set `GOFLAGS` globally:
removing source paths can affect tests that locate fixtures through those paths. Keep `-count=1`
for checks that run external tools and keep the normal pre-push checks.

**Gradle.** Use an installed Gradle in an empty temporary directory.
Skip this probe if none is installed: `--offline` doesn't prevent a wrapper distribution download.

```bash
scratch=$(mktemp -d) && (
  cd "$scratch" && GRADLE_USER_HOME="$scratch/home" gradle --offline --no-daemon \
    --max-workers=2 -Dorg.gradle.jvmargs=-Xmx512m --info help
)
```

Check `--info` for worker leases and the JVM launch arguments. `--max-workers` limits workers
per build; `org.gradle.jvmargs` sets the build JVM's heap, not the client's or forked tests'.
Even `--no-daemon` can start a single-use daemon. Discard the scratch directory when done.

Don't pass these switches through `build.sh` or `ng-deploy.sh`: `--gradle-prop` forwards `-P`
project properties. `run-niagara-test.sh` already requests `--max-workers=4 --no-daemon`.
Check those argument contracts from `go/` with `go test ./internal/gradleenv ./internal/niagaratest`.

---

## 3. KB topic authoring rules

Knowledge-base topics live in `docs/knowledge-base/<topic-name>.md`. Rules:

- **One topic per file**. If a topic grows past ~200 lines, split it.
- **Bidirectional link with `docs/GOTCHAS.md`**: every new topic file is referenced from
  `docs/GOTCHAS.md` in the appropriate anti-pattern row AND the topic file links back to
  `docs/GOTCHAS.md` in its header.
- **Cite engram observation IDs**: when a topic captures a discovery from a prior project
  (e.g. a client module), include the observation ID in parentheses (`#1788`, `#1567`, etc.) and
  the source project name. Future agents can `mem_get_observation(id: ...)` for full context.
- **No code dumps**: KB topics explain WHY and WHEN, with minimum reproducible snippets. Full
  implementations live in the relevant repo; the KB links to them.
- **Cross-project search hints**: if the topic relates to a consumer-project finding,
  add a `mem_search` hint to `CLAUDE.md` §7 so cold-start agents can find it.

---

## 4. Versioning policy

SemVer 2.0.0, currently in `v0.x` "unstable, expect change" phase. Pinning recommendation for
consumers (e.g. a client module): pin to a specific tag (`v0.2.0`), not a range, until `v1.0.0`.

CalVer is explicitly rejected: the `ng-deploy.sh` flag/exit-code/env-var API surface IS a
SemVer surface; losing MAJOR/MINOR/PATCH semantics would silently break consumer pinning.

`scripts/ng-deploy.sh` is a launcher over `go/cmd/ng-deploy` (`go/internal/ngdeploy`, § 2.2): its flags, exit codes and
env variables are listed in `go/internal/ngdeploy/usage.txt`, and its env file is read as plain `KEY=value`
assignments with `$NAME`, `${NAME}` and `~` expanded (`go/internal/envfile`), never sourced.

Bump rules for `scripts/ng-deploy.sh` (the public API surface):

| Change | Bump |
|--------|------|
| Flag removed or renamed; flag semantics changed | MAJOR (or MINOR in 0.x with `### Changed — BREAKING` in CHANGELOG) |
| Exit code changed for an existing code path | MAJOR (or MINOR in 0.x with warning) |
| New required env var | MAJOR (or MINOR in 0.x with warning) |
| New flag (defaults off / opt-in) | MINOR |
| New optional env var | MINOR |
| New exit code (no existing code path changed) | MINOR |
| New KB topic file under `docs/knowledge-base/` | MINOR |
| Bug fix without API change | PATCH |
| Doc-only edit, comment, refactor with no behavioral change | PATCH |

While in `v0.x`: MAJOR is replaced by MINOR with a `### Changed — BREAKING` subsection in the
CHANGELOG entry, mirroring the consumer modules' convention. Graduate to `v1.0.0` when the API surface
stabilizes (target: when a consumer module adopts `ng-deploy.sh` as a vendored dependency).

---

## 5. Release process

When a release is warranted (per §1 step 4):

1. Edit `VERSION`. Bump per §4 rules (e.g. `0.2.0` → `0.3.0`).
2. Fold the fragments first: `bash scripts/gen-changelog.sh --write` appends every `changelog.d/*.md` (§ 6.2), in
   date+slug order, to the end of `## [Unreleased]` and deletes them; it writes nothing when one is malformed.
   Then edit `CHANGELOG.md`. Add a new `## [vX.Y.Z] - YYYY-MM-DD` section ABOVE the existing
   newest section and move the folded `[Unreleased]` content into it, leaving `## [Unreleased]` empty. Populate `### Added` / `### Changed` / `### Fixed` / `### Removed` /
   `### Deprecated` / `### Security` subsections that apply (omit the others). Include the
   `### References` subsection with SDD slug + engram observation IDs (mirrors the consumer-module style).
3. Run the gate: `bats tests/*.bats && shellcheck scripts/*.sh build-n4-module-kit/toolbelt/*.sh tests/*.bats tests/helpers/*.bash`. Both must exit 0.
4. Commit the version bump + CHANGELOG entry + any code that motivated the bump together.
   Conventional commit subject: `chore(release): vX.Y.Z` if release-only; otherwise fold into
   the `feat:` / `fix:` commit that motivated the release.
5. Tag the commit: `git tag vX.Y.Z`. Tag name uses `v` prefix; the `VERSION` file holds raw
   semver (no `v`).
6. Push to `origin`: `git push && git push --tags` (tags after the release commit is on `main`).
   Changes reach `main` via pull request, not direct pushes — see §8 for the branch → PR → ff-only flow.

`SCRIPT_VERSION` does NOT need to be edited manually. The script reads `VERSION` at startup via
`cat "${SCRIPT_DIR}/../VERSION"` (CWD-agnostic, `BASH_SOURCE[0]`-relative). Editing `VERSION`
is enough. The bats anti-drift test guards the resolution logic against regression.

---

## 6. Pre-commit checklist

Before `git commit`:

- [ ] `bats tests/*.bats` exits 0 (all tests green). Run it serially. `bats -j <n>` needs GNU `parallel`; without it
      bats 1.14 runs 0 tests (`parallel: command not found`, `Executed 0 instead of expected N tests`) and prints no
      `not ok` line, so a check that greps for failures reads it as green. A parallel run must assert that its `ok`
      count equals `bats --count tests/*.bats`. `[ev: retro retro-fold-campaign-close Δ2]`
      A case that narrows `PATH` until `go` is unreachable never runs a launcher over the shared `go/bin/`: that
      binary is current only until a Go source changes, and an edit, a checkout or another build during the run makes
      the launcher ask for a rebuild it cannot do (exit 3). `tests/preflight.bats` copies the launcher and its binary
      once per file (`setup_file`, `PREFLIGHT_NOGO`) for those cases, and its wall-clock case (`PF-jarlock-timing`)
      keeps seconds of margin and asserts that the measured command ran. `[ev: retro go-scaffold-module-port Δ2]`
- [ ] `shellcheck scripts/*.sh build-n4-module-kit/toolbelt/*.sh tests/*.bats tests/helpers/*.bash` exits 0 (no warnings on changed lines).
- [ ] Or replay the whole CI job: `scripts/ci-local.sh -j 3` runs every `ci.yml` step under GitHub's `bash -e` (no
      pipefail) with the pinned shellcheck v0.10.0 from a sha256-checked cache; a newer local shellcheck misses or
      adds findings (0.11 missed SC2015, adds SC2329). `--list` shows each step as RUN or SKIP. `[ev: retro ci-local-replay]`
      A step that runs bats runs the bats-core version ci.yml's install step pins (1.10.0; fetched sha256-checked into
      the same cache when the bats on PATH is another version). Hosted shards cache only the Bats and GNU Parallel
      archives for this install step, keyed by the workflow file. Each archive is checked against its pinned SHA-256
      before extraction, even on a cache hit. A missing or corrupt archive triggers a fresh download. A bad download
      fails the job. HTTPS transfers and the window to start retries each have a 60-second limit per source.
      A failed copy or checksum of a cached regular file emits a warning. Symlinks and nonregular entries count as
      silent misses. Exact hits are immutable: if trouble repeats, evict the entry in Actions or wait for a workflow
      change to rotate the key. Locally, GNU Parallel still comes from PATH.
      Bats 1.10 refuses a here-document line that starts with
      the test keyword (`Duplicate test name(s)`), which 1.14 accepts. Its host-budget gate fails `/` or `/mnt/c`
      above 95% used (`--disk-pct 95`; the user's rule of 2026-11-16); each disk row names the percent, the free
      bytes and the limit. host-budget also takes a free-space floor, `--disk-min-free <size>`, unused by default.
      To diagnose shard imbalance, search a successful hosted Bats step for `bats-suite-seconds`. Each row gives
      elapsed seconds and a suite basename in shard order. This includes file setup and teardown, not runner setup.
      Four files can overlap, so the sum is not wall time. Compare several first attempts before changing weights.
      An incomplete timing report is discarded as a whole. The TAP plan and skip checks run first.
- [ ] Before a push, `scripts/ci-local.sh --changed` runs the pinned shellcheck (over the changed files of CI's
      shellcheck set together with the files they source and the files that source them, transitively, as the
      change leaves them, so a sourced lib is read with its sourcer; CI's whole set, with a stderr line naming
      `<file>:<line>`, only when a `.`/`source` path cannot be resolved), the kit's bats lints
      (lint-bats-errexit, the BEX-kit case, and `ci-steps lint-bats-heredoc`) and `gofmt -l` over the files changed
      against origin/main, work tree and untracked files included; `--range <from>..<to>` reads a commit range
      instead. A changed `tests/*.bats` also has the `skip "..."` reasons it adds matched against
      `tests/bats-skip-allowlist.txt` with the matcher of CI's `check-bats-skips` (`ci-steps bats-skips`; the whole
      tree's reasons when the allowlist changes; a reason built from a variable is named as unchecked, never a
      failure). The pre-push gate runs it on every pushed range (§ 6.1). A fixture written through a here-document
      spells its cases with a placeholder: `sed 's/^%test /@test /' > f <<'SH'`.
- [ ] **Weekly local stub check (#1626).** From the repository root, run `bash scripts/lib/ci-local-stubs.sh`
      to compile templates, fixtures and guide snippets. Hosted CI has no Niagara install. An `unchecked skip`
      is not a pass: generate stubs with `go/bin/stub-gen --install <niagara-dir>` and check the JUnit jar;
      see [Compile against stubs](build-n4-module-kit/build-verify.md#compile-against-stubs-stub-gen-and-stub-compile-ev-issue-1571).
      Set `KIT_REQUIRE_STUBS=1` to fail on missing inputs.
      After the host check, the first interactive `scripts/ci-local.sh` run (including pre-push's `--changed`)
      reminds you on stderr, then again on the first run at least seven days later. The timestamp in
      `${XDG_CACHE_HOME:-$HOME/.cache}/niagara-tools/stub-compile.stamp` is shared across worktrees and records
      a reminder, not a compilation. No scheduler or extra compile runs. CI, redirected stderr, `--list` and
      unavailable caches stay silent. Export `CI_LOCAL_STUB_REMINDER=off` to disable just the reminder;
      the change-triggered gate still runs.
- [ ] `tests/preflight.bats` puts a stub `lsof` first on PATH in `setup()`: the host `lsof -Fn` takes about 25 s per
      call on WSL and put the file over 600 s serially (now about 15 s). Only the jar-lock cases script an `lsof`,
      each with its own narrowed PATH. `bats -j <n>` spreads the rest (GNU parallel needed, see above).
- [ ] No `exit` inside a function whose output is captured with `$( )`: it leaves only the subshell, so the
      script goes on (install-skill.sh installed on two empty digests; lint-timers' `$(perms_grant)` exited 3 and
      the lint exited 0). Split a fatal helper into a top-level check (`require_x <prefix> || exit N`) and a pure
      producer used inside `$( )`. `[ev: retro shared-sha256-fail-closed Δ1]` `[ev: retro go-lint-timers Δ2]`
- [ ] Commit message is Conventional Commits (`feat:` / `fix:` / `chore:` / `docs:` /
      `refactor:` / etc.).
- [ ] No `Co-Authored-By` trailers. No AI attribution of any kind.
- [ ] If `scripts/ng-deploy.sh` flag/exit/env surface changed: `VERSION` bumped,
      `CHANGELOG.md` entry added.
- [ ] A kit behaviour change (`go/`, `build-n4-module-kit/`, `tools/`, `scripts/`) adds a `changelog.d/` fragment (§ 6.2).
- [ ] If new KB topic added: `docs/GOTCHAS.md` updated, bidirectional links present.
- [ ] No accidentally committed `.env.local` files (`.gitignore` covers `.env.*` with explicit
      `!.env.local.example` exception — verify `git status` is clean of personal env files).

### 6.1 Enabling the retro-enforcement gate (opt-in, per-clone, reversible)

The `build-n4-module` kit ships a pre-push gate (`.githooks/pre-push`) that blocks a push touching
build-relevant kit files unless it also records continuity (a ledger update — a `ledger.d/` fragment or a
`BUILD-STATE.src.md` edit — + a pending retro), carries a `Retro: none (trivial: <reason>)` trailer, or is a
promotion with a structural anchor (a retro header flipped `pending` → `folded`, **or** a ledger update).

The hook file is a launcher: the gate itself is the Go command `go/cmd/pre-push` (`go/internal/prepush`), built on
demand by `go/go-tool.sh` like every wrapper (§ 2.2), so the first push after a Go source change pays one
`go build`, and each worktree runs the gate of its own tree. A push is refused, never let through unchecked,
when Go is not installed or the build fails. It is refused too, with git's error, when `git rev-parse
--show-toplevel` fails; only a bare repository (no work tree to gate) passes, named in a one-line notice. The command runs the pushed tree's `kit-state.sh`,
`sweep-build-state.sh` and `kit-cite-resolve.sh`, and the changelog gate in process.

`build-n4-module-kit/BUILD-STATE.md`, `build-n4-module-kit/retros/INDEX.md` and
`build-n4-module-kit/toolbelt/INDEX.md` are GENERATED and NOT committed (`.gitignore`), so two PRs that each
add a ledger fragment, a retro or a lint never conflict on them. Read them with
`build-n4-module-kit/toolbelt/kit-state.sh build-state` / `retro-index` / `lint-index`; `--write`
materializes all three, and `scripts/install-hooks.sh` installs post-merge/post-checkout/post-rewrite/
post-commit hooks that do so on every pull, checkout, rewrite and commit (on a generator failure they remove
all three files and print one warning, so no stale copy is left). The same post-merge (and a branch checkout's
post-checkout) also runs `.githooks/skill-drift-warn`, which prints one line per installed skill launcher that
differs from the tracked copy, with the fix
`scripts/install-skill.sh --skill <skill> --harness all --force`
(warn only, never blocks, local files only; `SKILL_DRIFT_WARN=0` turns it off) `[ev: issue #1176]`.
While a rebase or a cherry-pick of a range replays commits (`.git/rebase-merge`, `.git/rebase-apply`, or a
cherry-pick/revert sequence with commits left) those hooks do nothing; post-rewrite (the end of a rebase) and the
commit that ends a cherry-pick run them once. A stage that took a second or more prints `kit-hooks: <stage> <s>s`
(`KIT_HOOKS_TIMING=1`: every stage) `[ev: issue #1541]`.
The sources are committed: the retro's header comments (`review-status`, `module`,
`deltas`, optional `index-comment`); one `build-n4-module-kit/ledger.d/<YYYY-MM-DD>-<slug>.md` fragment per
change for the kit block's `last_change:` line, `open_issues:` items and session log (format in
`BUILD-LOOP.md` §7); and `build-n4-module-kit/BUILD-STATE.src.md` for every hand-kept field. CI runs
`gen-retro-index.sh --check` / `gen-build-state.sh --check` and sweeps fresh kit-state output on every push
and PR, so a malformed header or fragment fails closed. `[ev: retro ledger-generated-not-committed]`
The gate's content half (`sweep-build-state.sh` over fresh kit-state output) runs on every pushed range that
changes `retros/`, `ledger.d/` or `BUILD-STATE.src.md`, including a range with no other build-relevant file
and one under a `Retro: none (trivial: …)` trailer, and refuses an incoherent one (`go/internal/prepush`
`retro.go`, `passEarly`). `[ev: retro r10-path-keyed-gates-skip-data Δ1]`

Retro citation tags name the retro by its stem, the filename without the `YYYY-MM-DD-` prefix and `.md`:
`[ev: retro <stem> Δn]` and `[deferred: retro <stem> Δn]`. `toolbelt/sweep-fold-audit.sh` matches the stem
exactly (header lines 13-15 and 22; `go/internal/foldaudit` `stem`), so the dated form is silently not counted.
`[ev: retro truth-audit Δ4]`

Every pushed range also goes through the pushed tree's `scripts/ci-local.sh --changed --range <range>` (§ 6), after
the live-doctrine citation gate and before the changelog gate (`go/internal/prepush` `cilints.go`): a lint finding,
a tool that cannot be provisioned or the host-budget gate refuses the push with that status. A tree without the
script skips the step in one named line. The retro refusal names where it reads: retros only under
`build-n4-module-kit/retros/`, fragments only under `build-n4-module-kit/ledger.d/` (a repository-level `retros/` does
not count), and its two ways out.

Before any of that, the hook runs the **client-identifier guard**: niagara-go's `client-guard` gets the
hook arguments and the whole pre-push stdin and refuses a push whose added lines or commit messages match the
private client denylist (`$NIAGARA_CLIENT_DENYLIST`, default `~/.config/niagara-private/client-denylist.txt`;
the list never enters a repo, and the report names only `file:line: rule #N`). Without `client-guard` on PATH
the hook refuses when a denylist exists, and warns and goes on when none does. Install it from a niagara-go
checkout: `GOBIN=$HOME/.local/bin go install ./cmd/client-guard`. Hook tests set `NIAGARA_CLIENT_DENYLIST` to
an absent path so they never depend on what the host has installed.

The gate ships **inert** — nothing runs until you enable it:

```sh
scripts/install-hooks.sh              # activate: git config core.hooksPath .githooks
scripts/install-hooks.sh --uninstall  # deactivate: restore the default hooks
```

It is `--local` (this clone only: the one the script lives in, whatever the current directory) and idempotent. It
REFUSES to overwrite a pre-existing custom
`core.hooksPath` (your own hooks are never silently clobbered) — pass `--force` to override. See
`build-n4-module-kit/BUILD-LOOP.md` §7 for the close-gate contract the hook enforces.

The same install sets the **registry merge driver**: `.gitattributes` marks `go/internal/mcpn4/registry/registry.json`
`merge=registry-json`, and the install runs
`git config --local merge.registry-json.driver 'scripts/registry-merge.sh %O %A %B %P'`
(plus `merge.registry-json.name`). Without the install, run those two `git config` lines once by hand; a clone without
the driver falls back to git's line merge, which conflicts when two branches each append a tool. The driver
(`go/internal/registrymerge`) merges by tool name: each tool entry keeps its text, theirs wins for a tool theirs
changed from the base, ours otherwise, and tools new in theirs go after ours' own additions, so `tools/list` order
stays the registry order. It refuses, leaving the conflict, when either side changed `server` or `cli`, when a tool was
removed by theirs (or by ours while theirs edited it) or added differently on both sides, or when a document is not
JSON.

### 6.2 The changelog gate

The same `.githooks/pre-push` (and the `changelog` job of `ci.yml`, over `origin/main..HEAD`, so a clone without
the hook cannot skip it, through `scripts/changelog-gate.sh`) runs the changelog gate over the whole branch, its merge
base with `origin/main` up to the pushed commit (`go/internal/changelog`; the hook calls it in process), not the
remote→local delta of a force-push: a fixup that touches only a script, folded into a commit that already carries a
fragment, passes, and a branch with a behaviour commit that lacks all three entries below fails even when the commits
pushed now are docs only. A range
that changes kit behaviour, meaning any path under `go/`, `build-n4-module-kit/`, `tools/` or `scripts/` except the retro gate's
own exclusions (`go/bin/`, `BUILD-STATE(.src).md`, `ledger.d/`, `retros/`), FAILS unless it carries one of these.
Tests and docs under those trees count as behaviour.

- **A fragment** `changelog.d/<YYYY-MM-DD>-<slug>.md` at the repository root, added in the range (preferred: two
  PRs never conflict on it). Line 1 is a Keep a Changelog heading, `### Added|Changed|Deprecated|Removed|Fixed|Security`
  with an optional ` — <title>`; every heading has at least one `- ` bullet; no other heading level appears.
- **A non-blank line added inside `## [Unreleased]`** of `CHANGELOG.md`, in a release range only: one that deletes a
  `changelog.d/` fragment (the fold) or changes `VERSION` (the bump), so the fold and the bump pass pushed together
  or apart. Outside a release such a line FAILS the range, even next to a valid fragment and even when the range
  changes no behaviour: two open PRs that both add lines there conflict, fragments never do. An edit to an older
  release section does not count.
- **A `Changelog: none (<reason>)` trailer** in any commit of the range. The reason is non-empty, one printable line,
  at most 120 characters, and the gate prints it.

A malformed fragment, or a `Changelog:` line not of that form, refuses the push even when the range changes no
behaviour. Exits: 0 pass or not applicable, 1 refused, 3 a malformed range or no `git`. Fragments are folded into
`## [Unreleased]` only at release time (`scripts/gen-changelog.sh --write`, § 5 step 2); CI runs
`scripts/gen-changelog.sh --check`, so a fragment the fold would refuse never merges. The gate runs after the
live-doctrine citation gate and before the retro exits, so a `Retro: none (trivial: …)` trailer does not waive it.
`[ev: retro r10-changelog-gate Δ1]`

### 6.3 Retro deltas are GitHub issues

A delta that lives only in a retro file is lost. **Every kit / mcp-n4 delta gets a GitHub issue when the retro is
written**; the issue is the durable record, the retro row keeps its number. Folding a delta is a PR whose commit says
`Fixes #N` (or closes the issue with the evidence).

```sh
build-n4-module-kit/toolbelt/retro-issues.sh <retro.md>...                    # dry run: the plan, nothing written
build-n4-module-kit/toolbelt/retro-issues.sh --apply --write-back <retro.md>  # file them; append " #N" to each kit row
build-n4-module-kit/toolbelt/retro-issues.sh --check                          # list the retro-delta issues still open
build-n4-module-kit/toolbelt/retro-issues.sh --auto <retro.md>                # --apply --write-back when it can, else one line
build-n4-module-kit/toolbelt/retro-issues.sh --check-unlinked [<retro.md>...|all]  # offline (CI): rows with no #N
```

- **It runs without a manual step.** `toolbelt/new-retro.sh` hands the retro it writes to `retro-issues.sh --auto
  --if-filled` (skip it with `new-retro.sh ... --no-issues`). `--auto` files with `--apply --write-back` only when
  `gh` is authenticated and the denylist exists; otherwise it files nothing and prints ONE line naming what is missing
  and the exact command to run later (`retro-issues: not filed: <what is missing>; later run: retro-issues.sh --apply
  --write-back <retro>`, exit 0, never silent). Any non-empty `RETRO_ISSUES_NO_AUTO` (`1`, but also `0` or `no`) opts out the same way. A fresh stub holds no
  filled row (its `<placeholder>` rows are never filed), so `--if-filled` keeps it silent: **after filling the stub, run
  `retro-issues.sh --auto <retro>`** (a hook-less flow has no later trigger; the CI lock below catches a forgotten
  run). The denylist and `gh` credentials stay on the machine: CI never sees them.
- **The CI lock.** `retro-issues.sh --check-unlinked all` needs no `gh` and no denylist and runs in the `lint-sweeps`
  job: it lists every kit delta row (the rows the filer would file: same area selection) that has no trailing `#N` and
  is not `APPLIED`/`DISMISSED`, and exits 1 when any. `all` (the default) checks the retros under
  `build-n4-module-kit/retros/` and `mcp-n4-kit/retros/` whose `review-status` is `pending`: a `folded` retro is
  history whose deltas the fold audit already cites or defers, so the 470+ folded retros never turn main red (only
  their open rows count, see below). A retro named on the command line is checked whatever its status. To clear a
  failure, run `--apply --write-back` on the retro where `gh` is set up, or mark the row `APPLIED`/`DISMISSED`.

- **Folded retros: only the open rows.** The filer and `--check-unlinked` skip every row of a `folded` retro (counted
  as `skipped (history)`, never filed) except the rows whose delta cell starts with `OPEN`, `DEFERRED` or `PARTLY
  APPLIED` (bold allowed): those deltas are still open, so they are filed and checked like the rows of a pending retro,
  and `--check-unlinked all` fails until each ends in `#N`. This holds for a folded retro named on the command line too.

- **Which rows.** The rows of a retro's delta table (`## Proposed kit deltas`, `## Deltas`, ...) whose target is
  `mcp-n4` or `build-n4-module`: an explicit name (`mcp-n4`, `n4_*` tool, `build-n4-module`) wins, then the kit words
  (`kit`, `toolbelt`, `BUILD-LOOP`, `go/internal`) unless the row is about the research kit; `--area` overrides,
  `--only <id>` picks rows. An `APPLIED`/`DISMISSED` row is skipped; a row that already ends in `#N` is tracked and
  skipped. An unfilled `<placeholder>` row of a `new-retro.sh` stub is not a delta yet and is skipped too.
- **Issue shape.** Title `<area>: <delta summary>` (at most 100 characters); body with the delta, its target and
  evidence, `**Source:** retro <stem> Δ<id>` and the hidden marker `<!-- retro-delta: <stem> Δ<id> -->`; labels
  `retro-delta` and `area:mcp-n4` / `area:build-n4-module` (created when missing).
- **Search before filing; one issue per root cause; extra sources become comments.** The marker is the exact key: an
  issue or a comment that carries it is `exists #N` (open or closed) and nothing is filed. Otherwise the tool also
  searches by meaning (`gh issue list --state all --search`, key terms: `n4_*` names, lint ids, `--options`, file
  names, the significant title words) and scores the candidates: a match at or above `--dup-threshold` (default 0.5)
  is a *probable duplicate*: not filed, and under `--apply` the new source is added as a comment on #N (`also proposed
  by retro <stem> Δ<id>`, with its marker, and the `retro-delta` label) and the row points at #N. A closed match is
  `already fixed in #N (closed)`: never reopened, commented the same way, counted as cited by the fold audit. Deltas
  of different retros in one run that describe the same change become ONE issue listing every source. `--new <id>`
  files a delta on its own despite a semantic match (never past an exact marker).
- **Nothing client-named reaches GitHub.** Before any search or create, every title, body and comment is checked
  against the private denylist (`$NIAGARA_CLIENT_DENYLIST`, default `~/.config/niagara-private/client-denylist.txt`,
  the client guard's format); a hit refuses that issue, exit 1, naming the field and the rule number only. `--apply`
  without a denylist on the machine refuses (exit 3). A retro outside the kit is named by `--alias <stem>=<ALIAS>`
  (required: the stem never leaves the machine); for it the tool prints `mapping: <ALIAS> Δ<id> -> #N` and never
  rewrites the file. `--write-back` rewrites only retros under `build-n4-module-kit/retros/`.
- **The fold audit follows the issue.** `toolbelt/sweep-fold-audit.sh --deltas-since` counts a delta row that ends in
  `#N` as cited when issue #N is closed; gh unreachable prints `fold-audit: UNVERIFIED ...` and the delta stays
  uncited, never passes silently. CI never calls gh unless a row carries a `#N`.
- **Retros outside the kit.** `sweep-fold-audit.sh --external-root <dir>` (repeatable; or `root <dir>` lines in
  `build-n4-module-kit/fold-roots.conf`, absent by default and local-only, with `alias <stem>=<ALIAS>` lines) also
  audits the retros of other projects that name `mcp-n4` / `build-n4-module`: each uncited delta prints as
  `fold-audit: WARN external <ALIAS> Δ<id> not cited` (the alias; a retro with no alias is named
  `root<N>-retro<K>` by position, never by its stem, with a WARN asking for one), and is cited by
  `[ev: retro <ALIAS> Δ<id>]`, `[deferred: retro <ALIAS> Δ<id>]` or a closed issue carrying its marker. CI never
  configures an external root.
- **No external root, but research retros wait.** With no `--external-root` and no `root` line, the audit looks for
  `niagara-research/retros` in `$HOME`, beside the repository and beside the kit. When it holds a retro with a pending
  mcp-n4 / build-n4-module delta, the report says so, never a silent zero: `fold-audit: DEGRADED
  external-roots-unconfigured: niagara-research/retros has <R> retro(s) with <D> pending kit delta(s); not audited ...`
  (it fails `--strict`). List that directory in the local `fold-roots.conf` to audit it.

---

## 7. Content boundary (CLAUDE.md vs CONTRIBUTING.md vs README.md)

| Topic | README.md | CLAUDE.md | CONTRIBUTING.md |
|-------|-----------|-----------|-----------------|
| What the repo is + quick-start | Primary | — | — |
| Repo layout | Primary | — | — |
| Versioning pointer (1-line link to CHANGELOG) | Primary | — | — |
| Deploy decision rules (when to use ng-deploy.sh) | — | Primary | — |
| Agent invariants (build → prechecks → verify → gate → backup → copy) | — | Primary | — |
| When to bump version (rule) | — | One-liner + pointer | — |
| How to bump version (recipe) | — | — | Primary (§5) |
| TDD requirement for `scripts/*.sh` | — | One-liner + pointer | Primary (§2) |
| KB topic authoring rules | — | — | Primary (§3) |
| Bats + shellcheck install commands | — | Primary (§5 install) | Pointer back |
| Bats + shellcheck run commands | — | Primary (§5 run) | Pointer back |
| Conventional commits + no-AI-attribution rule | — | Pointer to `~/.claude/CLAUDE.md` | Primary (§6) |
| Pre-commit checklist | — | — | Primary (§6) |
| Engram `topic_key` conventions | — | Primary (§6) | — |
| Cross-project search hints | — | Primary (§7) | — |
| Code of conduct, external-contributor docs | — | — | Deferred (solo scope) |

**Duplication rule**: never duplicate policy. Only duplicate one-liners as pointers.

---

## 8. Workflow & limitations (current solo phase)

- **GitHub remote + PR workflow (active)**. `origin` = github.com/angeles725/niagara-tools.
  Changes land as pull requests, not direct commits to `main`: branch off `main` → open a PR
  (`gh pr create --base main`) → merge **ff-only / rebase** (no squash, no merge commits — keep a
  linear history). Tags (§5 step 6) are pushed with `git push --tags` after the release commit is on
  `main`.
- **Land only the reviewed SHA.** A landing script checks the `git push` exit status itself (never through a pipe
  without `pipefail`), verifies that `origin/<branch>` equals the reviewed local SHA before it opens or merges the
  PR, and merges with `gh pr merge --match-head-commit <reviewed SHA>`. Review evidence is bound to one SHA;
  merging any other head merges unreviewed code. Incident 2026-10-22: a helper piped `git push` through
  `grep | tail`, a rejected non-fast-forward push looked successful, and PR #346 merged the stale remote head, WIP
  commit 79ca5a2, with CI green. `[ev: retro truth-audit Δ5]`
- **Merge with `scripts/merge-when-green.sh <pr> [--rebase|--squash|--merge]`** (default `--rebase`), never a
  hand-written wait loop. It refuses a draft (exit 4) and a branch that lacks the current base (exit 5: rebase,
  push, run it again), waits for the check runs of the exact head commit (a head that moves while it waits is
  exit 6), re-runs once a check that failed on a transient download error (a 429, a 5xx, a reset connection),
  reports any other failed check with the last lines of its log (exit 1), and merges with
  `gh pr merge --match-head-commit <sha>`. Every gh error is printed and a network error (`dial tcp ...: network
  is unreachable`) is retried up to `--retries` (3) times, none starting past `--timeout` while the checks run (the
  merge call and its state reads keep their retries); after the merge call the PR state, read up to 1+`--retries`
  times (once when GitHub refused a merge sent once; other refusals get every read), decides: MERGED at the checked
  head is exit 0 with its merge commit, whatever the call returned (8 when gh pr merge failed and the PR is still
  open; 9 when the call returned but the PR is still OPEN, as with a merge queue or auto-merge, or its state could
  not be read: check it by hand; 10 when every send of the merge call failed on a network error and the PR is
  still OPEN: GitHub refused nothing, run it again; 6 when the PR is CLOSED after the call; 7 on timeout). It runs
  under bash and zsh.
  Open pull requests as ready, not draft: CI runs on drafts too, so a defect only CI's pinned tools catch shows up
  before the merge turn.
- **Give `git push` at least 5 minutes, never pipe it, and read the remote after a timeout.** The pre-push gate
  (`.githooks/pre-push`: client guard, citation gate, `ci-local.sh --changed`, changelog gate, retro gate) took about two
  minutes on the host that reported it, and the first push in a worktree also builds `go/bin/pre-push` and the tools it
  calls. The hook prints `pre-push: <stage> <seconds>s` after each stage and `pre-push: total <seconds>s` at the end
  (stderr), so a run sizes the budget of your host. A wrapper that kills the push mid-hook cannot tell whether the ref
  landed: after a timeout read `git ls-remote origin <branch>` and compare it with the local sha before retrying.
  `scripts/land.sh <remote> <branch> [--timeout <seconds>]` does both: a bounded push (default 300 s, `$PUSH_TIMEOUT`),
  its own exit status when the push or the gate fails, and after a timeout the remote read (exit 0 when the remote has the
  local sha, 124 when it does not). `[ev: issue #1496]`
- **Gate the whole landing range.** Before it pushes, a landing script checks review coverage of every non-merge
  commit in `origin/main..<branch>`, not only the SHAs passed on this call: each one has an acknowledged review run,
  or is declared unreviewed and named in the PR body. A review-only mode may review without pushing. A commit
  outside the reviewed SHAs (79ca5a2 in the #346 incident) lands unreviewed otherwise. `[ev: retro truth-audit Δ10]`
- **Settle a testable review claim by running it.** A reviewer claim that can be disproved by running a test at
  the exact reviewed SHA is answered with that command and its output (in the PR body and any review disposition),
  not argued. Example: a BLOCKER on 5b8eac9 said BSC4 fails because the bash scan is unchanged; the `.sh` is the
  `n4lint` wrapper since c15f6cd, and `bats -f BSC tests/lint-bql-string-concat.bats` at 5b8eac9 is 7/7.
  `[ev: retro truth-audit Δ6]`
- **Prove a dead-code deletion mechanically.** A deletion-only commit that removes the old bash body after a Go
  wrapper's `exec` tail draws inconclusive review findings; prove it with the no-code-after-exec check
  (`bats -f GWS4 tests/go-wrapper-symlink.bats`: no non-comment line and no leftover `disable=SC2093` below the
  first top-level `exec`) and cite its output, instead of arguing. `[ev: retro truth-audit Δ7]`
- **No automated check that flag-surface changes bump VERSION**. Enforced by §1 step 4 + §6
  checklist + agent discipline. Future: a pre-commit hook.
- **CI active** (`ci.yml`, since Campaign 5): GitHub Actions on `origin` runs shellcheck + bats + sweep on every push and PR — server-side, un-bypassable complement to the opt-in client hook. **Pin every tool the CI gate depends on** (shellcheck version, Java version, junit sha256); an unpinned tool drifts newer on the runner and turns green→red with no code change. [ev: retro ci-server-side-enforcement] (K10/A10)

---

## 9. SDD ledger discipline

- **One active attempt per change** regardless of work-unit label: the ledger is serial — a new acquire blocks while a prior attempt for the same change is open. [ev: retro campaign7-retro-fold]
- **Evidence goal = one short line:** `--evidence-goal` must be a single terse sentence parseable at a glance.
- **Inventory sha from the error, not cached:** the untracked inventory sha changes whenever files appear; always read it from the error output, never from a prior run.
- **Doc-store commits early or budget sized to content:** a large openspec commit blows a code-sized `--max-changed-lines` budget; commit docs early or pass a budget that matches the PR's real content. [ev: retro campaign6-close-process-meta-lessons]
- **Two independent reads for every research fold:** author fidelity read + a mechanical gate with verbatim spot-checks of each correction — one read cannot catch what two can. [ev: retro campaign6-research-fold] [ev: retro campaign6-close-process-meta-lessons] [ev: retro campaign7-retro-fold]
