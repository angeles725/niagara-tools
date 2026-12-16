<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · audit-context

**Session**: #1178 · Context and audit attribution
**Delta count**: 0

## What happened
A handler may receive a caller context but never use it. The audit contract concerns the context passed to the actual
modification, not whether the handler mentions a variable.

## Evidence
- Separate the audit requirement from the heuristic for unused parameters. [ev: build-n4-module-kit/types/security.md]
- Resolve the rule's generated Doc link to the audit reference. [ev: tests/lint-doc-citations.bats]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- A missing warning cannot establish that someone can attribute the change to the caller.
