<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · clock-contract

**Session**: #1178 · Clock and the zero-floor warning
**Delta count**: 0

## What happened
The timer gotcha described the delay floor without a link to the scheduling API. Separate the scheduling contract,
the relative delay boundary and the file-level pattern the kit reports.

## Evidence
- Timer API and scope of the warning. [ev: build-n4-module-kit/types/issues-and-gotchas.md]
- Check the generated reference against the timer section. [ev: tests/lint-doc-citations.bats]
- Advisory examples. [ev: tests/lint-clock-zero-floor.bats]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- A floor and a timer call in the same file do not establish a data flow between them.
