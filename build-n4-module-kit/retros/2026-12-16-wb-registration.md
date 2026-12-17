<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · wb-registration

**Session**: #1178 · Workbench event registration
**Delta count**: 0

## What happened
The wrapper described `loadSlots()` as enforcing a synchronous first read. The guide treated that as an open question.
Keep it open and cite the documented view subscription lifecycle separately from the local method scan.

## Evidence
- Registration scope and first-read uncertainty. [ev: build-n4-module-kit/types/wb-widgets.md]
- Method-level matching. [ev: go/internal/lint/rules/extordvalue/extordvalue.go]
- Doc target and warning examples. [ev: tests/lint-doc-citations.bats] [ev: tests/lint-wb-external-ord-value.bats]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- A registration in the same method does not prove that the view will receive events for a particular target.
