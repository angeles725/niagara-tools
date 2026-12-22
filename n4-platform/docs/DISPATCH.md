# P2 dispatch replay — Stable vs NEXT

`n4-platform/dispatch.py` replays the 12 `n4kit` dispatch cases of the [P2 gate](ACCEPTANCE-CRITERIA.md#p2--engineering-lab) on the pinned Stable commit and on a NEXT commit, and compares them byte for byte and by status. It reuses the existing launcher (`build-n4-module-kit/toolbelt/n4kit.sh`), the `go/cmd/n4kit` command, its tests and the generated exit table; it adds no CLI feature.

```bash
python3 -I -B n4-platform/dispatch.py                     # baseline 2dfa6344b vs HEAD
python3 -I -B n4-platform/dispatch.py --candidate <rev>   # another NEXT commit
python3 -I -B n4-platform/dispatch.py --inject stdout     # negative control: must FAIL (status, stdout or stderr)
```

Run each of them as the final command of the [lab README](../README.md) subshell, so `TMPDIR`, `HOME` and the XDG directories are in `n4-platform/.lab/`. The focused tests build nothing and run no git, but their scratch directories go to `TMPDIR`; they refuse to start (exit 2) unless `TMPDIR` is an existing directory inside `n4-platform/.lab/`:

```bash
lab="$PWD/n4-platform/.lab"   # from the NEXT root; the README subshell creates $lab/tmp and $lab/home (mode 0700)
env -i TMPDIR="$lab/tmp" HOME="$lab/home" PATH=/usr/bin:/bin /usr/bin/python3 -I -B n4-platform/test_dispatch.py
env -i TMPDIR="$lab/tmp" HOME="$lab/home" PATH=/usr/bin:/bin /usr/bin/python3 -I -B n4-platform/test_storage.py
```

Exits: `0` PASS · `1` FAIL (a mismatch, a failed expectation, build or test) · `2` usage · `3` BLOCKED (a prerequisite or isolation check failed, or an infrastructure error such as an unreadable archive, a program that cannot start or a full disk; the run proves nothing). The summary goes to stdout, a BLOCKED reason to stderr. Once the run directory exists, a BLOCKED run also writes `record.json` with that reason; if the lab cannot take it, a second stderr line says so. Paths in both are shown as `<run>` and `<repo>`.

## Shared inputs, private outputs

Dispatch, [workloads](WORKLOADS.md) and [pure timing](PURE-TIMING.md) check space before preflight. Below
60,000,000,000 available bytes on `/mnt/c` they exit 3; equality passes. An unreadable drive or a missing WSL
mount also blocks the run. Outside WSL an absent mount needs no check.

The three runners use one read-only source pair in `.lab/exports-v1/` per exact baseline and candidate commit.
On a miss, a locked writer extracts each distinct commit with the tar data filter and publishes the complete
pair by rename. On creation and reuse, Git's file list, blob IDs and executable bits must match. A writable,
linked, incomplete or inconsistent cache entry blocks the run; the runners do not repair or delete it.
Only sources are shared. The per-run byte count excludes this cache.

## What one run does

1. **Preflight, read-only.** The script's worktree is its Git top level, the branch contains the first NEXT commit `e439ec287` and is not `main` or a detached HEAD, the baseline tree is `fad5954ba8010f464db28725dc57fef0fe1f305e`, `n4-platform/.lab/` is ignored and Java 8 is at `/usr/lib/jvm/java-8-openjdk-amd64`. Git runs with no system or personal configuration.
2. **Fresh private lab.** A new `n4-platform/.lab/dispatch-*` directory (mode 0700) holds one `baseline/` and one
   `candidate/` tree, each with its own HOME, XDG, TMPDIR, Gradle home, Go cache and output. A lab path that is or
   crosses a symlink is refused.
3. **Export from Git, not the working tree.** The shared inputs are `go/`, the kit's `toolbelt/n4kit.sh`,
   `EXIT-CODES.md` and `toolbelt/java/`, plus `n4-platform/docs/CONTEXT.md` and `PLAN-JSON.md` when tracked. Older
   revisions keep their own layout. The verb tools are absent: a help case running one would fail with "tool not found".
4. **Real Go, offline clean environment.** The first `go` on PATH that is an ELF binary is used, resolved to its toolchain directory, so the memcap wrapper script is skipped. The environment is the [lab README](../README.md) one (`env -i`, `GOPROXY=off`, `GOTOOLCHAIN=local`, `GOMAXPROCS=2`, `GOFLAGS=-p=1`), with private directories per side. The resolved `go` and `java` are checked, not only the variables.
5. **No shared links.** Only `n4kit.sh`, `go-tool.sh` and `go.mod` are copied into the run's launcher tree. From the
   sealed sources, `go build -buildvcs=false -o <side>/src/go/bin/n4kit ./cmd/n4kit` gives that launcher a fresh,
   unstamped binary. The run checks both trees for effects and fails on a stamp, link or `niagara-tools` cache after
   cases or tests.
6. **The 12 cases**: `help`, `completion bash`, `exit-codes`, `exit-codes --markdown`, `bad-verb` and `help <verb>` for `new build deploy lint state doctor verify`, through each side's own `n4kit.sh` with no stdin. Status, stdout and stderr are captured separately. A case times out after 60 s and its process group is killed; a timeout never matches.
7. **Expectations on both sides.** `bad-verb` exits 2. Every `help` exits 0 with an empty stderr. `exit-codes --markdown` equals that side's tracked `EXIT-CODES.md`, which judges the text of both `exit-codes` cases: a new code is no difference from the baseline. The cases leave the export unchanged.
8. **Tests.** `N4KIT_CHECK=1 go test -v ./internal/n4kit` in each export. It passes only if `TestCommittedTableIsCurrent` actually ran and passed, not if it was skipped, and the tests leave the export unchanged.
9. **Negative control, every run.** The baseline's first case is perturbed in a scratch copy, once per field (`status`, `stdout`, `stderr`). The comparison must report exactly that field. `--inject <field>` applies the same perturbation to the candidate's real comparison, and that run must end FAIL with exit 1.

## The record

`<run>/record.json`, with paths replaced by `<run>` and `<repo>`, records:

- the scenario, baseline and candidate commits, trees and export archive sha256, and whether the worktree was dirty (it is not exported);
- resolved `go`/`java`/`bash`, the Go and Java versions, the git version, and the sanitized runner, case command and environment;
- per case and side: status, stdout and stderr sha256 and sizes, wall and child CPU time, timeout, mismatching fields and failed expectations;
- negative controls, checks, effects of the cases and the tests on the export, lab size, the verdict and a per-side **fingerprint** of the 12 results. The fingerprint is taken before `--inject`, so clean repeats can be compared by that one line.

Raw streams stay in the private lab: `<run>/<side>/out/{build,caseNN,test}.{stdout,stderr}`. Do not stage `.lab/`.

## Limits

- **One sample per run.** The Go build is cold (a fresh Go cache per side). The cases are warm (the prebuilt binary). Timings are informational, not a benchmark: P4 owns alternating cold/warm samples.
- `max_child_rss_kb` is the largest single child process so far, not a process-tree sum. CPU is the sum of child CPU time per command.
- Niagara distribution, Gradle wrapper and vendor plugin are **not applicable**: no case builds a module. Model usage is **not applicable**.
- Only the dispatch surface is compared. Verb tools, builds and live operations are outside this replay; `deploy` and `verify` are run only as `help`.
- Each run keeps about 240 MB under `.lab/` (mostly the two Go caches).
