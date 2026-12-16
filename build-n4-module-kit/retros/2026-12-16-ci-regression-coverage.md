<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · ci-regression-coverage

**Session**: #1571 and #1501 · local gate and build cache checks
**Delta count**: 0

## What happened
The stub verdict depends on the gate name, a complete marker and a successful exit. The Go tool cache
must compare source content when a timestamp ties its stamp, even at a whole second or without `find -printf`.
The checks below cover those boundaries without changing the runner or cache behavior.

## Evidence
- CG14 caught four isolated mutations: ignoring stderr, accepting an unrelated or incomplete marker, and
  treating exit 2 as success. [ev: tests/ci-local-gates.bats and local mutation checks]
- GT22 caught a broken borrow at the start of a second. GT23 caught a fallback to strict `-newer` when
  `find -printf` failed. The latter uses a synthetic command, not a macOS host.
  [ev: tests/go-tool.bats and local mutation checks]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- A gate can report a skip on stderr without losing its exit status.
- Keep other source files older than the stamp when testing a timestamp tie.
