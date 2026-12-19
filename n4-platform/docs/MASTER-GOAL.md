# NEXT — build a measurable alternative to the current kit

**Outcome:** deliver a locally usable, independently testable N4 Engineering Platform candidate for phases 2–7. Demonstrate which capabilities outperform Stable, which should stay unchanged and which lack evidence. The goal is a recommendation, not an automatic migration.

**Status:** active. Phase 2 has frozen an offline A/A baseline ([BASELINE](BASELINE.md)). See the [offline comparison](COMPARISON.md) for P3–P7 results and outstanding certification gates. Start from [the handoff](SESSION-HANDOFF.md). The human request in the NEXT session sets the execution scope. This file grants no permissions and starts no background agent.

## Product boundaries

- Keep Gentle Shell + Gentle AI as the primary workspace. Let Pi handle sessions and compaction, ODD coordinate work, RDD govern applicable review, Engram retain decisions and CodeGraph suggest relationships. Verify graph results against source and tests.
- Evolve [n4kit](../../go/internal/n4kit/verbs.go), not a competing CLI. Keep deterministic module operations usable without a model, orchestrator, research checkout or station.
- Put engineering logic behind a small internal Go API. Keep the context selector inside the engine. Use versioned research CLI results for optional evidence; keep live station authority in MCP-N4.
- Treat architecture, performance, kit maintenance and runtime verification as specializations of existing roles first. Preserve the current skill as the operational reference.

## Before adding anything

For each capability, identify the existing command and options, Go owner, related issues, applicable tests, external provider and remaining gap. Check whether a better invocation, fixture or document is enough. Prefer reuse, then extension, then a new component. Record one evidence-backed decision per gap; avoid duplicate registries, caches, schedulers and orchestrators.

## Execution agreement

1. Follow the [isolation policy](ISOLATION-POLICY.md) throughout. Use the [plan](DEVELOPMENT-PLAN.md) for order and the [criteria](ACCEPTANCE-CRITERIA.md) for completion.
2. Within authorized scope, make routine technical decisions, reproduce defects, test before behavior changes, implement a small unit, check it and record the evidence. Do not ask for approval at each ordinary step.
3. Delegate only when justified. Share bounded evidence references. Keep authorship separate from required independent verification. Never self-grant a review, deployment or access authorization.
4. If a fixture, license, permission or external decision is missing, isolate the affected claim and continue independent work. Do not count blocked work as complete. Resume from a recorded checkpoint, not an assumed successful run.

## Final deliverable

A reproducible local candidate, comparison report by capability, test and resource results, unresolved risks, instructions to reproduce and a **keep / extend / replace / defer** recommendation. Report skipped or unverified targets explicitly. No installation, retirement, publication or rollout follows from a passing result.
