<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · persistence-flags

**Session**: #1178 · Graph persistence and recovery events
**Delta count**: 0

## What happened
The change callback and the timer checks both flag frequent writes but filter different properties. Cite the two
storage contracts separately, without attributing the kit's cadence thresholds to the framework.

## Evidence
- Callback scope and timer scope. [ev: build-n4-module-kit/types/issues-and-gotchas.md] [ev: build-n4-module-kit/types/logic.md]
- Different slot filters. [ev: go/internal/lint/rules/persisthotwrite/persisthotwrite.go] [ev: go/internal/lint/rules/persisthotwrite/timer.go]
- Generated references. [ev: tests/lint-doc-citations.bats]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Excluding events from recovery recording is not the same as excluding a property from a graph save.
