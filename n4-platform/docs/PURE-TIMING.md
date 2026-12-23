# P2 #1748 timing slice — run-pure-test --all, Stable vs NEXT

`n4-platform/pure_timing.py` times the existing `go/cmd/run-pure-test --all` on the synthetic two-class, 14-test
module of [java_fixture](JAVA-FIXTURE.md). It runs with and without its synthetic `NIAGARA_HOME`, for the pinned Stable
commit `2dfa6344b` and a NEXT commit (default `HEAD`). It covers the timing half of
[DEVELOPMENT-PLAN](DEVELOPMENT-PLAN.md) P2 step 4 and adds no CLI feature. It reuses `dispatch.py` (preflight, Git,
real-Go selection, runner, manifests, sanitizer) and `java_fixture.py`. It does not use `workloads.py`.

```bash
/usr/bin/python3 -I -B n4-platform/pure_timing.py                 # 5 rounds of 4 samples, 120 s per sample
/usr/bin/python3 -I -B n4-platform/pure_timing.py --rounds 9      # more warm samples
/usr/bin/python3 -I -B n4-platform/test_pure_timing.py            # the tests (two rounds=2 measurements inside)
/usr/bin/python3 -I -B n4-platform/pure_timing.py --single-probe --rounds 9 --candidate <ref>  # the L20 trial
```

The tests run two measurements of 2 rounds each:

- **Strict historical oracle (default mode).** Both sides default to the runner's own pinned Stable
  (`dispatch.BASELINE`). To pin a historical NEXT instead, add `PURE_TIMING_CANDIDATE=<ref>` to the `env -i` line, for
  example a pre-optimization ref. No revision is written in the tests.
- **Optimized NEXT (`--single-probe`).** `HEAD` end to end in the run's `single/` subdirectory. The counts are exact:
  8 samples and 4 matching pairs, with 1 probe in each NEXT home sample and 2 in each Stable home sample. The class
  hashes are checked file by file and must be identical across the sides and rounds. Separately, the pinned Stable
  run with one probe required is checked to fail, and on exactly that line.

```bash
# historical oracle against a pinned NEXT, as the last command of the clean subshell
env -i ... PURE_TIMING_CANDIDATE=<ref> /usr/bin/python3 -I -B n4-platform/test_pure_timing.py
```

