# P2 matched workloads — Stable vs NEXT

`n4-platform/workloads.py` runs the same synthetic workloads on the pinned Stable commit and on a NEXT commit, and checks each result against the previous Stable result and an expected verdict. It covers the P2 backlog items **compile-only, lint, invalid dependency and interrupted operation** ([DEVELOPMENT-PLAN](DEVELOPMENT-PLAN.md) step 3, [ACCEPTANCE-CRITERIA](ACCEPTANCE-CRITERIA.md#p2--engineering-lab)). Pure Java tests and the #1748 timing are a separate later slice. The runner reuses `dispatch.py`: its preflight, Git export, real-Go selection, clean environment, runner, manifests and comparator. It runs the existing public Go commands `go/cmd/build-module` (`--compile-only`) and `go/cmd/n4lint`, each built from its own export. It adds no CLI feature.

```bash
python3 -I -B n4-platform/workloads.py                    # baseline 2dfa6344b vs HEAD, 3 repetitions
python3 -I -B n4-platform/workloads.py --repeat 5         # more samples per workload and side
python3 -I -B n4-platform/workloads.py --inject stdout    # negative control: must FAIL
```

Run each command as the final command of the [lab README](../README.md) subshell, with the real Go directory first on `PATH`. The focused tests run no Go, Git or Java. Their only child process is a synthetic Python sleeper in its own process group. They refuse to start (exit 2) unless `TMPDIR` names an existing `n4-platform/.lab/workloads-*` directory:

```bash
lab="$PWD/n4-platform/.lab"; (umask 077; mkdir -p "$lab/workloads-test/tmp" "$lab/workloads-test/home")
env -i TMPDIR="$lab/workloads-test/tmp" HOME="$lab/workloads-test/home" PATH=/usr/bin:/bin \
  /usr/bin/python3 -I -B n4-platform/test_workloads.py
```

Exits are the same as for `dispatch.py`: `0` PASS · `1` FAIL · `2` usage · `3` BLOCKED (a prerequisite, isolation or infrastructure failure, which proves nothing).

## Declared before the first run

**Functional tolerance: none.** In every paired sample, Stable and NEXT must have the same exit status, the same stdout, the same stderr and the same effects. The same applies to every repetition of a workload on one side. Only the absolute paths of the run are replaced (`<work>` for the sample's copy, `<side>` for the side's lab). No field of any workload is excluded. `interrupt-compile` is held to the output observed in every earlier sample: stdout is exactly the compile line and stderr is exactly the JVM's `Picked up JAVA_TOOL_OPTIONS` line. A failure line printed by the dying `javac`, or any other change, fails both the comparison and the expected verdict. A timeout never matches.

*Superseded declaration.* Runs `workloads-3a63jdl4`, `workloads-25qg48p3`, `workloads-q7bn7wdv`, `workloads-j0a3u2ki` and `workloads-uw5kfqaa` ran under an earlier exception that left the stderr of `interrupt-compile` uncompared. Their records are kept unchanged. Each new record lists that exception under `declared.prior_exclusions`. In those runs every interrupt sample's stderr was the single JVM line.

**Performance margin, informational only.** A workload is `WITHIN_MARGIN` when NEXT's median wall time is at most `1.25 ×` Stable's median `+ 0.25 s`, and `OUTSIDE_MARGIN` otherwise. The result is `INCONCLUSIVE` when one of these holds:

- a side has fewer than 3 samples;
- a sample failed or timed out;
- the 1-minute load average, taken at the start or the end, is above `0.5 ×` the CPU count. That is concurrent load.

The margin never changes the verdict or the exit code, and the runner makes no speed claim. Ordered comparisons belong to P4.

**Timeouts.** A sample has 120 s. The Go build has 900 s. A timed-out sample is kept as a record: its process group is killed and it is reported as a failure, never as a pass.

## Workloads

Every sample runs on a fresh copy of the same synthetic inputs, `<run>/inputs/fixture`. The runner writes them, and builds the jar with the real Java 8 `javac` and `jar`. `--compile-only` runs on `--scratch <work>/scratch`, the JDK 8 is `JAVA8`, and each JVM gets `JAVA_TOOL_OPTIONS=-Djava.io.tmpdir=<side>/tmp -Duser.home=<side>/home -XX:-UsePerfData`. That option keeps each JVM out of `/tmp/hsperfdata_*`.

| Workload | Family | Command | Expected |
|---|---|---|---|
| `compile-ok` | compile-only | `build-module --compile-only … mod Foo home` (2 rt sources against `synth.jar`) | 0, exactly the two compile lines on stdout and the JVM line on stderr |
| `compile-error` | compile-only | same, a source calls an undefined method | 30, `cannot find symbol`, `gradle was not run` |
| `dep-missing-class` | invalid dependency | `mod` against a home whose only jar lacks `synth.api` | 30, `package synth.api does not exist` |
| `dep-corrupt-jar` | invalid dependency | `mod` against a home whose `modules/broken.jar` is not a zip | 30, `error in opening zip file` |
| `dep-no-jars` | invalid dependency | `mod` against a home with an empty `modules/` | 10, `whose modules/ holds jars`, javac not run |
| `lint-warn` | lint | `n4lint lint-null-context-write lint/warn` | 0, one `WARN` row |
| `lint-strict` | lint | the same with `--strict` | 1, the same row |
| `lint-clean` | lint | `n4lint lint-null-context-write lint/clean` | 0, no output |
| `lint-empty-root` | lint | `n4lint lint-null-context-write lint/empty` | 3, `no *.java sources found` |
| `interrupt-compile` | interrupted operation | `compile-ok` on 400 sources, then a SIGTERM to the sample's own process group | 143, exactly the compile line on stdout and the JVM line on stderr |

The runner signals only after three signs that the compile itself is running: `--compile-only` has created its temporary `sources.list` under the sample's scratch, printed its compile line, and the compiling JVM has printed its first stderr line. It signals only the process group of the child it started itself, never any other PID, after checking that the group is that child's own.

Every signal is sent while that child is still unreaped, so the group id cannot have been recycled. The runner sees the child's exit with `waitid(WNOWAIT)`, which leaves it unreaped. It then reads `/proc/<pid>/stat` read-only until no other live member of the group remains. A member still alive 10 s later is killed while the leader is still unreaped, and the sample fails with `process group still alive`. An error while waiting (for example, an unreadable scratch) kills the group before the error is raised again, so the child is never orphaned. After the reap, nothing is sent to that id again.

Every sample must leave its whole copy unchanged and its scratch empty. Each side's `home` and `tmp` must also be unchanged after all its workloads.

## What one run does

1. The [space guard](DISPATCH.md#shared-inputs-private-outputs) runs before preflight (exit 3 below 60 GB available on
   `/mnt/c`). `dispatch.preflight` checks the worktree, branch, pinned baseline tree, ignored lab and Java 8. The runner
   also checks that `.lab/workloads-*` is ignored. A run directory `n4-platform/.lab/workloads-*` (mode 0700) is
   created; a lab that is or crosses a symlink is refused.
2. The inputs are written and the two jars are built with real Java 8, in `<run>/inputs` with their own HOME and TMPDIR. Their manifest (sha256 per file) is recorded and checked again at the end.
3. Both sides use the same verified read-only Git pair as dispatch and pure timing. The resolved `go` and `java` are
   checked, and `go build -buildvcs=false -o <side>/bin/ ./cmd/build-module ./cmd/n4lint` runs offline with a fresh Go
   cache. The export must be left unchanged.
4. The samples alternate the side order on each repetition: Stable then NEXT, then NEXT then Stable.
5. Every run replays the negative control: the first Stable sample of `compile-ok` is perturbed once per field (`status`, `stdout`, `stderr`). The comparison must report exactly that field, and the perturbed status must fail the expected verdict. `--inject <field>` perturbs NEXT's first sample of `compile-ok`, and that run must end FAIL.

## The record

`<run>/record.json` uses `<run>` and `<repo>` in place of the paths. It records:

- the commits, trees, archive and input hashes;
- the resolved tools and their versions, and the sanitized invocation and environment;
- the load average and CPU count;
- for each workload, side and repetition: status, digests and sizes of the normalized streams, wall and child CPU time, timeout, effects, scratch leftovers and, for the interrupt, `signal_sent`;
- mismatches, stability and expectation failures, the performance verdict with medians and ranges, the negative controls, the checks and the verdict.

Raw streams are not normalized and are kept for every sample, failed or timed out: `<run>/<side>/out/<workload>-<rep>.{stdout,stderr}`, and `build.{stdout,stderr}`. Do not stage `.lab/`.

## Limits and gaps

- **Gradle: unsupported here.** This lab has no approved Niagara distribution with its Gradle wrapper and vendor plugin, so no workload runs Gradle, Slot-o-Matic, signing or a jar build. The record lists this under `unsupported_toolchains`. Do not replace it with system Gradle.
- The pure Java test workload and the #1748 timing (discovery, classpath, compiler, test and shutdown time) are not part of this runner.
- `max_child_rss_kb` is the largest single child, not a process-tree sum. CPU is child CPU per sample. Model usage does not apply.
- Each run keeps two Go caches (about 250 MB) and the sample copies under `.lab/workloads-*`.
