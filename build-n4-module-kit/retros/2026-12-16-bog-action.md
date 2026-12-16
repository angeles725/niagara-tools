<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · bog-action

**Session**: #1271 · offline evidence
**Delta count**: 0

## What happened
The saved file is not a complete list of action slots. It can carry a flag override for an individual
action. CHECK25 can use that positive evidence without inferring an action from the slot name.

## Evidence
- The existing fixture grammar records action flag overrides. [ev: tests/bog-audit.bats:8]
- Two synthetic station files lacked a CHECK25 warning before the change. The direct case also exposed
  an extra warning if the link was inside a nested value rather than on the action's component.
  [ev: go/internal/bogaudit/testdata/truth-strip-action-direct.txt]
  [ev: go/internal/bogaudit/testdata/truth-strip-action-upstream.txt]

- A duplicate intermediate handle attributed two warnings to the wrong component. Preserve CHECK10 and
  require unique endpoints on both links. [ev: go/internal/bogaudit/testdata/truth-strip-action-ambiguous.txt]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Keep defaulted actions and output classification open. Neither the absence of a marker nor a matching
  slot name on another component answers those questions. No station was queried.
