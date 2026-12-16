<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · link-activation

**Session**: #1178 · Link activation and validation
**Delta count**: 0

## What happened
The guide described link validation without citing the activation lifecycle. Distinguish the two operations and
identify the scope of the method-level warning.

## Evidence
- Activation and the separate validity check. [ev: build-n4-module-kit/types/logic.md]
- Follow the generated Doc reference to the lifecycle citation. [ev: tests/lint-doc-citations.bats]
- Examples of the method-level rule. [ev: tests/lint-code-link-check.bats]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- A method that calls `checkLink` can still ignore the result. Activation does not prove validation.
