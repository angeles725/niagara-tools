<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · jasmine-contract

**Session**: #1178 · Browser test configuration and file discovery
**Delta count**: 0

## What happened
A guide described a preferred test framework alongside a file-presence warning. The framework configuration,
local directory convention and actual execution of assertions are three different checks.

## Evidence
- Browser test guide and the resolved reference. [ev: build-n4-module-kit/types/dashboard.md] [ev: tests/lint-doc-citations.bats]
- The root check looks for files. [ev: go/internal/lint/rules/jasmineux/jasmineux.go] [ev: tests/lint-jasmine-ux.bats]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Finding JavaScript in the spec directory does not show that a browser ran any assertion.
