<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · bats-suite-times

**Session**: hosted suite durations
**Delta count**: 0

## What happened
Eight successful first-attempt pushes had a median absolute difference of 21 s between Bats test steps.
Elapsed job time alone cannot identify a slow file. Bats 1.10.0 with a JUnit reporter changed TAP output
in a pass/skip fixture, so measure scheduler jobs instead. Do not infer new weights from one run.

## Evidence
- Bats still runs four files at a time; TAP and skip validation precede the summary. [ev: .github/workflows/ci.yml]
- BS14 checks ordering and rejects partial and mismatched results. [ev: tests/bats-shard.bats]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Treat local suite weights as a starting point. Measure hosted file times separately from runner provisioning.
