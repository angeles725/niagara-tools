<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · set-field-apply

**Session**: #1568 rR2 · declared field updates
**Delta count**: 0

## What happened
Returning early for an unchanged field ignored a busy lock. Requiring write access before checking
the snapshot then rejected legitimate no-ops on read-only files.

## Evidence
- An unchanged value respects an existing lock. [ev: TestApplyRefusesBusyLedger]
- With a writable directory, mode 0444 accepts an unchanged value but not a change. [ev: TestApplySameReadOnlyValue]
- Generated inventory summaries were checked with the producer. [ev: inventory_test.go]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Verify no-ops under the same lock, but request write access only for a change.
- Atomic replacement does not coordinate editors that ignore the lock or preserve hard links.
