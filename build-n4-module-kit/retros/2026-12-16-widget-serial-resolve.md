<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · widget-serial-resolve

**Session**: review direct waits in widget loops
**Delta count**: 0

## What happened
A loop that awaits a point lookup per iteration can hide a chance to batch independent resolutions.
A token check cannot prove independence, so the new command warns only when requested.

## Evidence
- Five golden cases exercise both severities, exclusions, help and usage. [ev: go/internal/widgetserial/testdata/]
- The command uses a separate rule list. [ev: go/internal/widgetserial/serial.go]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Restrict the shape to direct statements and literal AMD dependencies. Do not count work deferred to a callback.
