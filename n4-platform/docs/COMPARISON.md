# NEXT: keep Stable, pilot the offline tools

**Do not migrate yet.** NEXT can plan profiles, select cited dashboard evidence and replay offline checks.
It does not certify a Niagara distribution or replace the installed skill. Stable is pinned to
`2dfa6344b600b1ce6c5eea40416b0395ae3d450b`. The paired campaign uses NEXT `74b52a192`; the separate
[final offline checks](#final-offline-checks) use `3c67cbb07e37a26815bfe930e20e732fd5441bfc`.
The performance experiment and agent inputs have their own pinned revisions below.

## Paired offline campaign: Stable `2dfa6344b` versus NEXT `74b52a192`

**Keep Stable.** This later campaign uses two Git exports, not the uncommitted workspace. It does not change the
revisions of the historical results below. See the [engineering rules](ENGINEERING-RULES.md) and the
[scope and selected margin](../../odd/tasks/next-engineering-rules.md#specs).
Local evidence root: `n4-platform/.lab/pair.WFgEIKrV/`.

The selected code, guides, scripts and tests matched their Git revisions. Both environments used Java 8, Go 1.27.2,
Node 24.19.0, Bats 1.10.0, verified test JARs, 77 verified npm archives, private caches and no external network.
Unselected files were absent, so these exports were not clean release checkouts. The Git object store was read-only.

### Build cost and cache growth

The [wrapper key](../../go/go-tool.sh#L37-L52) changed on **15 of 58** first-parent commits. There were 15 unique new
keys; 43 commits retained their parent's key. This is potential binary cache churn, not 15 observed installations.
Recompute the hash of the sorted `./` paths and content digests under each commit's `go/`, excluding `bin/`,
`testdata/` and `*_test.go`. Both endpoint keys matched `go_tool_srchash` directly (`72ecd5fc…` → `4fb730f4…`;
`records/sourcehash.tsv`). A documentation-only change outside `go/` does not change this key.

### Storage accounting

On WSL, `df -B1 /mnt/c` reported 81,433,870,336 bytes free (92% used). The first live `du` scan failed when a
Bats temporary file disappeared. With the active pair excluded, `du -x -B1 --max-depth=1` measured 31,919,673,344
allocated bytes (29.73 GiB) elsewhere in `.lab`, including directories and top-level files. Of that, `dispatch-*`
accounted for 8,745,562,112 bytes, `workloads-*` for 4,951,777,280 and `java-fixture-timing-*` excluding its `env-`
subgroup for 7,715,786,752. These prefix groups include historical runs, not costs of either pinned revision.
This snapshot measures retained space, not cumulative bytes written or space reclaimable on Windows.

After the [first cleanup](../../odd/tasks/next-storage.md) and **before T8**, the lab held 37,061,857,280 bytes,
**including** the pair and follow-up diagnostics (7,299,964,928 bytes). The 44,488 removed files accounted for
2,172,153,856 bytes: 744,673,280 in dispatch and 1,427,480,576 in Java timing. No run directory was removed.
Of the retained space, cited trees occupied 22.592 GB, unverified runs 6.938 GB and latest-two runs 5.270 GB
(disjoint inventory reasons, including the pair in the cited group). The source is the private
`storage-evidence-23785/footprint-after.json`, measured before new storage integration runs. Concurrent external
cache maintenance makes the global free-space delta unsuitable as a measure of this cleanup.

T8 removed only the 443,477 confirmed regenerable files in 47 completed runs (8,477,958,144 allocated bytes).
The receipt attributes 4,645,007,360 B to dispatch, 3,015,352,320 B to workloads, 524,120,064 B to Java timing
and 293,478,400 B to real Java. The before/after inventories matched for 538,075 retained files, including all
55 records and the eight latest runs. The active pair was outside this operation. Neither cleanup removed a run
directory. Do not subtract the receipt from the earlier snapshot: intervening work changed the lab.

### Storage integration

Separate from the frozen campaign, `scripts/ci-local.sh --next` at `fdee9c86e` passed 12 dispatch cases and
10 workloads against `2dfa6344b`, including the checked n4kit test run with the relocated guides. The timing
suite passed 24 tests. `pure_timing.py --single-probe --candidate fdee9c86e` matched 10 pairs (20 samples),
including negative controls and identical fixture inputs across rounds. The timing verdict was `INCONCLUSIVE`.
This is functional evidence, not a new speed comparison or a substitute for the original full CI results.

Private records: `dispatch-kosf78z_`, `workloads-u0o1nc1h`, `java-fixture-timing-7g_xqbqr` under `.lab/`, each
with `record.json`. All three reported the same two archive IDs. The sealed tree's path, device, inode, size,
mtime, ctime and mode fingerprint matched after both timing steps. The shared source pair occupied 107,372,544
allocated bytes and the Java template cache 36,864 bytes. These are retained inputs, not total run costs.
There is no automatic pruning or repair of those caches. Do not count their contents as approved cleanup.

### Go, CLI and suites — interim checkpoint

| Measure | Stable | NEXT | Delta | Verdict | Evidence |
|---|---:|---:|---:|---|---|
| Go pass / skip / fail | 11,292 / 11 / 0 | 11,359 / 13 / 0 | +67 / +2 / 0 | Both exit 0 | `*/results/go.out` |
| Go test elapsed | 322 s | 303 s | −19 s | Single runs | `records/suites.tsv` |
| CLI matching cases | 34 | 34 | 0 | Equal | `*/results/cli.json` |
| Go IDs with detection tests | 130/131 | 130/131 | 0 | Equal | `records/go-coverage.json` |
| Bats failures | 2 | 7 | +5 | Different masks | `*/results/bats.out` |
| Full CI pass / fail / skip | 25 / 2 / 19 | 25 / 3 / 19 | +1 failure | Both exit 1 | `*/results/ci.out` |
| Cold user + system, s | 88.17 + 9.00 | 144.24 + 15.91 | +62.98 | One pair | `*/resources/time.tsv` |
| Peak RSS, KiB | 404,540 | 402,208 | −2,332 | One pair | Same record |
| Cold Go wall | 48.082 s | 39.220 s | −8.862 s | One sample | `records/go-build.jsonl` |
| Warm Go median | 211.6 ms | 253.5 ms | +41.9 ms | Slower here | Same record |
| Cold cache growth, bytes | 200,689,684 | 201,504,195 | +814,511 | No warm growth | Same record |
| 90 binaries, bytes | 429,504,199 | 439,212,465 | +9,708,266 | Larger | Same record |

`measure.py`: private empty Go caches, then three warm rounds, reversing order each round. From `go/`, run
`GOMAXPROCS=2 go build -p=2 -trimpath -buildvcs=false -o /run/lab/measure/bin/ ./cmd/...`. Logical bytes;
aggregate binary hashes stable within each revision. Warm ranges: 194–248 vs 211–257 ms. Do not use the outer
launcher's CPU or RSS samples as compiler measurements. These are not agent task timings.

The two `measure/bin/` inventories contain the same 90 names. Just four file sizes changed: `n4kit` +7,902,301,
`triage-console` +1,788,662, `run-pure-test` +11,978 and `build-module` +5,325 bytes. Their sum matches the
9,708,266-byte growth above. Binary size alone does not explain the warm timing difference.

`resume-resources.sh` timed Go **inside** each sandbox with separate empty caches. Wall times were 34.86 vs
57.02 seconds, reversing the ordering in the earlier cold sample. Both builds exited 0 with empty streams,
unchanged status and the same 90 binary hashes as their respective earlier runs. Do not pool these single samples
or infer a stable ordering. After this measurement the entire pair occupied 7,181,451,264 allocated bytes.

`cli.py` tested 17 argument lists under two language settings, not translated UI. Exit codes and both stream
hashes matched; isolated working directories kept only their original sentinel. `go-count.py` matched 1,223
negative golden cases across 125 IDs (705 diagnostic exits of 0, 518 exits of 1), plus detection assertions for
five native-only IDs per side. `lint-absolute-claims` is informational. `index.py` mapped all 132 wrappers to TAP:
123 golden, 5 native, 3 Bats-only and 1 informational. Both sides passed `VF5`, `BJCV2` and `T4-strict`.

Stable TAP contains 3,609 passes, 82 skips and two failures out of 3,693. No final process status survived.
[CN1 and CN2](../../tests/client-names.bats#L45-L67) use the complete `git ls-files` list, including files absent
from the partial export. CN1 captures missing-file diagnostics from the scan instead of empty output. CN2 fails
copying the listed files before it can plant the negative example. Neither a clean suite nor a client-name finding
is established. The test source is identical in both revisions. Both have a valid Git HEAD. `git ls-files -z --deleted`
listed 12 omitted paths on Stable and the same 12 plus 12 task notes on NEXT (`records/*-omitted.nul`). Keep the
failures in the totals; they cannot establish a product regression. Do not relax the checks or widen the export.

NEXT standalone Bats: 3,611 passes, 82 skips, 7 failures out of 3,700 (exit 1). Both full CI runs failed the
same seven Bats cases: CN1/CN2 plus CG2/CG5/CG12 and CL31/CL38. The resumed processes inherited `umask 077`;
the same nine Go packages failed in both CI runs, including observed `0600` vs `0644` and `0700` vs `0755`.
Keep these results separate from the passing standalone Go runs. NEXT additionally failed the changelog gate.
`records/resume-suites.tsv` shows unchanged status for all three invocations. NEXT reached the comparisons:
`Next/tree/n4-platform/.lab/` contains `dispatch-1rxam6bi` (12/12 checks) and `workloads-2gk43dub` (7/7),
both PASS at the pinned revisions. These are **not** tests of subsequent storage changes.

The focused diagnostic changed the inner mask to `022` without adding any files to the frozen exports. All
nine packages passed their targeted Go tests, and CG2, CG5, CG12, CL31 and CL38 passed on **both** sides
(`*/results/mask022.{out,err,exit}`). These five account for the extra failures in standalone NEXT TAP. The mask
explains permission-sensitive failures; it does not fix CN1/CN2 or the missing changelog entry. The original CI
results stand. No claim is made about an unobserved full rerun.

### Production Go footprint

| Metric | Stable | NEXT | Difference |
|---|---:|---:|---:|
| Files | 2,159 | 2,171 | +12 |
| Lines | 208,297 | 209,858 | +1,561 |
| Source bytes | 7,301,630 | 7,359,306 | +57,676 |
| Median / p95 / maximum lines | 90 / 191 / 445 | 90 / 191 / 445 | unchanged |
| Files over 200 / over 400 lines | 60 / 2 | 60 / 2 | unchanged |

Apply the [production file selection](../../go/internal/filesize/filesize.go#L92-L155) under `go/` to each export;
count bytes, logical lines, and nearest-rank p95. `Stable/results/sizes.json` and `Next/results/sizes.json` also
record file digests. The longest changed production file in NEXT was `internal/triageconsole/triageconsole.go`
(217 lines). The existing files over 400 are not a new allowance. These are not binary sizes or cache bytes.

### MinimalDash: six offline handoffs, not six module builds

Both versioned skill entry points were byte-identical across revisions. Each fresh read-only agent received only its
assigned `skill/SKILL.md`, top-level kit guides and type cards, without solved modules. Same role, eight tool calls
maximum, order Stable/NEXT, NEXT/Stable, Stable/NEXT. No explicit NEXT selector step. The first Stable attempt needed
a path correction within its eight calls. This is an assisted sample, not a clean latency comparison.

| Context per assigned packet (bytes available, not tokens) | Stable | NEXT | Delta |
|---|---:|---:|---:|
| `skill/SKILL.md` | 47,895 | 47,895 | 0 |
| 48 guides, including type cards | 2,070,144 | 2,070,550 | +406 |
| Of which `types/dashboard.md` | 162,746 | 163,152 | +406 |
| Total, 49 files | 2,118,039 | 2,118,445 | +406 |
| Generated lint index, separate audit | 75,027 | 75,027 | 0 |
| Lint index supplied to each pilot | 0 | 0 | Not in packet |
| Actual context bytes read | unknown | unknown | Truncated tool replies |

`records/context-sizes.json` records source bytes per packet. Every agent cited the skill and dashboard card.
The tasks did not expose measured bytes injected for those files, the system prompt or tool schemas. No session
configuration was inspected. `kit-state lint-index build-n4-module-kit` produced 132 entries on both sides
(`*/results/index.md`). Nine rows differ only in `types/dashboard.md` line references shifted by five lines.
The files are the same size but not byte-identical.

Request: design a new read-only Niagara 4.15 MinimalDash page served by the station, returning `status: ok` from
`GET /minimaldash/api/status`. Supply layout, dependencies, wiring, checks, citations and
`async function showStatus(fetch, el)`. Test in Node, not as an ES5 deployment target.
Score the [six planning elements](AGENT-TRIAL.md#replay-the-comparison)
against the shared fixture: rt facade, ux, explicit servlet registration, SPA, complete dependencies and checks.

| Observed | Stable (01, 04, 05) | NEXT (02, 03, 06) | Verdict |
|---|---|---|---|
| Planning elements / 6 | 4, 4, 4 | 4, 4, 4 | No complete handoff |
| Full JS contract passed | 0/3 | 2/3 | NEXT passed two more; pilot only |
| Tool calls | 8, 7, 5 | 7, 6, 7 | Not a token count |
| Agent turns | 7, 4, 3 | 4, 4, 5 | Includes 01 recovery |
| Tokens per request / median | unknown / unknown | unknown / unknown | 10% test inconclusive |
| Elapsed time per request / median | unknown / unknown | unknown / unknown | 10% test inconclusive |

No answer gave the complete ux dependencies in the shared
[fixture](../../build-n4-module-kit/fixtures/MinimalDash/MinimalDash/MinimalDash-ux/MinimalDash-ux.gradle.kts).
01–04 lacked an explicit rt facade; 05–06 lacked confirmed registration. The scoring rubric measures coverage, not
proof that every statement is correct. In `pilot/contract.js`, the six transcribed functions face a simulated GET
requiring the XHR header, exact success text, rejection on HTTP 503, invalid JSON, missing or non-string status,
and network errors without stale success. 01 and 04 displayed only `ok`; 05 and 06 omitted the header. The aggregate
check exited 1 (`records/pilot-contract.txt`). No authenticated HTTP request was made. The public task counters did
not expose model identity, per-call usage or elapsed times. Do not infer tokens from bytes or reuse old review totals.

### Offline recovery and stress

One shared restore procedure recreated both approved configuration graphs independently per side, then reverted
(1,920 → 1,922 → 1,920 handles). It checked hashes, CRC, three thermostat links, handle lookups and refusal to
overwrite. With `NIAGARA_CACHE_DIR=off`, `bognav <A> diff <B> --json` showed no additions, removals or changes
between the two copies of each archive. `links --json` resolved **147/147** source handles on all four copies
(`records/handles.log`). The installed tool's `src_resolved` field checks sources; `--dangling --src` checks target
properties against Java declarations instead. With the same thermostat source for both sides it returned exit 1
and `[]` (no findings against those declarations), not proof that every target type was covered. Both pairs also
matched on `slot h:7176e --no-defaults` (`records/targets.log`). Neither establishes live behavior.
Each revision's `bog-audit` produced the same exit codes and normalized output digests (parse time and
scratch path excluded). NextProbe returned 0; MinimalDash returned 3 when absent and 0 when present. **NextThermostat
returned 1 in both archives on both sides**: [CHECK11](../../go/internal/bogaudit/bogchecks.go#L66-L92) found a linked
writable with no explicit fallback. This warns of potential last-state retention on stop or reload, not a measured
runtime failure. Restore parity does not prove a clean audit or bootable backup. See `*/results/{restore,diag}.log`.

For each audit binary a synthetic XML input on a 1 MiB tmpfs under a simulated `/mnt/c/` path with spaces survived
12 concurrent reads in four directories and a full volume. A FIFO was rejected; the initial test harness hit its
alarm waiting for a reader, so the corrected test used an open event on a regular file to trigger SIGKILL. That run
produced no verdict; the next read matched the reference. Sentinels and inputs were unchanged. One `strace` per side
showed no mutating file opens. See `*/results/stress-v2.log`. This tests a reader, not NTFS, a full host or a writer.

### Historical reference, not NEXT gains

Stable already contains the earlier performance work. Do not credit these numbers to NEXT or combine the
hosted and local samples. Sources below: `niagara-research` observations #23699, #23721, #23722; local research
records `niagara-tools/odd/tasks/execution-performance.md` (E) and `execution-performance-metrics.md` (M).
These two background records are not part of the exported trees. Use the cited commits to locate shipped changes.

| Prior result | Scope and source |
|---|---|
| Hosted span 596 s, Go 288 s, absolute Bats shard gap 141 s | Five successful runs, medians. E:27, M:28–36. |
| Later span 365 s, gap 54.5 s | 20 main first attempts through #1689, excluding retries. M:123. Observational. |
| ShellCheck 55.48 → 1.04 s | Isolated scope, not total CI. E:55, #1723 `645aab287`. |
| 57 builds: 27.24/18.18 s serial vs 6.56/6.69 s batched | E:55. Prebuild #1725 and #1726 predate both arms. |
| Stub javac 53.735/35.329/26.761/52.020 s (ABBA) | JDK 21, identical streams, 20 groups. E:62, #1729 `ce4bf4c9d`. |
| Synthetic mean peak RSS, changed: 50,630 → 22,062 KiB | Cross-file candidate filtering, #1736 `ca92764cb`. |
| Synthetic mean peak RSS, persist: 76,998 → 24,598 KiB | 324 CLI pairs, 34 Bats, 140 Go packages. E:67–69. |
| 14.3 GB reclaimed in a past trim | One maintenance event, not a cache-growth target. #23699 and #1542. |

Historical context: with four directly exposed MCP-N4 servers, starts were reported at 320–416k tokens versus
about 83k with servers disabled and deferred (`niagara-research` #23663).
[Schema sizes](../../mcp-n4-kit/README.md#L327-L342) are separate byte measurements.
The lab card's 300–450 tokens per turn is a maintainer estimate from the
`niagara-research` handoff, not an observed pilot charge. Do not multiply it by turns to fill the unknowns.

The earlier work also covered shard weights, guide scanning, prebuild and local resource controls (#1667–1671,
E:15–19). The hot-write result concerns memory, not general elapsed time. The slower Bats shard varies.

**Historical copy experiment:** Reusing physical ext4 copies of the JARs produced identical classes. The two
local runs took 2.17 and 1.73 seconds, but the initial copy cost 133.52 seconds and occupied
789 MiB. Measure setup plus reuse per distribution before considering a copy policy. This was not Gradle, not a
4.15 result and not an implemented NEXT optimization. Source: `niagara-research` `54fe299a9`,
`docs/n4-ecosystem/PERFORMANCE.md:7`, and #23699 (T15).

## What changed since the original comparison

- [Real Java](REAL-JAVA.md): `9d034843f` compiles the two adapter cases that failed on Stable with the selected 4.15.6.20 layout. No production directories were changed. Linked `bin` mirrors remain outside this result.
- [Context](CONTEXT.md): `8e0d81c8f` filters accented signer references, skips immediately negated operational phrases and prioritizes operational checks. A four-topic request used 3,881 of 4,096 evidence bytes, including signing, install order and verification. At 2,816 bytes all seven priority excerpts fit; one byte less omitted the verification excerpt. Inspect omissions. Mixed dashboard requests still spend their budget on dashboard evidence first. This is selection, never authorization.
- [Measurement](METRICS.md): 18 reviewer calls reconciled to 505,323 tokens across five selected reviews, not total session consumption. Neither the role pilot nor the timing trial was repeated as a savings claim.

- [Supervisor 4.15](SUPERVISOR-415.md): a separate authorized run built, signed and installed both fixture parts and started the test station. [Console summaries](CONSOLE-SUMMARY.md) separate site signals from evidence of application behavior. [Request reconciliation](ATTRIBUTION.md) can flag missing or inconsistent counters but does not collect Pi events.

- [Local CI](CI-LOCAL.md): `scripts/ci-local.sh --next` at `390ded228` matched Stable on 12 dispatch contracts and 10 workloads, including compiler and dependency errors and interrupted compilation. All seven negative controls detected their perturbations. All workload medians were within the declared margins; this is parity, not a speedup. The final records are `.lab/dispatch-lc2v3f6a/record.json` and `.lab/workloads-2n00lsaq/record.json`. Both CLI fingerprints were `89c09a4b21d6262dbb5e8f5bcb3b56f70b82bb1172756c54dc3dcadf1becec05`.
- [MinimalDash](MINIMALDASH-LIVE-415.md) was placed, edited and saved. Both complete configuration graphs were restored offline and the older one reinstated in a disposable directory. A live HTTP response was not authenticated. [Two new requests](ATTRIBUTION.md#two-request-experiment) reconciled with host counters, not a full provider bill.

## Decisions and rollback

| Capability | Evidence and difference | Decision / rollback |
|---|---|---|
| Shell entry points, build and verification | [Baseline](BASELINE.md): dispatch, exit classes, compiler, lint, missing/corrupt dependencies and interruption. Synthetic fixtures only. | Keep Stable as default. Stop invoking NEXT to roll back. Never bypass verification or backups. |
| Profile planning | [Typed operation](PROFILE-PLAN.md) separates deterministic decisions from effects; 18/18 legacy comparisons at `dbff431bf`. Not a general engine rewrite. | Extend one operation at a time; use the pinned Stable build path if semantics diverge. |
| Java 8 pure tests | [Formal trial](PURE-TIMING.md) at `6eebcc3c6`: reuse one successful compiler probe within a build, not across builds. | Pilot only for a stable toolchain. Return to Stable for two probes. Do not retain copied classpaths: [stale copies and missing transitives](CLASSPATH-TRIAL.md). |
| Structured diagnostics | [Plan JSON](PLAN-JSON.md) adds an opt-in read-only result, planned vs applied effects and explicit unknowns. Not a complete execution or station API. | Extend behind explicit options. Omit the new option to use the legacy interface; a legacy build can have effects, so it is not a dry-run substitute. |
| Dashboard context | [Selector](CONTEXT.md) routes EN/ES requests to fixed local sources, constraints and a byte budget. PX and existing-facade controls narrow scope. | Pilot alongside full guides. Remove the option and read the pinned guide to roll back. Do not infer negation, target version or permissions. |
| Existing roles | [Paired pilot and follow-up](AGENT-TRIAL.md): after correcting dependency evidence, one NEXT answer named the dependencies and one still did not. No proven cost advantage. | Keep existing roles and human review. Stop supplying the packets if they mislead. No agent installation. |
| Real build, signing, live operations | [Offline build](GRADLE-415.md) stopped at signing. A separate [authorized Supervisor run](SUPERVISOR-415.md) built, signed and installed both parts and confirmed station startup. | The original JARs were removed and returned with matching digests and startup checks. Defer adoption: authenticated HTML and XHR, and boot from a restored copy, remain unverified. See [remaining gates](NEXT-GATES.md). |

## Final offline checks

At `3c67cbb07`, all 12 dispatch cases matched Stable, including stdout, stderr and exit code. The export ran 34 n4kit tests including both documentation checks and the exit table. All ten synthetic workloads passed (39.1 seconds for the workload run). Local records: `dispatch-l5810tl4/record.json` and `workloads-1w7tfmq8/record.json` under the ignored lab.

All three role packets matched the earlier experiment byte for byte. A misplaced `dashboard --budget 400` now exits 2 instead of ignoring the limit; `--budget 350 dashboard` exits 3 when only the constraints fit. Put options before the request. The follow-up differential preserved 31 cases; help, two misplaced flags and the no-excerpt case changed intentionally.

The architecture keeps the shell launchers and `n4kit` dispatcher. Go packages `buildmodule` and `modulecontext` produce plans and evidence; `puretest` owns compiler execution. Python drives offline comparisons only. No model or live station is part of the deterministic operations.

## What the measurements support

Nine alternating rounds with identical compiled classes and all 18 pairs matched. With synthetic adapters, warm wall median fell from 1.2835 to 1.172 seconds (−8.69%); without a home it rose from 0.7725 to 0.7755 (+3 ms). CPU medians were 4.069 → 3.8985 and 2.5835 → 2.6325 seconds respectively. The run used 218,382,336 bytes of retained lab space and reported 278,292 KiB maximum child RSS including builds, not process-tree peak memory. Neither peak disk use nor a general speedup was established. Unchanged executable metadata cannot detect every underlying wrapper change.

The selector itself calls no model. Its optional corpus adapter was tested with synthetic hit, miss, unavailable and version conflict; the CLI has no connected corpus. `complete=false` is expected. The budget counts evidence, not JSON overhead. Three NEXT envelopes total 11,683 bytes versus one 6,226-byte Stable quickref. The four reviewers of `f2f98c44d` reported 142,294 tokens combined, not the agent trial or overall session. The [offline metrics reader](METRICS.md) reproduced this subtotal from four normalized usage records (including 4,692 cache-read and 112,196 cache-write tokens, not added twice). Cost and total session usage remain unknown.

## Reproduce safely

Use the [isolated environment](../README.md) and the [isolation policy](ISOLATION-POLICY.md). From the NEXT root, with the documented prerequisites available, run one command at a time. Do not run other builds during timing.

```sh
/usr/bin/python3 -I -B n4-platform/dispatch.py --candidate 3c67cbb07
/usr/bin/python3 -I -B n4-platform/workloads.py --candidate 3c67cbb07
/usr/bin/python3 -I -B n4-platform/pure_timing.py --single-probe --candidate 6eebcc3c6 --rounds 9
```

Use the lab-built candidate binary for read-only examples. Set `N4KIT_ROOT` to the `build-n4-module-kit` directory, not the repository root. See the linked operation pages for flags and exits. Do not interpret empty evidence as success or a missing query as absence.

## Remaining gates

- Verify runtime behavior over trusted TLS and rehearse station recovery before adoption. Three matched pairs with 55 vendor JARs and a synthetic dependency did not reproduce #1748. Before `9d034843f`, the selected real layout exposed a separate adapter compile failure on both original revisions: `modules/*` omits `bin/ext` dependencies. Do not confuse this with a timeout or flatten the production layout.
- Repeat the role comparison with known model identities and measured parent, child, retry and compaction counters. Check explicit dependencies and servlet registration in the final plan, not only in the evidence packet.
- Review source drift, intermediate symlinks, literal phrase matching, evidence clipping and untested input boundaries before broader use. No hostile-filesystem guarantee is made.
- Preserve evidence until reviewed. Lab exports and caches accumulated about 19 GiB at an intermediate snapshot. Earlier hooks created one shared cache entry before isolation; seven worker logs were moved back into the lab. The [current policy](ISOLATION-POLICY.md#which-caches-can-be-shared) shares caches for ordinary Git operations only. Two early quota trials signaled possible WSL crash capture outside the lab; capture was not confirmed. Do not use those trials as evidence. Stable status remained unchanged; that does not certify zero external writes.

Adoption, packaging and deployment are separate decisions. No installed skill, global profile or customer project needs to change for this evaluation.

## Offline regression at `8e0d81c8f`

The five Python suites passed 105 tests (40 dispatch, 14 Java fixture, 6 metrics, 24 timing, 21 workloads). The workloads test initially refused a generic temporary directory; it passed with the dedicated lab directory required by [WORKLOADS](WORKLOADS.md). Both comparators passed: `dispatch-1mfm12c4` (12 contracts, identical fingerprints) and `workloads-ctahx6c_` (10 workloads). Go tests passed for `n4kit` with the table check enabled, `buildmodule` and `puretest`. These are focused checks, not a station acceptance test.

## Runtime evidence regression at `ca6e3a834`

All seven Python suites passed (124 tests): the previous 105 plus 14 console and five attribution tests. A separate five-second bounded run classified 500 malformed frame lines (8,002,518 input bytes) as unknown with zero frames. Eight real-source context packets retained the same payloads apart from validated line references; 32 budget checks, seven compatibility checks and three negative routing checks passed. The [Supervisor trial](SUPERVISOR-415.md) is a separate operational result, not a Stable versus NEXT speed claim.
