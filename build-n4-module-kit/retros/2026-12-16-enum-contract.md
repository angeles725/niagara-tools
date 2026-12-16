<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · enum-contract

**Session**: #1178 · Static instances in frozen enums and singletons
**Delta count**: 0

## What happened
The enum example suggested a null check for a lookup that throws. The singleton note did not distinguish
between the documented instance field and a source-order check based on a station failure.

## Evidence
- The strict frozen lookup disables dynamic fallback. [ev: build-n4-module-kit/types/value-types.md]
- D6 separates the field contract from the lab diagnostic. [ev: build-n4-module-kit/types/issues-and-gotchas.md]
- The citation test follows the generated link. [ev: tests/lint-doc-citations.bats] [ev: tests/lint-instance-type-order.bats]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Check the missing-member branch of the actual overload before advising a caller how to handle failure.
