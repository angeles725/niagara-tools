<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · widget-checks

**Session**: review listeners and saves in AMD widgets
**Delta count**: 0

## What happened
Looking only at direct statements missed a dirty check inside an if condition. The scanner now considers
earlier checks inside conditions while restricting the save call itself to direct statements.

## Evidence
- Two opt-in checks share a single widget class scan. [ev: go/internal/widgetchecks/checks.go]
- Golden cases pin the guarded save and matching teardown paths. [ev: go/internal/widgetchecks/testdata/]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- These patterns prompt review. Neither proves a leak or an unnecessary save.
