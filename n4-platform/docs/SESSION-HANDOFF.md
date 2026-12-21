# Start here — NEXT session handoff

**Active work:** [NEXT improvements](../../odd/tasks/next-improvements.md) is the only active task list. Start from
[AGENTS.md](../../AGENTS.md). Everything below is the record of finished work and its limits.

**Storage, finished:** [NEXT storage](../../odd/tasks/next-storage.md). T6 is complete: 44,488 files, 2,172,153,856 allocated bytes. Never replay that one-day exception.
T7 [results-only inventory](LAB-RETENTION.md) and T8 confirmed subset complete. The second exception removed
443,477 regenerable files (8,477,958,144 B). All 55 records and eight latest runs were verified unchanged.
No cleanup approval remains. Exclude the active pair entirely, including reads. Keep seven days and latest two.
Delivery is deferred. The previous grant for commits, worktrees, issues, push, PRs, PR inspection and merge
applies only to the session that received it. Historical logs do not grant permission in another session.

## Resume after storage integration

The storage change is validated at `fdee9c86e`. Do not ship the guide move `3631ca760` alone: dispatch needs
`dde817dde` and the help correction `943681f26`. See [integration results](COMPARISON.md#storage-integration).
Do not rerun those checks merely to reconstruct the session. Keep Stable in service. The performance and token
verdicts remain inconclusive. No publication, further cleanup or live operation is queued.

For the next decision, review the remaining differences in [the comparison](COMPARISON.md) and the
[engineering rules](ENGINEERING-RULES.md). Keep the exclusive changelog failure separate from the shared
partial-export failures. The NEXT-only storage validation is not a clean run of the frozen CI campaign.

## Frozen offline comparison

Keep Stable in service. For this finished comparison read its [task record](../../odd/tasks/next-engineering-rules.md)
and the [paired results](COMPARISON.md); Engram `niagara-tools` #23780 is an optional aid. Do not start with the historical live work below.
Historical evidence: `n4-platform/.lab/pair.WFgEIKrV`. Do not access. Stable `2dfa6344b` and NEXT `74b52a192`
are fixed even if this documentation moves HEAD. The exports intentionally omit paths outside the public allowlist.

1. Check the branch, changes and active jobs. Use the published comparison, not the private pair.
   Old `job-60` lost its exit. Its TAP counts are evidence, not a confirmed command exit.
   Do not repeat the six pilots, Go suite in isolation, measured builds, restoration, stress or CLI samples.
2. NEXT Bats and both full CI replays finished with exit 1; the status fingerprints are unchanged. Both CI runs
   failed Go and Bats, and NEXT failed the changelog gate. The resumed suites
   inherited `umask 077`. Keep the original failures even if a focused diagnosis with 022 passes.
3. Keep CN1/CN2 enabled. Do not widen the partial export or change its index. NEXT dispatch and workloads both
   passed inside the frozen CI run. Do not repeat them at those pins. Validate the new storage code separately.
4. `index.py` counted 132 wrappers on each side. Keep `go-count.py`, not the earlier draft `count.py`.
   CPU/RSS was measured inside the sandbox (`*/resources/summary.json`); do not repeat these builds.
5. Keep `.atl/`, `.pi/`, `.lab/`, the historical thermostat note and live-closure log separate.
   The experiment excludes installations, Pi configuration, RPC telemetry and station operations.

## Historical live evidence — not the current task

**Deferred: authenticated MinimalDash HTML/XHR and complete request accounting.** The
[live follow-up](MINIMALDASH-LIVE-415.md) verified the facade, servlet health and an offline restore and rollback of
the complete configuration graph. It did not boot a restored runtime. Keep Stable in service. The
[Supervisor trial](SUPERVISOR-415.md) installed both signed parts and started the test station after the earlier
[offline checks](GRADLE-415.md). A later removal and return of the two JARs confirmed their original bytes and a new
startup, not application behavior or a configuration restore. Do not repeat the removal. Check current process state
before any further action; do not start a second copy. See [comparison](COMPARISON.md) and
[next gates](NEXT-GATES.md). The [baseline](BASELINE.md) remains pinned.

The [NextProbe trial](NEXTPROBE-415.md) verified both conversions first in NRE and then in the running station. `WsDemo/NextProbe` and its Wire Sheet placement were saved and checked on disk. Resolve the module signer chain warning separately from station HTTPS trust. The [original retrospective](retros/2026-12-19-nextprobe-native-trial.md) covers the detached test only. [NextThermostat](NEXTTHERMOSTAT-415.md) exercised linked demand and confirmed NextProbe after restart. Do not reinstall to test connectivity.

The [adapter recheck](REAL-JAVA.md) passed for the original four-JAR layout, not linked mirrors. The
[selector](CONTEXT.md) prioritizes operational checks but still requires inspection of omitted evidence.
[Review accounting](METRICS.md) and [two new requests](ATTRIBUTION.md#two-request-experiment) are partial, not
session-wide telemetry. Do not rerun the RPC scripts or change Pi settings; the operator owns recovery. For
[local CI](CI-LOCAL.md), share ordinary Git caches but keep measurements in the private lab. Historical record:
`odd/tasks/next-live-closure.md`.

Before building or comparing revisions, read the [engineering rules](ENGINEERING-RULES.md) for Go builds,
cache growth, file limits, token accounting and evidence requirements.

## Open the right workspace

With any agent, open `~/modulos_niagara_n4/n4-engineering-platform`, branch `feature/n4-engineering-platform`. The sibling `../niagara-tools` is Stable. Read the [goal](MASTER-GOAL.md) and [isolation policy](ISOLATION-POLICY.md) first. The separate `niagara-research` session cannot register this worktree as part of its own clone.

```bash
pwd -P
git rev-parse --show-toplevel
git branch --show-current
git status --short
git worktree list
git merge-base --is-ancestor e439ec287c424f460967546f5fb6e668ba778d13 HEAD
git rev-parse '2dfa6344b600b1ce6c5eea40416b0395ae3d450b^{tree}'
git check-ignore n4-platform/.lab/results/probe
```

The baseline tree must be `fad5954ba8010f464db28725dc57fef0fe1f305e`. The phase 1 commit is an ancestor, not a required current HEAD. Do not use moving `origin/main` as the comparison target.

## Recover evidence selectively

Engram resolves this worktree to `niagara-tools` via the Git remote. Start with its pinned map #23783.
For lab history, Niagara behavior or performance, search `project: "niagara-research"` explicitly and read the
matching observations in full. Check historical rules against the pinned code before using them as gates.

- Local setup and dashboard reference: [lab README](../README.md). The Phase 2 records, their figures and the commands that reproduce them are in [BASELINE](BASELINE.md). They compare status and output, not Gradle builds. Recreate a missing record rather than treating a missing local file as a failure of the product.
- NEXT tracking: `odd/tasks/n4-next-isolation.md` and Engram project `niagara-tools`, topic `odd/n4-next-isolation/tasks`. Reviewed NEXT task records are versioned; Engram is a local continuity aid. Historical permissions in logs do not grant publication rights.
- Architecture source: `~/niagara-research/docs/n4-ecosystem/`, branch `docs/n4-ecosystem-phase0`, revision `54fe299a928f779db5160b0a3d73bb9c6c14fef0`. Read only the needed section at that revision. If the checkout moved, use `git -C ~/niagara-research show 54fe299a928f779db5160b0a3d73bb9c6c14fef0:docs/n4-ecosystem/VISION.md` without changing branches.
- Start with `CAPABILITY-MATRIX.md` and `CLI-SPEC.md` for P2; `ENGINE.md`, `PERFORMANCE.md` and `RESILIENCE.md` for P3–P5; `CONTEXT-ENGINEERING.md` and `AGENTS.md` for P6–P7. Use `ROADMAP.md` as a dated issue map, not current tracker truth. Engram project `niagara-research` has the architecture decision under `architecture/build-n4-module/engine-interfaces-station-boundary`.
- Historical kit work already includes Java 8 fixes, a temporary batch classpath recipe and a command map (#1740–1742). Do not replay old worktrees. A past 4.14 compile-only speedup is not a Gradle benchmark. The [synthetic](BASELINE.md) and [distribution-backed](GRADLE-415.md) checks did not reproduce #1748; no cause was assigned.

## Resume after any interruption

Reconcile the active task record, Engram, branch, diff and last verified commit. Inspect existing jobs and unresolved review state before launching anything. Do not repeat a pending operation. Record phase, scenario, exact commands, evidence location, verdict, blockers and next safe step after each unit. Follow the [plan](DEVELOPMENT-PLAN.md) and [acceptance gates](ACCEPTANCE-CRITERIA.md). The launch message above is a template, not authorization by itself.
