<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-17 · kit · hotwrite-memory

**Session**: #1567 · Per-root lint memory
**Delta count**: 0

## What happened
Both hot write rules used to retain every Java file until the end of the root. Only files with a
property declaration can produce findings. All files still contribute accumulator names, including
files that sort after the setter. Per-root scans keep these names and defer the candidate checks.

## Evidence
- Local ABBA vs c3002a8bb, GOMAXPROCS=2, 1,600 synthetic classes with 100 getters each, 160 of them
  with a changed callback, plus one later file that increments a field. Mean peak RSS fell from 50,630 to
  22,062 KiB (changed) and 76,998 to 24,598 KiB (persist). Each rule emitted the same 160 warnings.
  Elapsed time varied; these are not CI or whole-project estimates.
- Root isolation and reporting order. [ev: go/internal/lint/joined_test.go]
- The same declaration pattern gates retention and property discovery. [ev: go/internal/lint/rules/hotwrite/hot.go]
- Later files can contribute names without being candidates. [ev: go/internal/lint/rules/hotwrite/scan_test.go]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Measure one rule at a time. Another rule in a combined scan may still need every file.
- A root containing only property-bearing files may see no retention benefit. Joining roots would change semantics.
