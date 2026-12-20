# Start here — NEXT session handoff

**Next evidence needed: authenticated MinimalDash HTML/XHR and complete request accounting.** The [live follow-up](MINIMALDASH-LIVE-415.md) verified the facade, servlet health and an offline restore and rollback of the complete configuration graph. It did not boot a restored runtime. Keep Stable in service. The [Supervisor trial](SUPERVISOR-415.md) installed both signed parts and started the test station after the earlier [offline checks](GRADLE-415.md). A later removal and return of the two JARs confirmed their original bytes and a new startup, not application behavior or a configuration restore. Do not repeat the removal. Check current process state before any further action; do not start a second copy. See [comparison](COMPARISON.md) and [next gates](NEXT-GATES.md). The [baseline](BASELINE.md) remains pinned.

The [NextProbe trial](NEXTPROBE-415.md) verified both conversions first in NRE and then in the running station. `WsDemo/NextProbe` and its Wire Sheet placement were saved and checked on disk. Resolve the module signer chain warning separately from station HTTPS trust. The [original retrospective](retros/2026-12-19-nextprobe-native-trial.md) covers the detached test only. [NextThermostat](NEXTTHERMOSTAT-415.md) exercised linked demand and confirmed NextProbe after restart. Do not reinstall to test connectivity.

The [adapter recheck](REAL-JAVA.md) passed for the original four-JAR layout, not linked mirrors. The [selector](CONTEXT.md) prioritizes operational checks but still requires inspection of omitted evidence. [Review accounting](METRICS.md) and [two new requests](ATTRIBUTION.md#two-request-experiment) are partial, not session-wide telemetry. Do not rerun the RPC scripts or change Pi settings; the operator owns recovery. For [local CI](CI-LOCAL.md), share ordinary Git caches but keep measurements in the private lab. Resume from `odd/tasks/next-live-closure.md`.

## Open the right workspace

Open Gentle Shell in `~/modulos_niagara_n4/n4-engineering-platform`, branch `feature/n4-engineering-platform`. The sibling `../niagara-tools` is Stable. Read the [goal](MASTER-GOAL.md) and [isolation policy](ISOLATION-POLICY.md) first. The separate `niagara-research` session cannot register this worktree as part of its own clone.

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

- Local setup and dashboard reference: [lab README](../README.md). The Phase 2 records, their figures and the commands that reproduce them are in [BASELINE](BASELINE.md). They compare status and output, not Gradle builds. Recreate a missing record rather than treating a missing local file as a failure of the product.
- NEXT tracking: `odd/tasks/n4-next-isolation.md` and Engram project `niagara-tools`, topic `odd/n4-next-isolation/tasks`. Reviewed NEXT task records are versioned; Engram is a local continuity aid. Historical permissions in logs do not grant publication rights.
- Architecture source: `~/niagara-research/docs/n4-ecosystem/`, branch `docs/n4-ecosystem-phase0`, revision `54fe299a928f779db5160b0a3d73bb9c6c14fef0`. Read only the needed section at that revision. If the checkout moved, use `git -C ~/niagara-research show 54fe299a928f779db5160b0a3d73bb9c6c14fef0:docs/n4-ecosystem/VISION.md` without changing branches.
- Start with `CAPABILITY-MATRIX.md` and `CLI-SPEC.md` for P2; `ENGINE.md`, `PERFORMANCE.md` and `RESILIENCE.md` for P3–P5; `CONTEXT-ENGINEERING.md` and `AGENTS.md` for P6–P7. Use `ROADMAP.md` as a dated issue map, not current tracker truth. Engram project `niagara-research` has the architecture decision under `architecture/build-n4-module/engine-interfaces-station-boundary`.
- Historical kit work already includes Java 8 fixes, a temporary batch classpath recipe and a command map (#1740–1742). Do not replay old worktrees. A past 4.14 compile-only speedup is not a Gradle benchmark. The [synthetic](BASELINE.md) and [distribution-backed](GRADLE-415.md) checks did not reproduce #1748; no cause was assigned.

## One launch message for the human to send

This template starts a NEXT session. The current session's scope comes from its human request, not from this file.

> Work in NEXT only. Read `n4-platform/docs/SESSION-HANDOFF.md`, `MASTER-GOAL.md` and `ISOLATION-POLICY.md` in that directory. I authorize local development of phases 2–7 according to `DEVELOPMENT-PLAN.md` and `ACCEPTANCE-CRITERIA.md`, starting at the first unverified step. Use existing tools first, maintain ODD checkpoints and local commits, run applicable tests and reviews, and continue independent authorized work without routine confirmations. Do not change Stable, installed skills, global settings, agents, mirrors or customer projects. Do not access live stations, deploy, push, publish or merge. Respect consent gates and report blocked evidence separately. Finish with the comparative recommendation, not migration.

## Resume after any interruption

Reconcile the active task record, Engram, branch, diff and last verified commit. Inspect existing jobs and unresolved review state before launching anything. Do not repeat a pending operation. Record phase, scenario, exact commands, evidence location, verdict, blockers and next safe step after each unit. Follow the [plan](DEVELOPMENT-PLAN.md) and [acceptance gates](ACCEPTANCE-CRITERIA.md). The launch message above is a template, not authorization by itself.
