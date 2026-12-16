<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · bats-archives

**Session**: Bats installation after #1688
**Delta count**: 0

## What happened
One hosted shard failed before running tests: the GNU mirror did not present a certificate for its
hostname and connections to the fallback timed out. The other shard installed the same version.

## Evidence
- Run 49798474557, first attempt, job 153424086163: curl 60, then four connection timeouts, exit 28.
  [ev: .github/workflows/ci.yml]
- A local replay with synthetic archives required two downloads cold and none on verified hits.
  A wrong download stopped before extraction. A failed mirror still used the fallback. The replay
  did not contact either mirror or install a binary. [ev: tests/ci-pins.bats]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Cache downloads, not installed executables or test results. Cold runs still need the upstream servers.
