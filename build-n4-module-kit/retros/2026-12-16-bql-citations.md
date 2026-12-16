<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · bql-citations

**Session**: #1178 · BQL API and query scope
**Delta count**: 0

## What happened
The query guide named two checks without identifying the corresponding API and scope contracts.
Cite each contract next to its check and separate the kit's policy from the documented behavior.

## Evidence
- Literal API and query extent references. [ev: build-n4-module-kit/types/queries.md]
- Individual Doc column checks. [ev: tests/lint-doc-citations.bats]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- A documented query scope does not establish the cost of sorting or a mandatory row limit.
