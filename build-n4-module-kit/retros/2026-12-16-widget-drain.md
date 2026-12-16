<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · widget-drain

**Session**: release independent subscribers after failure
**Delta count**: 0

## What happened
A stale batch can finish after a newer batch. Its second release can fail while destroy queues another subscriber.
The first rejection stopped cleanup before the newer subscriber was released.

## Evidence
- A deferred failure left the newer subscriber active. [ev: tests/fixtures/visible-widget/visible-widget.test.cjs]
- Cleanup now attempts other owners and retains failures. [ev: build-n4-module-kit/templates/visible-widget/VisibleWidget.js]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Verify every subscriber after rejection, not only the status of the shared cleanup promise.
