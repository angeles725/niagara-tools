<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · quickref-refresh

**Session**: #1568 · generated reference cards
**Delta count**: 0

## What happened
Local CI warned that seven generated cards differed from the current kit. Six cards lacked the
`lint-vendor-floor.sh` summary. The dashboard card undercounted its runtime and test files.

## Evidence
- `bash build-n4-module-kit/toolbelt/gen-quickref.sh --check` on a clean copy of the old cards reported
  seven stale cards and exited 1 without modifying them. [ev: build-n4-module-kit/quickref/]
- Regenerating changed eight lines and removed two. The same check accepted all nine cards and a
  second regeneration produced byte-identical files. [ev: build-n4-module-kit/toolbelt/gen-quickref.sh]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- A soft warning does not establish freshness. Run the generator's check directly before and after the refresh.
