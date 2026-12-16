<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · bog-action-evidence

**Session**: #1271 · CHECK25 negative cases
**Delta count**: 0

## What happened
The earlier ambiguous case duplicated the intermediate component. That left the downstream check
untested in isolation. Two synthetic graphs now test the limits without changing the audit.

## Evidence
- The stripping edge remains valid when the final receiver is duplicated. CHECK10 must still fail.
  [ev: go/internal/bogaudit/testdata/truth-strip-action-receiver.txt]
- A downstream link nested inside a value and an action name without a flag override do not qualify.
  [ev: go/internal/bogaudit/testdata/truth-strip-action-boundary.txt]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Keeping the first edge unique lets a test catch a missing check on the second edge.
