<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · tag-advice

**Session**: #1178 · Advice for repeated tag and relation reads
**Delta count**: 0

## What happened
The warning recommended direct slot reads even when the caller needed implied tags. It also described a tag set
allocation for relation calls. The new advice preserves the lookup semantics and makes no timing claim.

## Evidence
- The Entity API and direct slot reads differ. [ev: build-n4-module-kit/types/logic.md]
- Exact diagnostic checks cover both kinds of reads. [ev: tests/lint-tags-hot-path.bats]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Check the suggested replacement against each call that can produce the warning.
