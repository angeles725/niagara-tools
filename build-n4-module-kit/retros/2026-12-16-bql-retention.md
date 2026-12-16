<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · bql-retention

**Session**: #1567 F4 · joined BQL scan
**Delta count**: 0

## What happened
The BQL rule needed combined counts, but not all input files at once. The new scan accumulates findings
as it reads files and holds them until every input root succeeds. Other joined rules can still use the tree.

## Evidence
- Six alternating measurements per binary, 1,600 synthetic classes with 100 methods each, GOMAXPROCS=2:
  median peak RSS 72,334 to 18,038 KiB, elapsed 0.16 to 0.17 s. [ev: local /usr/bin/time, BQL only]
- 249 CLI comparisons and 176 independent checks matched status, stdout and stderr. [ev: local differential]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- A later root can fail. Do not print tentative findings while collecting them.
- Isolate per-invocation state and test mixed scans, including rules that still need the whole tree.
