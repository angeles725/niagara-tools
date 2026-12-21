# Protect Stable during every NEXT experiment

**Keep development writes inside NEXT and its isolated lab.** The sole station exception is described below. Git worktrees share objects, refs, configuration and hooks. A separate directory is not a sandbox. Do not rely on the branch name alone.

## Before any mutation

1. Confirm `pwd -P`, `git rev-parse --show-toplevel`, `git branch --show-current`, `git status --short` and `git worktree list`. Match the path and branch in [the handoff](SESSION-HANDOFF.md), or work in your own worktree on a `feature/next-*` branch cut from NEXT. Stop if operating in Stable or if paths resolve outside the intended tree.
2. Preserve unrelated files and existing local changes. Record Stable's HEAD and status read-only. If Stable moved independently, keep the pinned baseline; never reset, clean or switch Stable to match it.
3. Verify `git check-ignore n4-platform/.lab/results/probe` succeeds. Keep lab directories private. Check output paths and symlink destinations before writes. Never stage `.lab/`, `.atl/`, `.pi/`, customer material or machine-generated state. For NEXT, stage only reviewed, sanitized task records matching `odd/tasks/next-*.md`, `odd/tasks/nextprobe.md` or `odd/tasks/n4-next-isolation.md` under `odd/tasks/`. Select files explicitly.
4. Use the clean subshell in the [lab README](../README.md) as the starting point for each experiment. Replace only its final command with a reviewed offline invocation. Never source a personal environment. Keep HOME, XDG directories, temporary files, Go caches and Gradle home local. Check actual binary resolution, not only environment variables.

## Operational boundaries

The operator separately authorized the disposable **Prueba_4_15** lab (local Supervisor 4.15.6.20), including protected deployment, restart, linked simulations and save. Confirm identity, check scope, use normal gates and verify results. The local MCP transport decision is not a global trust change. This exception never covers field devices, clients, JACEs, Stable or other stations. The table gives the default outside this exception.

| Allowed in scope | Not allowed by the NEXT goal |
|---|---|
| Read tracked reference code and existing public contracts | Modify Stable, shared Git configuration, hooks, global skill configuration or agents |
| Build from pinned sources into local lab paths | Install binaries on the normal PATH, replace the current skill or change global NIAGARA_HOME |
| Synthetic fixtures and approved read-only distribution inputs | Modify mirrors, copy entire installations by default or adapt customer projects |
| Local diagnostics, simulated failures and isolated comparison | Personal signing profiles, private credentials, station access, deployment or automatic recovery writes |
| Reviewable local feature commits under the active workflow | Push, publish, merge, close issues or adopt NEXT without independent authorization |

Use real Java 8 for this kit, the project wrapper and matching vendor plugin. Do not replace them with system Gradle or a newer JDK to make checks pass. Missing dependencies block the relevant test. Never use `deploy`, live `verify`, station probes or installation commands as a smoke test.

## Which caches can be shared?

- **Ordinary Git operations:** use normal Git and the existing hooks. A hook may build `kit-state` in a shared, source-keyed binary cache. That is expected, not a Stable installation. Do not redirect all commits through a lab wrapper, change `core.hooksPath`, enable worktree-specific settings or edit hook scripts. No cache purge is part of this policy.
- **Builds, tests and measurements:** start with an explicit environment and private `.lab/` paths for HOME, TMPDIR, XDG, Go and Gradle. Keep reports separate from rebuildable caches. Never run `git add`, a concurrent build or a commit while a comparison is sampling status. `GOCACHE_TRIM=0`, when needed, belongs to a single invocation only.
- **Tool settings are not caches.** Changing HOME alone cannot isolate an inherited agent directory. Never send settings mutations to a configured client from a benchmark. `--no-session` does not prevent that write. See the [measurement incident](ATTRIBUTION.md#two-request-experiment). No automated recovery is authorized.

The [local comparison](CI-LOCAL.md) runs with private caches and ignores global Git settings. In a shared checkout requiring personal `safe.directory` entries, normal branch selection can succeed but the isolated comparison can still refuse the checkout. Use a checkout owned by the test user, not a global trust change.

## Temporary files

Run `/usr/bin/python3 -I -B n4-platform/test_scratch.py` from NEXT after creating the private lab. It simulates a cached Python default in a separate lab directory and checks the Java recipe. The [dispatch](DISPATCH.md) and [workload](WORKLOADS.md) suites require their own lab `TMPDIR`, even under test discovery. Pass explicit lab destinations to `mktemp` and `tempfile`; an interpreter can cache a previous default. For Java 8 set `java.io.tmpdir` and disable HotSpot perf data on both `java` and `javac` (`-J` for the compiler). Keep worker logs in a run-specific lab directory too.

## After each unit

Inspect the diff, generated paths, cache destinations and Stable status. Check that no experiment altered external state outside the authorized scope. Preserve unexpected changes and report discrepancies; never erase somebody else's edits. Limit cleanup to known, disposable outputs of the current isolated run. If an effect is uncertain, stop that operation and reconcile it before retrying. Back out a candidate by selecting the existing Stable workflow, not by overwriting it.
