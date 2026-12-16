<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · inventory-coverage

**Session**: inventory page catalog regressions
**Delta count**: 0

## What happened
A single-quoted class link could change catalog membership without changing the original scan. The follow-up
parser handles both quote styles. Test this separately from the distinct-name totals in the inventory summary.

## Evidence
- Synthetic catalogs exercise extra links, duplicate names and import sites. [ev: go/internal/lint/rules/apiinventory/testdata/]
- Package and summary totals count distinct imports. [ev: go/internal/lint/rules/apiinventory/report.go]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Make the number of checked sites different from the distinct-name total in the fixture.
