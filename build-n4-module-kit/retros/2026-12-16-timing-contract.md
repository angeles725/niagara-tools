<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · timing-contract

**Session**: Bats timing integration test
**Delta count**: 0

## What happened
Synthetic job rows cannot prove the scheduler still writes the expected command layout. A two-file fixture
checks the actual Bats invocation and the report. Keep serial Bats available on hosts without GNU Parallel.

## Evidence
- BS16 compares real TAP with the timed run and checks manifest order. [ev: tests/bats-shard.bats]
- Removing the scheduler log or adding output to the adapter independently broke BS16 in temporary copies.

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Exercise the producing tool as well as its output parser.
