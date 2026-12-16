<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · inventory-pages

**Session**: #1639 · upgrade review
**Delta count**: 0

## What happened
Registration as a Niagara type and inclusion in the public class index are different facts. A partial
index cannot justify an absence finding. The new option verifies the class list before reporting.

## Evidence
- Five new cases first failed on unknown `--next-pages`. The fixtures now check exact output, status
  and an unchanged tree. [ev: go/internal/lint/rules/apiinventory/testdata/pages-partial.txt]
- Local `allclasses-noframe.html` for 4.13.2.18, 4.14.0.162 and 4.15.6.20 yielded 2688, 2734 and 2814
  distinct class links. All resolved locally. Full and short versions passed; cross-version inputs
  were rejected. Only digests are shipped. [ev: build-n4-module-kit/data/deprecated-api/]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Report an index omission, not class removal. Keep the inventory summary stable for its consumers.
