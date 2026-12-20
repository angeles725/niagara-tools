# Engineering rules for NEXT

Keep Stable available. Compare a change against a pinned revision before recommending it. A passing experiment
is not permission to replace an installed skill, deploy, or publish.
[Source: MASTER-GOAL, final deliverable](MASTER-GOAL.md#final-deliverable).

External references `PERFORMANCE.md` and `CONTEXT-ENGINEERING.md` are in `~/niagara-research/docs/n4-ecosystem/`,
not in this repository. Read revision `54fe299a928f779db5160b0a3d73bb9c6c14fef0` without switching branches
([checkout instructions](SESSION-HANDOFF.md#recover-evidence-selectively)).
The repository implementation governs actual limits; an experiment is not a new CI policy.

## Build Go without measuring the wrong thing

- Reuse the existing Go command and its wrapper. Do not add a second implementation, cache or dispatcher to avoid one
  build. The wrapper keys shared binaries by source content, including embedded assets. A hit is not a compilation.
  Sources: [Architecture](MASTER-GOAL.md#before-adding-anything) · [go-tool.sh](../../go/go-tool.sh#L8-L32).
- Work from `go/`. Test the changed packages first. Keep `gofmt`, `go vet ./...`, uncached external-tool tests and the
  full applicable gates before delivery. Do not use a cached pass to certify changed subprocess inputs. Sources:
  [Contributing §2.2–2.3](../../CONTRIBUTING.md#L116-L205) · [CI](../../.github/workflows/ci.yml#L64-L78).
- Start with one build. If memory is tight, try `GOMAXPROCS=2 GOMEMLIMIT=512MiB go build -p 2 ./cmd/...` for that
  invocation. The memory target is soft and per process. Never set global `GOFLAGS`; `-trimpath` can break tests that
  find fixtures using source paths. Sources: [Contributing §2.3](../../CONTRIBUTING.md#L174-L205).
- Leave shared Git hooks and ordinary Git caches alone. Use a separate private HOME, XDG, temporary, Go and Gradle
  directory for each measured side. Never purge a shared cache to simulate cold starts. The existing trim defaults are
  seven days and 15 decimal GB for Go; binary entries age separately. Sources:
  [Isolation policy](ISOLATION-POLICY.md#which-caches-can-be-shared) ·
  [trim policy](../../scripts/gocache-trim.sh#L2-L23).
- Use the same toolchain, flags and inputs. Alternate order, report cold and warm wall time separately, and measure
  cache bytes before and after each build. Report binary bytes apart from cache growth. Check output equivalence before
  interpreting speed. Sources: `PERFORMANCE.md:16–19` ·
  [comparison record and P4](ACCEPTANCE-CRITERIA.md#comparison-record) ·
  [measurement request S2](../../odd/tasks/next-engineering-rules.md#specs).

Use `GOTOOLCHAIN=local GOPROXY=off` for offline builds. Add `-trimpath -buildvcs=false` to both sides of a
path-independent timing trial. Do not assume all runners already use both flags: [dispatch](../dispatch.py#L319-L343)
uses `-buildvcs=false`; [pure timing](../pure_timing.py#L266-L285) explicitly uses both. Neither flag isolates the
network. Dispatch enables `N4KIT_CHECK=1` to test the two guides and the exit table. A local package test without
that variable is not proof that these checks ran. Do not transfer build flags to the whole test suite: the
[exit-table test](../../go/internal/n4kit/exitcodes_test.go#L51-L55) uses the source path from `runtime.Caller`.
This file is identical in Stable `2dfa6344b` and NEXT `fdee9c86e` (Git blob `7fbd091db`). The `-trimpath` failure
was reproduced on NEXT before and after the guide move, not retested on Stable.

Let `go/go-tool.sh` populate `${XDG_CACHE_HOME:-$HOME/.cache}/niagara-tools/bin/<srchash>/` on demand. Do not
manually copy or rebuild shared binaries. Count new keys per commit and binaries actually built separately.
Keys include non-test inputs outside `bin/` and `testdata/`; a new key need not result in a populated directory.
The merge hook checks whether trimming is due at most daily. The 15 GB limit applies to `GOCACHE`, not to every
binary directory. Sources: [hash and build](../../go/go-tool.sh#L37-L69) · [publication](../../go/go-tool.sh#L106-L124)
· [merge hook](../../.githooks/post-merge#L61-L74) · [cache policy](../../scripts/gocache-trim.sh#L8-L22).

Before proposing another optimization, review the shipped results: shared builds [#1542](../../go/go-tool.sh#L22-L29),
Bats prebuild and measured shards (`4a041e61b`, `a5d03a796`), lint sidecar reuse (`0b7953878`), incremental CI
(`d0b1a6f10`, `28dae3358`) and short-lived JVMs (`ce4bf4c9d`). Compare the same work, not an omitted gate.
Source: [reuse first](MASTER-GOAL.md#before-adding-anything) and the listed Git revisions.

### Reuse the improvements already in Stable

- Prioritize `build-n4-module` before MCP-N4. Map the owner and tests before optimizing. Preserve every check.
  Time comparable work in alternating pairs (A/B then B/A); collect CPU, RSS, elapsed time, storage and context.
  Separate observations from causal claims. Sources: `niagara-research` #23727, #23699 and the
  [historical baseline](COMPARISON.md#historical-reference-not-next-gains).
- In a launcher Bats suite, use `go_tool_bin_once` in `setup_file`. Keep HOME and cache roots stable within a run.
  Do not replace the exclusive owner marker with a successful `mkdir`: two callers reported success in hosted CI.
  Sources: [shared prebuild](../../tests/helpers/prebuild.bash#L6-L36), #1724–1725 (`ca6913352`), #1726 (`23a679865`).
- Check that a timing fake can execute its delay under the test PATH. Assert exit and streams; do not hide failure
  with `|| true`. An archive of HEAD checks committed fixtures, not local edits. Use hosted timing evidence rather
  than WSL timings for shard weights. Sources: [test discipline](../../CONTRIBUTING.md#L83-L93), `niagara-research`
  #23707 and #23699, and [shard checks](../../.github/workflows/ci.yml#L100-L115).
- For ordered, timestamped TAP, match the exact file order and test counts to output boundaries. Do not infer
  per-file runtime from buffered parallel output, retries or missing timestamps. WSL host-wide `lsof` distorted
  earlier tests; the current preflight suite stubs it. Sources: [preflight](../../tests/preflight.bats#L10-L12)
  · [test setup](../../tests/preflight.bats#L62-L68) · `niagara-research` execution-performance, M:74 and M:241.
- For actual Niagara acceptance, use real JDK 8 and the target's own compatible wrapper and plugin, never global
  Gradle. Keep personal signing settings out of fixtures. A Linux build and installation of the signed JARs into the
  matching version are separate decisions. Stub timings on JDK 21 prove neither. Sources: `niagara-research` #23727,
  #23722 and [4.15 build](GRADLE-415.md#L13-L28).

## Budget the lab separately from the host

Before a heavy run, check `df -B1 /mnt/c .` on WSL. A large free space reading inside Linux does not guarantee
space on the Windows volume hosting its virtual disk. A previous 96% host reading blocked pre-push (exit 4);
clearing the Linux Go cache did not immediately return that space to Windows. Do not compact a running WSL disk.
Sources: `niagara-research` #23292 and #17528; [isolation policy](ISOLATION-POLICY.md).

- Record each run's allocated footprint with `du -x -B1 -s` once writers stop. Count shared hardlinks once in a
  combined inventory. Distinguish retained bytes from peak usage, cumulative writes and growth of the host image.
  A disappearing temporary file invalidates a live total. See the [paired campaign](COMPARISON.md).
- Reuse verified inputs for the same pair, toolchain and flags when the test allows it. Keep writable copies
  separate. A reused cache is not a cold sample. Keep isolated trials out of the shared binary cache.
- Preserve cited evidence and the two newest runs of each type. The [retention preview](LAB-RETENTION.md) binds
  paths and allocated bytes to a plan ID. The ID is not approval. Present the paths and decimal GB per type before
  any historical cleanup. The [results-only inventory](LAB-RETENTION.md) can list regenerable files inside cited
  runs; never discard their evidence. Neither past exception changes the seven-day policy.
- The [NEXT guard](../lab_space.py) requires 60,000,000,000 available bytes on `/mnt/c` (60 decimal GB; equality
  passes). It runs before heavy comparisons, Java fixture preparation and the NEXT-only CI host check. It does
  not replace the shared host budget. Confirm real toolchain behavior in addition to synthetic tests.

The `niagara-research` storage review proposed a 5 GB lab target. It is not a current CI limit. A size cap in
addition to age for shared binaries and host disk compaction remain separate proposals.

## Keep files small by responsibility

The historical warning at 200 and failure at 300 (`f345f2879`, #972) were superseded by the debt-list check
(`0f611c865`, #982). Apply the current limits below.

- Aim for **at most 200 lines** per production Go file. From 201 to 400, an entry in the debt list needs a reason
  and a ceiling. Above 400 only exact, pre-existing exceptions are allowed; never add or grow one. Lower the recorded
  count when such a file shrinks. Remove an entry at 200 or below. Split by responsibility, not arbitrary line ranges.
  [Source: filesize rules](../../go/README.md#filesize) ·
  [implementation](../../go/internal/filesize/filesize.go#L1-L30).
- Run `cd go && go test -count=1 ./internal/filesize`. Count production code separately from tests, generated files,
  ignored paths and fixtures. The covered shell and JS scripts have a separate debt list. Do not raise limits to pass.
  [Source: file selection](../../go/internal/filesize/filesize.go#L92-L155) ·
  [script scope](../../go/internal/filesize/scripts.go#L13-L32).
- Keep new documentation within 120 characters per line. Respect the card-width exceptions and shrink-only
  per-file baseline. Never raise it to pass. After wrapping, verify the excerpts the selector actually returns.
  Sources: [width check](../../go/internal/cardwidth/cardwidth.go#L20-L36) ·
  [baseline test](../../go/internal/cardwidth/cardwidth_test.go#L125) · [selector contract](CONTEXT.md).

- Prefer a split over new debt. Keep review units near 400 authored changes (additions plus deletions), with tests
  and documentation. Local PR size is advisory; CI enforces its own gate. The frozen range alone has 10,970 raw
  changed lines. Plan a chain of reviewable PRs before proposing publication, not one oversized PR.
  Sources: [size calculation](../../scripts/pr-size.sh#L1-L31) ·
  [local gate](../../scripts/lib/ci-local-gates.sh#L12-L16)
  · [CI gate](../../.github/workflows/pr-size.yml#L1-L10) · [method](../../build-n4-module-kit/METHODOLOGY.md#L170).

## Count tokens once

- Keep MCP-N4 disabled and deferred between uses. The operator enables it with `/mcp` only for a live task and
  disables it again afterward. Offline testing does not retire MCP-N4. Select the smallest useful
  `--tools` profile; shorten descriptions and use `n4_help` for detail. The kit reports 77,150 bytes read-only,
  123,805 with writes and 3,497–22,026 per individual read profile after #1543. These are bytes, not billed tokens.
  Sources: [profiles and budgets](../../mcp-n4-kit/README.md#L301-L342) ·
  [size test](../../go/internal/mcpn4/registry/size_test.go)
  · `niagara-research` decision #23663. That historical report observed session starts of 320–416k tokens with four
  direct servers versus about 83k with servers off. It is not a result of this campaign or a current settings check.
- Batch MCP-N4 updates at a separately authorized live checkpoint; back up the old binary and smoke-test after
  restart rather than installing after each merge. This is not an installation instruction for offline runs.
  Source: `niagara-research` #23663, operator policy.
- Record skill, card, lint-index and schema bytes separately. Distinguish bytes available, actually loaded and
  truncated. Attribute system instructions, tool schemas and injected cards only when measured; they can already
  be included in input. Do not add them twice. Source: `CONTEXT-ENGINEERING.md:53–57` · [review accounting](METRICS.md).
- Load the smallest cited evidence that answers the question. Check omitted sources and incomplete excerpts. Report
  bytes as bytes, never as measured model tokens. [Source: context selection](CONTEXT.md) ·
  [agent trial](AGENT-TRIAL.md).
- Count each terminal model call once by request ID, including the parent, children, retries and compactions.
  Normalize the provider's cache semantics: add exclusive buckets once, never add included cache tokens or
  reasoning already in output. Reconcile request totals independently. Record counters, not prompts. Keep
  estimated costs distinct from billing. Missing counters are `null`, not zero.
  Sources: `CONTEXT-ENGINEERING.md:53–56` · [metric contract](METRICS.md#report) · [attribution](ATTRIBUTION.md).
- Compare median tokens **per accepted task**, keeping failed trials in total spend. Report sample size, range,
  latency, recovery and missed checks. A lower parent count alone proves nothing. No savings percentage without
  comparable quality and a complete nonzero baseline. Source: `CONTEXT-ENGINEERING.md:57`.
- Future telemetry requires a verified private agent directory. A private HOME or `--no-session` alone is
  insufficient. When success and safeguards are equivalent, prefer lower measured context use. Do not inspect
  private sessions or change Pi settings to fill a missing measurement.
  [Source: isolation policy](ISOLATION-POLICY.md#which-caches-can-be-shared).
- For this MinimalDash pilot only, compare median time and median tokens separately against **1.10 × Stable** at
  equal or better quality. If either measurement is missing the efficiency verdict is inconclusive.
  [Source: selected pilot and margin, S3](../../odd/tasks/next-engineering-rules.md#specs).

## Make the comparison reviewable

1. For behavior changes, reproduce first. Start with a failing test per rule, observe it pass after the fix and
   update affected usage, help and documentation. For shared behavior, run a before/after differential. No simulated
   RED for passive docs: verify references and examples instead. Sources: [TDD](../../CONTRIBUTING.md#L25-L46)
   · [command contracts](../../CONTRIBUTING.md#L130-L152) · [P5](ACCEPTANCE-CRITERIA.md#p5--cli-evolution).
2. Build the Niagara fixture with Java 8 and its Gradle 7.6 wrapper. Keep the normal build, signature and verification
   gates. Sources: [skill](../../build-n4-module-kit/skill/SKILL.md#L72-L78) · [4.15 recipe](GRADLE-415.md#L13-L28).
3. Freeze both commits. Export only approved code, guides and tests. Run the public interfaces with matching inputs;
   do not import engine logic into the independent comparator. Never stage files during status sampling.
   [Source: S4](../../odd/tasks/next-engineering-rules.md#specs) · [black-box rule](CI-LOCAL.md#black-box-rule) ·
   [isolation](ISOLATION-POLICY.md).
4. Compare exit, stdout, stderr and effects. Include deliberately bad inputs. A timeout is not equality. Record the
   exact scenario, failures, exclusions and evidence path. `--changed` is not the full workflow or the NEXT comparison.
   [Source: workload contract](WORKLOADS.md) · [local CI](CI-LOCAL.md) · [acceptance criteria](ACCEPTANCE-CRITERIA.md).
5. Run `scripts/ci-local.sh --changed` for the intended range before closure. Before any separately authorized push,
   use a clean checkout while [#1753](https://github.com/angeles725/niagara-tools/issues/1753) remains unresolved.
   Keep client, citation, CI lint, changelog and continuity/retro gates; never bypass hooks with `--no-verify`.
   Inspect the per-stage timings to locate slow checks. Sources: [pre-push](../../.githooks/pre-push#L16-L44)
   · [CI scope](CI-LOCAL.md).
6. Keep test data offline unless a separate authorization names the live operation. A restored configuration file is not
   a booted station. A shared failure is still a failure, even when it is not a regression.
   [Source: offline restore](MINIMALDASH-LIVE-415.md) · [decision criteria](ACCEPTANCE-CRITERIA.md).

7. Use private lab paths rather than host `/tmp`, installed binaries, shared settings or Stable for test writes.
   Record verified claims with file and line references or a reproducible run ID. Name genuine blockers and continue
   independent work. Sources: [isolation](ISOLATION-POLICY.md) ·
   [execution agreement](MASTER-GOAL.md#execution-agreement).

## Decide by capability

Use the same tracked paths on each side for common operations; report NEXT-only assets separately. Generate the
[lint index](../../go/internal/kitstate/kitstate.go#L28-L48) from each revision, then pair each entry with a real
negative test result. Flag missing fixtures. Do not use an old lint count or a test name as proof of detection.

In offline restore checks, compare saved handles and `bognav` diffs with `NIAGARA_CACHE_DIR=off`. Inspect stored
slots with `--no-defaults`. Check `src_resolved` on links; `--dangling --src` checks target declarations. Interpret
exit 1 by command, not as automatic proof of failure. Source: `niagara-research` station card
`tools/hooks/cards/niagara-tools-station.md:25–48` and the installed `bognav --help`.

Report Stable, NEXT, difference, verdict and evidence. A replacement recommendation requires no functional or
isolation regressions, no lost negative detections, at least equal task success across three or more attempts per
side, and time and tokens within the declared margins. Missing critical evidence means no adoption recommendation.
Sources: [acceptance criteria](ACCEPTANCE-CRITERIA.md) · [pilot terms](../../odd/tasks/next-engineering-rules.md#specs).
See the [paired results](COMPARISON.md) for measurements and limitations, not new defaults.
