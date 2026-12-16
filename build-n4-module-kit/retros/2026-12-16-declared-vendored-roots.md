<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · declared-vendored-roots

**Session**: #1568 rP5 · declared third-party packages
**Delta count**: 0

## What happened
A module may have third-party assets without a recognizable license filename. Its own ledger can name those
roots. A symlinked working directory initially selected the alias's ledger rather than the physical module's.

## Evidence
- The same source tree now resolves its own declaration through either working directory.
  [ev: TestStateUsesPhysicalModuleFromLinkedWorkingDirectory]
- An intervening sibling must not prevent nested paths collapsing into the outer root.
  [ev: go/internal/thirdparty/roots_test.go]
- Three CLI consumers matched with absent, unknown and rejected declarations. A valid declaration affected
  the floor check, license inventory and ESLint exclusions as expected. [ev: lint-vendored, lint-vendor-floor, report-module]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Resolve symlinks before cleaning parent components. Discover policy in the physical module, not its alias.
- A directory declaration cannot stand in for a license inventory or compatible syntax.