Run each command as the last command of the clean subshell in [JAVA-FIXTURE](JAVA-FIXTURE.md#run-the-tests-from-the-next-root).
Take `go` from `/home/linuxbrew/.linuxbrew/bin`. Create the outer directory with
`mktemp -d "$PWD/n4-platform/.lab/java-fixture-timing-env-XXXXXX"`. Each fresh
`n4-platform/.lab/java-fixture-timing-*` directory holds the Go caches, binaries, fixture, raw streams, timing
logs and `record.json`. Only verified inputs are reused across runs. Exits: `0` PASS · `1` FAIL · `2` usage · `3`
BLOCKED. Timing never sets the exit code.

## How a run works

1. The [space guard](DISPATCH.md#shared-inputs-private-outputs) runs before preflight (exit 3 below 60 GB
   available on `/mnt/c`). Both sides build directly from the same read-only commit pair used by dispatch and
   workloads. Each uses `go build -trimpath -buildvcs=false` with its own fresh
   `GOCACHE`/`GOPATH`, `GOPROXY=off`, `GOTOOLCHAIN=local`, `GOENV=off`, `-p=1` and `GOMAXPROCS=2`.
2. One `java_fixture` `pass` fixture is prepared before all rounds. Each sample starts with an empty call log,
   saved afterwards beside its streams. A change to fixture files, modes or directories, or leftover scratch,
   fails the run before another sample can inherit it. Both binaries run `run-pure-test --all
   <module>`. The environment is `HOME`, `TMPDIR` (the fixture's `scratch/`), `PATH`, `JAVA_HOME` and
   `RUN_PURE_TEST_KIT_JAVA` (the side's own export), plus `NIAGARA_HOME` in the home cells.
3. `PATH` starts with a lab-local `bin/` per sample. Its `java`/`javac` log `S <tool> <ns>` and then run the
   fixture's own wrapper by absolute path, under `/usr/bin/time` (`R <tool> <max RSS KiB>`). After that they log
   `E <tool> <ns> <status>`. The fixture's flags stay in force: `-XX:-UsePerfData`, `java.io.tmpdir` and
   `user.home` in the lab. A lone `javac -version` is logged as `javac-version`. stdin, stdout, stderr and the
   status pass through unchanged. A probe test checks this byte for byte.

## Declared before the first run

- **Functional tolerance: none.** Every sample must have status 0, stdout `JUnit version 4.13.2`, 14 dots and
  `OK (14 tests)`, and its exact stderr: the summary, preceded by the adapter NOTICE without a home. It must also
  have the exact child sequence. Its only effect may be `jvm/calls.log`, and `scratch/` and `jvm/tmp` must be
  empty afterwards. Stable and NEXT must match pairwise on status, stdout, stderr, effects and children. The one
  normalization is the value of JUnit's `Time:` line. A timeout never matches. Two negative controls run in every
  record: a changed stdout byte must be reported, and a changed `Time:` value alone must not be.
- **Margin, advisory only.** A stage is `WITHIN_MARGIN` when NEXT's warm median is `≤ 1.25 ×` Stable's warm median
  `+ 0.25 s`. It is `INCONCLUSIVE` when a side has fewer than 3 warm samples, a sample failed or timed out, or the
  1-minute load average at the start or end is above `0.5 ×` the CPU count. The record's `speed_claim` is always
  `none`.
- **Paired ratio, advisory only.** `paired_ratio` holds the median, minimum and maximum of NEXT / Stable per warm round.
  `slower_every_round` is true when every round exceeds `1.25 ×`. It changes no verdict. It exists because the absolute
  `0.25 s` hides large changes in short stages: 0.5 s against 0.7 s is `WITHIN_MARGIN` and 40 % slower.
- **Cold and warm.** Cold is each side/home cell's first sample (round 0). Warm is every later round. The OS page
  cache is not dropped, because that would be a global change. So cold means "first in this run", not "OS-cold".
- **Order.** The sides swap every round, and the home order swaps every two rounds (B C, C B, then home first).
- **Timeout.** 120 s per sample, the bound #1748 reports. A timed-out sample is kept and fails the run. Its last
  stage is marked `open_at_end`.

## `--single-probe`: one `javac -version` per build (L20)

The default run is the strict historical oracle and is unchanged. With `--single-probe`:

- A NEXT home sample must be exactly `javac-version`, `javac`, `javac`, `java`: one probe, then both real compiles.
  Every other sample keeps its default expectation, and every other check is unchanged.
- On both sides the `javac` wrapper logs `C <sha256> ./<path>` for every file under the compile's `-d` directory.
  It does this after its `E` line, before Go removes the directory. A compile with no hashes fails its sample.
- Pairs compare the children without their probes (each sample's count is checked against its own expectation).
  They also need equal class hashes, present on both sides. A third negative control changes one hash.
- A stage that a side does not run (`javac_probe_adapters` on NEXT) is `NOT_COMPARABLE`. It is never counted as 0 s.
- `trial` applies the L20 criteria, declared before any trial. `TARGET_MET` needs NEXT's warm home `wall_s` median
  `≤ 0.95 ×` Stable's, and its warm no-home median `≤ 1.05 ×` Stable's `+ 0.025 s`. It is `INCONCLUSIVE` with fewer
  than 9 rounds, a failed check (any functional difference), load above the quiet limit, or a banner that is not
  `javac 1.8.0_*`. It is advisory: it never sets the exit code, and `speed_claim` stays `none`.
- The hashing runs outside every child interval but inside Go's wait. It adds the same work to both sides'
  `go_between_children` and `go_post_child`.

## Stages: what each interval contains

Each interval is an upper bound. No probe runs inside the Go process or a JVM. The intervals partition the sample's
realtime interval, from just before `Popen` to just after `communicate`. That interval is `interval_s`, and the
stages sum to it.

| Stage | Contains, not separable |
|---|---|
| `go_pre_child` | Popen, Go start, tool and jar checks (the Gradle-cache search), **test discovery**, source path |
| `javac_probe_tests` | `javac -version` from `compileFlags` (`release.go`): a whole JVM start and exit |
| `javac_tests` | JVM start, compile of the tests and the pure core, JVM exit |
| `javac_probe_adapters`, `javac_adapters` | home cells only: a second probe, then the adapter compile against `home/modules/*` (**class path** expanded inside javac) |
| `java_junit` | JVM start, class loading, the JUnit run, **JVM shutdown**. `junit_reported_s` is JUnit's own `Time:`, and `java_outside_junit_upper_s` is the rest, taken together |
| `go_between_children`, `go_post_child` | Go between children, and the summary, scratch removal and exit at the end. Both include wrapper shell overhead |

Discovery, class path and shutdown are therefore reported as **inside** these intervals, not as separate figures
(`record.unobservable`). Splitting them would need javac/JVM flags that change the output under test.

## Formal synthetic trial (2026-12-19, `java-fixture-timing-9pxycyd3`)

Command: `pure_timing.py --single-probe --candidate 6eebcc3c6 --rounds 9`. Stable `2dfa6344b` (go tree `9dcd2db2`)
vs NEXT `6eebcc3c6` (go tree `92a0d798`), go1.27.2, `javac 1.8.0_514`, synthetic home (one jar).

- `PASS`: 36 samples with 0 failed, 18/18 pairs matching (children without their probes, plus every class hash), and
  3/3 negative controls detected. NEXT ran 1 probe and 2 compiles in all of its home samples; Stable ran 2 probes.
- Trial `TARGET_MET`. Warm medians over 8 samples per cell, in seconds (min–max), Stable / NEXT:
  - wall with a home: 1.2835 (1.107–1.326) / 1.172 (1.012–1.224). That is **8.69 % less**; the target was 5 %.
  - wall without a home: 0.7725 (0.707–0.811) / 0.7755 (0.695–0.807). That is **+3 ms**; the limit was 0.836 s.
  - CPU with a home: 4.069 (3.475–4.546) / 3.899 (3.298–4.625). CPU without a home: 2.584 / 2.633.
  - Max RSS per JVM, median: 71–75 MiB.
- Stable's `javac_probe_adapters` took ≈ 0.121 s. NEXT does not run that stage, so it is `NOT_COMPARABLE`; it is not
  counted as 0 s. Every other stage was `WITHIN_MARGIN`.
- The load average went from 1.40 to 4.01 on 16 CPUs. That is under the declared 0.5 × CPUs limit, but other
  development work was running. The worktree was dirty, but both sides were built from `git archive` exports, not from the working tree. The lab
  directory used 208 MiB.
- Limits:
  - One development host, one synthetic one-jar home, no Niagara distribution and no Gradle. #1748 was not
    reproduced.
  - The home ranges overlap: NEXT's slowest sample is slower than Stable's fastest.
  - The gain is about one JVM start per home build.
  - **No general speed claim** is made. `speed_claim` stays `none`, and the adoption decision is the user's.

## Evidence (2026-12-19, development host, smoke run `java-fixture-timing-6htl6qe9`)

Smoke: `pure_timing.py` with the default 5 rounds. It exited 0 (`PASS`), with 20 samples, 0 failed and 10/10 pairs
matching. The tests: 16 of 16 passed.

- Stable `2dfa6344b` vs NEXT `e94a3ab85`. `go/` is tree `9dcd2db2` on both sides, and `toolbelt/java` is the same.
  The binaries are byte-identical (sha256 `cbab9bfe7d09…`). Go was go1.27.2 and Java `javac 1.8.0_514`. The public
  jars kept their pinned digests. This is therefore an A/A run: it measures run-to-run noise, not a code change.
- The load average rose from 2.0 to 3.2 on 16 CPUs (under the declared limit) while other development work ran.
  Every stage was `WITHIN_MARGIN`. The cold samples (0.45–0.78 s) were *faster* than the warm medians, which shows
  that host noise dominates. **No speed claim is made.**
- Warm medians in seconds (min–max), Stable / NEXT:
  - wall without a home: 0.661 (0.486–0.702) / 0.665 (0.476–0.689)
  - wall with a home: 1.141 (1.089–1.175) / 1.123 (1.121–1.176)

  In each sample:
  - each `javac -version` probe ≈ 0.11 s
  - test compile ≈ 0.42 s
  - adapter compile ≈ 0.35 s
  - `java_junit` ≈ 0.14 s (JUnit `Time:` ≈ 0.008 s)
  - all Go intervals together ≤ 0.013 s; `go_pre_child`, which holds discovery and the jar search, 2.5–4.6 ms

  Max RSS per JVM was 37–83 MiB. CPU per sample was 1.6–4.0 s. The lab directory used 205 MiB, mostly the two Go
  caches. An earlier identical smoke (`java-fixture-timing-jss14qyr`) gave 0.599 / 0.605 s without a home and
  0.975 / 1.021 s with one.
- With a home, the extra cost is a second JVM pair: a probe and the adapter compile, ≈ 0.46 s together. Each compile
  starts its own `javac -version` JVM first. This is an observation for P4, not a diagnosis of #1748.
- **#1748 was not reproduced**: there was no sample near 120 s. A forced 0.4 s timeout in the tests was kept as a
  failed sample, with `javac_probe_adapters` open. It also showed that SIGKILL leaves the run's `scratch/tmp.*`
  behind, so `residue` reports it.

## Limits

- The target home is one synthetic jar, not a Niagara distribution. The `modules/*` expansion that #1748 suspects is
  exercised over 1 jar instead of thousands. Reproducing #1748 needs an approved read-only distribution input. This
  slice did not have one.
- RSS is per JVM. The Go parent's RSS and the peak of the whole process tree are not observed, and neither is the
  scratch disk peak. `cpu_s` comes from reaped descendants: after a timeout it is a lower bound.
- Timestamps come from `date +%s%N` (realtime), taken in a shell. The wrappers add `sh` + `time` per child, the same
  on both sides.
- No Gradle wrapper, vendor plugin, Slot-o-Matic, station or deployment is involved. The launcher
  `toolbelt/run-pure-test.sh` is not used, for the reason given in [JAVA-FIXTURE](JAVA-FIXTURE.md#limits).
- The runner does not remove lab directories.
