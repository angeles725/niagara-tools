<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · action-citations

**Session**: #1178 · Action scheduling and user context
**Delta count**: 0

## What happened
The lint index needs separate references for pending action invocations and the context used in permission checks.
Keep the observed argument choice and target behavior distinct from the documented contracts.

## Evidence
- Scheduling and the custom queue hook. [ev: build-n4-module-kit/types/actions.md]
- Permission checks on component operations. [ev: build-n4-module-kit/types/security.md]
- Two checks of the generated Doc column. [ev: tests/lint-doc-citations.bats]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Coalescing says how many invocations run, not which argument survives.
