<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · cache-isolation

**Session**: archive recovery regression coverage
**Delta count**: 0

## What happened
The install step passed an archive selected by basename to the extraction double. That could not tell a
verified private replacement from a stale original. Isolate the scenarios, check the file supplied to the
double and keep the original entry under observation. Clarify which failures produce a warning.

## Evidence
- A fresh fixture per case avoids cross-test cleanup. [ev: tests/ci-pins.bats]
- The archive eligibility guard is unchanged. [ev: .github/workflows/ci.yml]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Check content and path together when different files can have the same basename.
