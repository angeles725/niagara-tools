# P4 preparatory trial — linked, staged batch and selective class paths

A bounded synthetic experiment for the [P4 criteria](ACCEPTANCE-CRITERIA.md#p4--performance) and the experiment
proposed in `~/niagara-research/docs/n4-ecosystem/PERFORMANCE.md`. It adds no product code, cache, scheduler,
option or checked-in runner, and it does not depend on P3. The runner and its raw records stay private in
`n4-platform/.lab/java-fixture-locality-*` (ignored, mode 0700). This document is the record.

**Result: inconclusive for speed, conclusive for the invalidation rules.** All three class paths produced identical
classes. A copy that is kept goes stale without any sign when a jar is replaced with the same name, size and mtime.
The existing opt-in recipe copies again for each batch and leaves nothing after a failure, so there is nothing it
could reuse. No speed claim is made: other work ran on the host and in this worktree during every run.

## What ran

| Part | Reused or new |
|---|---|
| JVM isolation | `java_fixture.check_dest` and `make_jvm`, unchanged. Every `javac` ran through the fixture wrapper: `-XX:-UsePerfData`, `java.io.tmpdir` and `user.home` stay in the run directory. `calls.log` held 57 lines for the 57 javac calls of each run. `jvm/tmp` was empty at the end. |
| Staged batch | The `compile-local-batch` block of `build-n4-module-kit/build-verify.md`, extracted at run time the same way `tests/compile-locality.bats` extracts it (sha256 `58b62973f6bd…`, unchanged). `TMPDIR` was a fresh directory in the run. |
| Compile step | A lab shim in place of `toolbelt/build.sh --compile-only`. It runs javac with `compileOnly`'s fallback flags (`-source 8 -target 8 -nowarn -proc:none -encoding UTF-8`) and `compileClassPath` (`<home>/modules/*:<home>/bin/ext/*`), and keeps the classes so that they can be compared. |
| Workload (new, synthetic) | 240 module jars (`mNNN.jar`): 8 classes each, a 512 KiB stored pad, and `m120.jar` with 4 MiB. Each `C1` extends the next jar's `C0`. One `bin/ext/nre-synth.jar` holds an annotation. In total 241 files and 130,120,573 bytes (124.1 MiB). The jar bytes are reproducible: they were identical across runs. Two modules: `Alpha` (2 sources) and `Beta` (1 source). |

The class paths, all compiled with the same javac `1.8.0_514` and the same flags:

- **linked**: `modules/*` and `bin/ext/*` of a directory of symbolic links to the jars. The links point to the same
  ext4 file system, not to `/mnt/c`.
- **staged**: the same wildcards over a kept copy made with the recipe's two `cp -L` lines. The recipe runs make
  their own copy and remove it.
- **selective**: an explicit list of the jars `Alpha` needs (`m010`, `m050`, `m051`, `m100` and `nre-synth`),
  taken from a local copy of only those jars (5 files, 2.0 MiB).

Order: one cold sample per mode, then 9 rounds that rotate the mode order (L S Se, S Se L, Se L S). After them, 5
recipe runs that compile `Alpha` and `Beta`, then the invalidation cases. Each sample records the wall time and the
`wait4` rusage: CPU, max RSS, and blocks read and written. The run was repeated three times. Run `9u0mfgkf` is the
reference. Runs `o2d_y51b` and `nwv8vdmb` are repeats with the same functional results.

To reproduce, run `/usr/bin/python3 -I -B n4-platform/.lab/java-fixture-locality-tools/locality.py` (sha256
`7d51e1897c6f…`, private and not committed) as the last command of the clean subshell in
[JAVA-FIXTURE](JAVA-FIXTURE.md#run-the-tests-from-the-next-root). Create the outer directory with
`mktemp -d "$PWD/n4-platform/.lab/java-fixture-locality-env-XXXXXX"`. Each run writes one
`java-fixture-locality-<id>/` of about 276 MiB, including its `record.json`. The reference run took about 23 s.

## Functional checks (before any timing)

| Check | Result in all 3 runs |
|---|---|
| Class output | Equal for every sample of every mode, for the 5 recipe runs and for the `-verbose` run. `Alpha` gives `BAlpha.class` `058b07e4ab74…` and `Helper.class` `2f2f7e8df62a…`. These hashes were the same in each run. `Beta` gave the same classes from the recipe, from linked and from a selective list. |
| Diagnostics | Empty stdout and stderr for every successful compile. No sample failed and none timed out. |
| Dependency coverage | `javac -verbose` over the linked wildcard listed 241 home entries on the search path. Classes were loaded from exactly the declared 5 jars. A **direct-only** selective list (without `m051`) failed with exit 1: `class file for synth.m051.C0 not found`, because a supertype lives in another jar. |
| Recipe snapshot | All 5 runs had exit 0 and 0 links in the copy. The sha256 of every copied file matched its source. `TMPDIR` was empty after each run, and every entry of the linked home was still a link. |
| Tests | Not applicable. This trial compiles only and runs no JUnit. |

## Invalidation

Only `9u0mfgkf` is accepted for storage exhaustion. The two earlier attempts reported a core dump;
WSL crash capture outside the lab cannot be excluded. Do not repeat those attempts.

| Case | linked | recipe (staged batch) | selective / kept copy |
|---|---|---|---|
| Missing jar (a link to an absent `m051.jar`) | exit 1, `class file for synth.m051.C0 not found`, no classes | exit 1, `cp: cannot stat '<run>/linked-missing/modules/m051.jar'`, no module run, nothing left | exit 1, same javac diagnostic |
| Same file name, changed bytes (`m100.jar`: `VERSION` 1 → 2, same size and mtime, different sha256) | `BAlpha.class` changes (constant inlined), `Helper.class` the same | a fresh copy, exit 0, classes equal to linked | **stale**: the kept staged copy and the kept selective copy still hold the old sha256 and reproduce the old classes |
| Changed input (`Helper.java` literal 7 → 8) | only `Helper.class` changes | the same classes as linked | a fresh selective copy gives the same classes; the home manifest is unchanged |
| Storage budget exhausted (`ulimit -f 1024` with SIGXFSZ ignored; `m120.jar` is 4 MiB) | — | exit 1, `cp: error copying … m120.jar … File too large`, no module run, `TMPDIR` empty | — |
| Interrupted copy (a FIFO jar sorted last; SIGTERM to the process group after 65,536 bytes were partly copied, with 241 entries in the copy) | — | killed by SIGTERM (status −15 from `wait4`; a calling shell shows 143), stderr `Terminated`, no module run, `TMPDIR` empty, source unchanged | — |

Consequence for any later cache: a key based on the name, the size or the mtime would have reused the stale
`m100.jar`. Only a content hash detected the change, and the class output changed with it. A selective list must
hold the whole supertype closure, not only the direct imports. The linked wildcard and a selective list fail at javac
only when a missing jar is needed. The recipe refuses any dangling link before it compiles anything.

## Samples and resources (no speed claim)

`Alpha` compile, one JVM per sample. Warm values: median (min–max) of 9 samples. Cold: the first sample of the run.

| Run (load at start → end, 16 CPUs) | Mode | Cold wall s | Warm wall s | Warm CPU s | Warm max RSS MiB |
|---|---|---|---|---|---|
| `9u0mfgkf` (2.35 → 2.36) | linked | 0.319 | 0.312 (0.287–0.332) | 1.38 (1.27–1.56) | 75.4 (74.1–78.1) |
| | staged | 0.291 | 0.306 (0.282–0.338) | 1.39 (1.19–1.59) | 73.7 (72.2–77.1) |
| | selective | 0.227 | 0.234 (0.210–0.246) | 0.81 (0.75–0.96) | 59.2 (58.5–65.3) |
| `o2d_y51b` (1.03 → 3.09) | linked / staged / selective | 0.314 / 0.311 / 0.239 | 0.423 / 0.387 / 0.303 | 1.81 / 1.68 / 1.04 | 74.7 / 73.7 / 59.2 |
| `nwv8vdmb` (3.04 → 3.76) | linked / staged / selective | 0.331 / 0.306 / 0.242 | 0.449 / 0.446 / 0.350 | 2.04 / 1.96 / 1.17 | 74.4 / 75.8 / 60.4 |

- **Cold copy cost.** The kept copy of the whole set, made with the recipe's `cp -L` lines, took 0.075, 0.080 and
  0.078 s for 124.1 MiB. It wrote 254,856 blocks of 512 bytes and read none. The selective copy took 0.002 s for
  2.0 MiB. Linking all 241 entries took 0.015–0.017 s.
- **Recipe.** The copy interval is an upper bound: from the start of the process to the start of the first module,
  so it includes bash and `mktemp`. The first run of each repetition took 0.066–0.116 s. The other runs had medians
  of 0.061, 0.079 and 0.059 s. A whole run with 2 modules took 0.825–2.08 s and 3.1–5.0 s of CPU. Each run writes and
  then removes a 124.1 MiB copy, so its disk peak is at least the size of the working set.
- **Memory.** The wildcard modes peaked at 72.2–78.6 MiB per javac, and the selective list at 57.9–65.8 MiB (all
  runs). Compiling the 1,921 library classes took 160 MiB. A whole run held 276 MiB on disk.
- Selective had lower CPU and RSS than the two wildcard modes in every run. Linked and staged overlapped. These are
  observations on 241 small local jars under concurrent load, not a speed result.

## Not available or not compared

- **A slow mount.** `/mnt/c` and 9p links were not measured, because that needs files outside the lab. Linked and
  staged therefore differ here only by link indirection on ext4. The historical 167.77 s and 133.52 s figures in
  PERFORMANCE.md were not reproduced.
- **A real distribution.** Neither thousands of entries, 2.3 GiB nor 794 same-name/different-content jars were
  measured. No approved distribution input exists. The Gradle wrapper, the vendor plugin and Slot-o-Matic are not
  involved.
- **`build-module --compile-only` itself.** Its `javac -version` probe JVM and its temporary class directory are not
  included. The shim reproduces only its flags and its class path. #1748 was not addressed.
- **Home absent.** Not applicable: an adapter compile needs a home, and `--compile-only` refuses without one.
- **OS-cold.** The page cache was not dropped, because that is a global change. Every copy read 0 blocks from
  disk, so "cold" means first in the run.
- **Resources not measured.** The peak memory of the whole process tree, the disk peak during the recipe, I/O bytes
  by `rchar`, `host-budget` and parallel workers. `ru_maxrss` includes the forked Python image (about 26 MiB)
  before the exec. The JVM figures are above that floor.
- **An automatic selective resolver.** None exists, and none was built. The list was declared by hand and checked
  with `-verbose`.

## Isolation notes

- The experiment wrote only to `n4-platform/.lab/java-fixture-locality-*`, apart from the possible crash dumps below.
  No install, live operation, credential or real distribution was used, and no Git mutation was made. Outside the
  worktree it read only the JDK 8 and the system tools in `/usr/bin` and `/bin`.
- **WSL core dumps.** In the first two runs the budget case did not yet ignore SIGXFSZ. `cp` died with
  `File size limit exceeded (core dumped)`, exit 153, once per run. With this host's `core_pattern` the kernel passes
  such a dump to the WSL crash helper even when `ulimit -c` is 0, so the dump may have been written outside the lab.
  The third run ignores the signal (`trap "" XFSZ`), and `cp` then reports EFBIG and exits 1. A budget test must
  ignore SIGXFSZ.
