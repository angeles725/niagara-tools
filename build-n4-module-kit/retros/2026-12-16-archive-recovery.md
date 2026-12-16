<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · archive-recovery

**Session**: Bats archive recovery
**Delta count**: 0

## What happened
A restored archive with mode 0444 kept its mode when copied for verification. If the checksum failed,
the download could not overwrite the rejected copy. The fix discards only the private copy and reports
the rejected cache hit. A remote exact-key hit is immutable.

## Evidence
- In the offline workflow test, the fallback download failed with `Permission denied` before the fix.
  The test now exercises cold and warm paths, fallback, read-only recovery and checksum refusal without
  giving the step access to a real installer or downloader. [ev: tests/ci-pins.bats]
- The install step still checks each pinned digest before extraction. [ev: .github/workflows/ci.yml]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Test rejected inputs with their original permissions, not only with changed content.
