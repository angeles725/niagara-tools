# Development order — phases 2–7

Start with a reproducible comparison, not a rewrite. Each row ends at the corresponding [acceptance gate](ACCEPTANCE-CRITERIA.md). Use the [isolation policy](ISOLATION-POLICY.md) for all work. Phase 2 delivered its offline baseline ([BASELINE](BASELINE.md)). The [comparison](COMPARISON.md) records P3–P7 offline results and outstanding gates.

| Phase | Depends on | First useful delivery |
|---|---|---|
| 2. Engineering Lab | Phase 1 reference and isolated checkout | Replayable offline comparison of the current CLI against NEXT |
| 3. Engine Foundations | P2 executable contracts | One existing offline operation behind an internal application API, preserving its CLI |
| 4. Performance | P2 measurements and P3 target model | One measured bottleneck fixed with unchanged results |
| 5. CLI Evolution | P3 outcome model and P2 compatibility cases | Opt-in structured diagnostics for the first operation |
| 6. Context Engineering | P5 result contract and source inventory | Bounded, cited context for one engineering decision |
| 7. Agent Integration | P6 retrieval, P2 comparison harness and relevant P4 measurements | Compare existing roles with and without Niagara context on matched tasks |

## P2 — first session backlog

1. Verify the pinned reference and local lab as described in [the handoff](SESSION-HANDOFF.md). Inventory existing Go/Bats tests and benchmark tools. Reuse their public entry points.
2. Reproduce the 12 dispatch cases in a fresh isolated run. Capture exit, stdout and stderr separately; include a deliberate mismatch in a scratch fixture to prove the comparison fails correctly.
3. Add matched synthetic workloads incrementally: pure Java tests, compile-only, lint, invalid dependency and interrupted operation. Use a matching licensed toolchain only when already available and permitted. Never copy customer data.
4. Reproduce the reported #1748 timeout with a two-class fixture and 14 tests, with and without a target home. Separate discovery, classpath, compiler, test and shutdown time. A timeout is a sample, not a diagnosis.
5. Freeze the first baseline and measurement procedure. Record predeclared acceptable variation before evaluating a change. Retain raw results locally and a sanitized summary with reproducible commands.

**P2 status:** [BASELINE](BASELINE.md) records steps 1–3 and 5. Step 4 has its timing record, but #1748 was not reproduced. Reproducing it needs an approved read-only distribution input.

## P3–P5 — evolve one path end to end

- **P3:** inspect `go/internal/{buildmodule,puretest,reportmodule,verifymodule,hostbudget}`. Choose the smallest proven seam. Model project root, selected distribution, profiles, inputs, effects and outcome. Test missing vs intentionally empty parts and unrelated siblings (#1744, #1745, #1749). Keep existing launchers.
- **P4:** use the P2 evidence for #1748 and #1567. Compare linked files, the existing opt-in batch recipe and selective resolution. Include cold copy cost, invalidation, memory and disk limits. Reuse current gate timings and concurrency controls; add no scheduler or cache without measured need.
- **P5:** extend `n4kit` through existing dispatch and exit tables. Preserve legacy output by default. Add only the smallest explicit machine-readable surface needed for actionable failures. Update help, generated documents and tests together.

## P6–P7 — select evidence, not more agents

- **P6:** route intent → plan required evidence → retrieve → budget. Try the dashboard scenario and its negative controls in the [lab README](../README.md). Compare local references against optional `niagara-go` lookups; retain uncertainty when a source is missing.
- **P7:** exercise the same scenario through existing Gentle roles with scoped briefs. Pair the same model, task and fixture. Measure the whole session, including children. Do not install profiles or change global settings. Produce the capability-by-capability recommendation.

Refresh issue status before treating an ID as an implementation gap. If a phase is blocked, only advance work whose dependencies are actually satisfied. Passing a gate never authorizes deployment.
