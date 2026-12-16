<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · runtime-citations

**Session**: #1178 · registration and valid samples
**Delta count**: 0

## What happened
The service guide conflated returning compatible registration keys with the kit recommendation to include the
concrete type. The logic guide used “not-ok” where the failed-read rule discusses validity.

## Evidence
- The service registration guide describes lookup. The interface source explains the returned types.
  [ev: build-n4-module-kit/types/service.md §1, corpus B1419 §1419.1]
- The official aggregation example tests validity before adding a sample. It does not set a control fallback.
  [ev: build-n4-module-kit/types/logic.md, corpus B1141 §1141.3]
- LDC-runtime failed on the previous service row. After both guide changes, exactly those two Doc cells gained
  citations, from 68 to 70 of 132. [ev: tests/lint-doc-citations.bats]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Cite the narrow API or example beside the policy and state what the kit adds.
