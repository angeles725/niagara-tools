<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · widget-release-order

**Session**: check the first error and retention after two failed releases
**Delta count**: 0

## What happened
With just one failed release, returning the last error looks identical to returning the first.
Keeping only one failed owner also goes undetected.

## Evidence
- Two distinct failures now reach both callers as the first error. A later teardown releases both owners.
  [ev: tests/fixtures/visible-widget/visible-widget.test.cjs]
- A late result can trigger another cleanup pass. [ev: build-n4-module-kit/templates/visible-widget/VisibleWidget.js]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Check the error object and the retry sequence. Neither alone establishes that all failed owners were retained.
