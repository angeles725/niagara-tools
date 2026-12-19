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
```

Exits: `0` PASS · `1` FAIL (a mismatch, a failed expectation, build or test) · `2` usage · `3` BLOCKED (a prerequisite or isolation check failed, or an infrastructure error such as an unreadable archive, a program that cannot start or a full disk; the run proves nothing). The summary goes to stdout, a BLOCKED reason to stderr. Once the run directory exists, a BLOCKED run also writes `record.json` with that reason; if the lab cannot take it, a second stderr line says so. Paths in both are shown as `<run>` and `<repo>`.

## What one run does

1. **Preflight, read-only.** The script's worktree is its Git top level, the branch is `feature/n4-engineering-platform`, the baseline tree is `fad5954ba8010f464db28725dc57fef0fe1f305e`, `n4-platform/.lab/` is ignored and Java 8 is at `/usr/lib/jvm/java-8-openjdk-amd64`. Git runs with no system or personal configuration.
2. **Fresh private lab.** A new `n4-platform/.lab/dispatch-*` directory (mode 0700) holds one `baseline/` and one `candidate/` tree, each with its own HOME, XDG, TMPDIR, Gradle home, Go cache, export, and output. Nothing from an earlier run is read, so a repeat rebuilds the baseline from Git alone. A lab path that is or crosses a symlink is refused.
3. **Export from Git, not the working tree.** `git archive <commit> -- go build-n4-module-kit/toolbelt/n4kit.sh build-n4-module-kit/EXIT-CODES.md`, extracted with the tar `data` filter (a Python without it is BLOCKED). Any link or special entry is refused. Every later hash of the export first checks the tree, its root included, and refuses a link or special file before opening anything; files are opened without following links and without blocking. The verb tools are not exported on purpose: a `help <verb>` that ran its tool would fail with "tool not found".
4. **Real Go, offline clean environment.** The first `go` on PATH that is an ELF binary is used, resolved to its toolchain directory, so the memcap wrapper script is skipped. The environment is the [lab README](../README.md) one (`env -i`, `GOPROXY=off`, `GOTOOLCHAIN=local`, `GOMAXPROCS=2`, `GOFLAGS=-p=1`), with private directories per side. The resolved `go` and `java` are checked, not only the variables.
5. **No shared links.** `go build -buildvcs=false -o go/bin/n4kit ./cmd/n4kit` runs inside the export after extraction, so `go-tool.sh` sees a binary newer than every source and neither hashes it nor links it into the shared `niagara-tools/bin` cache. The run fails if a stamp, a symlink or that cache appears after the cases or after the tests.
6. **The 12 cases**: `help`, `completion bash`, `exit-codes`, `exit-codes --markdown`, `bad-verb` and `help <verb>` for `new build deploy lint state doctor verify`, through each side's own `n4kit.sh` with no stdin. Status, stdout and stderr are captured separately. A case times out after 60 s and its process group is killed; a timeout never matches.
7. **Expectations on both sides.** `bad-verb` exits 2. Every `help` exits 0 with an empty stderr. `exit-codes --markdown` equals that side's tracked `EXIT-CODES.md`. The cases leave the export unchanged.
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
- Each run keeps about 240 MB under `.lab/` (mostly the two Go caches). Remove old `dispatch-*` directories only by hand, as disposable outputs of a finished run.
