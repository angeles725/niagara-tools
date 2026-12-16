<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · timers-retention

**Session**: #1567 F4 · timer analysis memory
**Delta count**: 0

## What happened
The timers checks retained derived text and method data across the input tree. A shallow per-file view
keeps this data local to one file, without clearing cached data that other rules might use.

## Evidence
- Eight alternating measurements on 1,600 synthetic Java files, 100 methods per class, GOMAXPROCS=2:
  median peak RSS fell from 100,584 to 39,214 KiB. [ev: local /usr/bin/time runs, lint-timers]
- The old and new CLIs agreed on status and both output streams in 160 cases. [ev: local differential]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Preserve pass order and partial diagnostics when changing traversal order.
- This limits derived data, not the size of raw inputs or emitted findings.
