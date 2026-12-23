# Phase 2 baseline — frozen offline comparison, Stable vs NEXT

**Result:** Stable `2dfa6344b` and NEXT `afff805ac` produced identical results in every recorded offline scenario: 12 of 12 dispatch cases, 10 of 10 pure-test pairs and 10 of 10 workloads, with 3 repetitions each. Both sides build from the same `go/` and kit trees, so this is an **A/A baseline**. It shows that the harness works and freezes the reference. It does not show an improvement. **No speed claim is made.** Adopting NEXT remains a human decision. This file grants no permissions.

## Frozen reference

| Item | Value |
|---|---|
| Stable | commit `2dfa6344b600b1ce6c5eea40416b0395ae3d450b`, tree `fad5954ba8010f464db28725dc57fef0fe1f305e` |
| NEXT | `afff805acb44e36c4db0010c4c447ca6ac3a547f`. The dispatch replay ran at `fe9fc5635` (see [Limits](#limits)) |
| Shared trees | `go/` is `9dcd2db2…` and `build-n4-module-kit/` is `4a53a3c8…` at `2dfa6344b`, `e94a3ab85`, `fe9fc5635` and `afff805ac` |
| Toolchain | go1.27.2 linux/amd64 offline (`GOPROXY=off`, `GOTOOLCHAIN=local`). OpenJDK `1.8.0_514`. git 2.56.0 |
| Target distribution | None. The home is a synthetic single jar. Gradle wrapper and vendor plugin: **BLOCKED** |
| Host | One development host with 16 CPUs. In the timing and workload records, the 1-minute load was ≤ 3.5 at every start and end, below the declared limit of 8.0. The dispatch record has no load figure |
| Model usage / tokens | Not applicable: no model runs in any scenario |

## Records (`n4-platform/.lab/`, ignored, local only)

| Scenario | Record | NEXT side | Verdict | Figures |
|---|---|---|---|---|
| n4kit dispatch, 12 cases | `dispatch-jkg4omyp/record.json` | `fe9fc5635` | PASS | 12/12 match on status, stdout and stderr. Both fingerprints are `89c09a4b…`. `bad-verb` exits 2. 3/3 controls, 12/12 checks. Lab 244 MB. Largest child 272 016 KiB |
| Java fixture (input check) | `java-fixture-c47hsiy2/` (evidence directory, no record) | fixture slice `e94a3ab85` | PASS 14/14 (observed by the parent) | Covers 5 variant/home cases. Not a Stable/NEXT pair |
| #1748 timing, **definitive** | `java-fixture-timing-irlapi99/record.json` | `afff805ac` | PASS | 20 samples, 0 failed. 10/10 pairs, 2/2 controls, 6/6 checks. The binary is identical on both sides (`cbab9bfe7d09…`). Lab 215 MB |
| #1748 timing, smoke | `java-fixture-timing-6htl6qe9/record.json` | `e94a3ab85` | PASS | Development evidence only. Its figures are in [PURE-TIMING](PURE-TIMING.md#evidence-2026-12-19-development-host-smoke-run-java-fixture-timing-6htl6qe9) |
| Workloads, **definitive** | `workloads-_uokgg9h/record.json` | `afff805ac` | PASS | 10/10 workloads × 3 repetitions. 4/4 controls, 7/7 checks. 46.8 s recorded (54.2 s wall, observed by the parent). Lab 354 MB. Largest child 267 716 KiB |
| Workloads, development | `workloads-463d0k4h/record.json` | `e94a3ab85` | PASS | Development evidence only, superseded by `_uokgg9h` |
| Workloads, negative control | `workloads-_d099x17/record.json` | `e94a3ab85`, `--inject stderr` | FAIL (as expected) | `compile-ok` reports 1 stderr mismatch, 2 stability failures and 1 expectation failure. The other 9 workloads PASS |

## Measurements (warm medians in seconds, with min–max; Stable / NEXT)

**#1748 pure tests** (`irlapi99`; `run-pure-test --all`, 2 classes, 14 tests; 4 warm samples per cell):

| Cell | Warm wall | Cold wall |
|---|---|---|
| Without a home | 0.675 (0.670–0.707) / 0.698 (0.679–0.750) | 0.600 / 0.604 |
| With the synthetic home | 1.142 (1.102–1.184) / 1.159 (1.151–1.163) | 1.128 / 1.133 |

Stage medians, the same on both sides within 0.02 s:

- each `javac -version` probe ≈ 0.11
- test compile ≈ 0.42–0.44
- adapter compile ≈ 0.34–0.35
- `java_junit` ≈ 0.14
- each Go interval ≤ 0.007

Per sample, CPU was 2.07–4.02 s and RSS was 38 092–82 012 KiB per JVM.

**Workloads** (`_uokgg9h`, 3 samples per side). Every workload is `WITHIN_MARGIN`.

| Workload | Exit | Stable / NEXT |
|---|---|---|
| `compile-ok`, `compile-error` | 0, 30 | 0.357 / 0.349, 0.363 / 0.364 |
| `dep-missing-class`, `dep-corrupt-jar`, `dep-no-jars` | 30, 30, 10 | 0.387 / 0.398, 0.386 / 0.382, 0.009 / 0.009 |
| `lint-warn`, `lint-strict`, `lint-clean`, `lint-empty-root` | 0, 1, 0, 3 | 0.007–0.009 on both sides |
| `interrupt-compile` | 143 | 0.115 / 0.115 |

**Differences and regressions:** none functional. The definitive records have 0 mismatches, 0 stability failures and 0 expectation failures. The largest gap between medians is 0.0225 s, inside the margin. Because the binaries are identical, that gap is run-to-run noise.

## Declared variation (frozen before evaluating any change)

- **Functional tolerance: none.** Status, stdout, stderr and effects must match exactly. Only run paths (`<run>`, `<work>`, `<side>`) and the value of JUnit's `Time:` line are normalized.
- **Margin, advisory only.** NEXT's median must be ≤ `1.25 ×` Stable's median `+ 0.25 s`. The result is `INCONCLUSIVE` with fewer than 3 samples, any failed or timed-out sample, or a 1-minute load above `0.5 ×` the CPU count. The margin never sets the exit code.
- **Timeouts:** 60 s per dispatch case, 120 s per sample and 900 s per Go build. A timeout is kept as a failed sample and never matches.
- **Cold** means the first sample of a run. The OS page cache is not dropped, because dropping it would be a global change.

## Interruption controls

- `interrupt-compile` sends SIGTERM only to the sample's own process group. It waits for three signs that the compile is running. Both sides gave status 143 in 3 of 3 samples, with exact stdout and stderr and an empty scratch directory.
- The timing tests force a 0.4 s timeout. The timed-out sample is kept as a failure, with its stage `open_at_end`. SIGKILL leaves `scratch/tmp.*` behind, and the record reports it as `residue`.
- A dispatch case that times out has its process group killed and counts as a mismatch.

## Reproduce

From the NEXT root, make each command the last command of the clean subshell in the [lab README](../README.md#first-local-check-bash-from-the-next-root). Each guide gives its own `TMPDIR` and `PATH` details.

| Scenario | Command | Guide | Test functions |
|---|---|---|---|
| Dispatch | `python3 -I -B n4-platform/dispatch.py [--candidate <rev>] [--inject stdout]` | [DISPATCH](DISPATCH.md) | `test_dispatch.py`: 40 |
| Java fixture | `/usr/bin/python3 -I -B n4-platform/test_java_fixture.py` | [JAVA-FIXTURE](JAVA-FIXTURE.md#run-the-tests-from-the-next-root) | 14 |
| #1748 timing | `/usr/bin/python3 -I -B n4-platform/pure_timing.py [--rounds N]` | [PURE-TIMING](PURE-TIMING.md) | `test_pure_timing.py`: 16 |
| Workloads | `python3 -I -B n4-platform/workloads.py [--repeat N] [--inject stdout]` | [WORKLOADS](WORKLOADS.md) | `test_workloads.py`: 21 |

Exit codes: `0` PASS · `1` FAIL · `2` usage · `3` BLOCKED (proves nothing). Each run rebuilds both sides from `git archive` into a fresh `.lab/` directory. If a record is missing, recreate it; a missing local file is not a product failure. Before comparing a different Stable revision, record a new baseline.

## Limits

- **Same trees on both sides.** Every pair is A/A: it measures the harness and the host noise, not a code change. There is no speed or resource claim.
- **The dispatch replay is bound to `fe9fc5635`.** `afff805ac` changes only 9 harness and doc files under `n4-platform/`, none of them exported by the replay. Replay dispatch again before you compare a new candidate.
- **The independent timing log is lost.** The independent job lost its exit status and log. The parent reran it and kept exit 0, 16 tests and record `irlapi99`. That record is the evidence; no independent log exists.
- **No real distribution is certified.** There is no Niagara distribution, Gradle wrapper, vendor plugin, Slot-o-Matic or signing. The S7 requirement for each distribution's wrapper and plugin stays open.
- **#1748 was not reproduced.** No sample came near 120 s. The `modules/*` expansion ran over 1 jar instead of thousands. Reproducing it needs an approved read-only distribution input.
- **Coverage gaps.** All samples come from one shared host while other work ran: 1 dispatch sample, 3 workload samples, 4 warm timing samples. RSS is the largest child, not a process-tree sum. The disk peak is not observed.
- **No live operation.** Nothing touched a station, a deployment, a customer project, Stable or global settings. Raw streams stay in the ignored `.lab/`. Remove old runs only by hand.

**Next:** Phase 3 in the [plan](DEVELOPMENT-PLAN.md) and the [acceptance gates](ACCEPTANCE-CRITERIA.md). Compare later candidates against this reference with the commands above.
