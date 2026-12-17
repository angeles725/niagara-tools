<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · link-target-flags

**Session**: #1178 · Link target flags and persistence
**Delta count**: 0

## What happened
A dashboard rule mixed standard property link validation, graph persistence and naming conventions. Separate
those claims so a transient display input is not mistaken for a persistent operator setting.

## Evidence
- Guide and citation check. [ev: build-n4-module-kit/types/dashboard.md] [ev: tests/lint-doc-citations.bats]
- Static checks. [ev: go/internal/lint/rules/linktargetflags/linktargetflags.go] [ev: tests/lint-link-target-flags.bats]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- A target rejected by the standard check is not proof that every programmatic link operation runs that check.
