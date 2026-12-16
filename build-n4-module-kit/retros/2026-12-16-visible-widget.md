<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · visible-widget

**Session**: subscription lifetime and local draft preservation
**Delta count**: 0

## What happened
A test that calls the save hook directly misses the framework clearing the modified flag after success.
The host now awaits the public save method and checks whether another edit arrived before it finished.

## Evidence
- Tests gate validation and the callback independently. [ev: tests/fixtures/visible-widget/visible-widget.test.cjs]
- The host provides visibility and a local save callback. [ev: build-n4-module-kit/templates/visible-widget/README.md]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Model the public method as well as the hook. Browser rendering and network cleanup still need a live check.
