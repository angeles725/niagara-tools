<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · stub-visibility

**Session**: #1571 · local stub-check status
**Delta count**: 0

## What happened
The local runner printed a pass after a successful process exit even when the stub check reported
that compilation was unavailable. Only a matching stub gate and its own unchecked marker change the verdict.

## Evidence
- The public runner previously reported PASS for the unchecked path. [ev: tests/ci-local-gates.bats]
- The strict refusal remains a failure. Other skip messages retain their original status.
  [ev: tests/stub-compile.bats and local gate comparisons]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- A successful runner exit does not imply compilation took place.
- Keep the hint visible and link the local prerequisites from the build loop.
