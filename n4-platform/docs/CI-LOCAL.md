# Compare committed NEXT with Stable in local CI

After committing your candidate, run this from the NEXT root on Linux:

```bash
PATH=/home/linuxbrew/.linuxbrew/bin:/usr/bin:/bin scripts/ci-local.sh --next
```

Use a trusted PATH with the real Go toolchain first (not a wrapper), Bash, Git, coreutils and Python 3 with the tar `data` filter. Use `feature/n4-engineering-platform`. The focused launcher pins HEAD; the real runners also check the branch and reject detached HEAD. The automatic selector uses ordinary Git checkout trust before starting the isolated comparison. Keep the [pinned Stable objects](BASELINE.md) available locally, Java 8 at `/usr/lib/jvm/java-8-openjdk-amd64` and `n4-platform/.lab/` ignored, writable and free of symlink crossings. Allow room for several cold Go caches. No checkout, install or deployment is needed.

A **full default replay** (`scripts/ci-local.sh`) on that branch automatically runs the same command as its last local step, `NEXT black-box comparisons`. Other branches, `--list`, `--only`, explicit `--ci-file` and `--changed` (including push ranges) keep their original workflow or lint scope. A successful lint run is **not** comparison evidence. `--next` takes no other options and does not replay the workflow.

## Black-box rule

Python may prepare synthetic inputs, launch programs, measure and compare observable results. **Do not reimplement the Go engine in Python** or substitute a Python unit test for running the built binaries, public CLI and Go tests. The runners are working-tree scripts; they export engine sources from Git, never from uncommitted edits. Both get the same resolved `HEAD` commit.

1. [Dispatch](DISPATCH.md) builds `n4kit`, invokes each export's `n4kit.sh` and runs `N4KIT_CHECK=1 go test -v ./internal/n4kit`, including the table check.
2. [Workloads](WORKLOADS.md) builds `build-module` and `n4lint` and exercises their public commands, including compile errors and interruption. The default repetitions and negative controls stay enabled.

## Isolation and results

On WSL, the NEXT-only entry checks `/mnt/c` before creating its workspace or building the host check.
Fewer than 60,000,000,000 bytes (60 decimal GB) available blocks the comparison with exit 3. Equality passes.
The host budget still applies. Both runners reuse the [sealed pair](DISPATCH.md#shared-inputs-private-outputs).

The focused command starts with `env -i` and PATH only, before any workflow temp files or tool provisioning. It creates a private `.lab/next-ci-*` workspace for the standard host-budget check, HOME, TMPDIR, XDG and Go caches. Git uses no personal or system configuration. The runners use `python3 -I -B`, private per-side environments, `GOPROXY=off` and `GOTOOLCHAIN=local`. An unusable lab blocks the check; there is no host-temp fallback. The rest of a full replay keeps its usual environment and caches. Each run leaves its private build cache in the lab. The host gate sees this cold cache, not the size of any shared cache; its disk and process checks still apply.

Read both runner summaries and stderr. Once started, a failed comparison does not hide the next result. Keep the private `.lab/dispatch-*/record.json` and `.lab/workloads-*/record.json` for each run; do not stage lab directories or raw streams.

| `--next` exit | Meaning |
|---|---|
| 0 | Both comparisons passed. Not a live-station or performance certification. |
| 1 | A comparison, expectation, build or test failed. |
| 2 | Invalid invocation or runner usage. |
| 3 | BLOCKED: missing prerequisite, isolation or infrastructure failure. No parity claim. |
| 4 | Host budget exceeded. Wait or free resources before retrying. |

The larger runner status wins (unexpected statuses count as 3). In a full replay any nonzero result prints the step's exit code and counts as a failure in the usual summary (overall exit 1).
