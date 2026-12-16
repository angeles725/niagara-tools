<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · java-profiles

**Session**: #1178 · Count actual Doc links and distinguish runtime profile checks
**Delta count**: 0

## What happened
Splitting a Markdown row on every pipe shifted the Doc field when a usage example contained an escaped pipe.
That made two Guide links count toward the citation floor. Read from the closing delimiter and keep the floor
by citing the documented runtime profile and dependency tables in the two module guides.

## Evidence
- Table shape and escaping. [ev: go/internal/lintindex/render.go] [ev: go/internal/lintindex/lintindex.go]
- Escaped separators and resolved references. [ev: tests/lint-doc-citations.bats]
- Profile support vs kit policy. [ev: build-n4-module-kit/types/third-party-libraries.md] [ev: build-n4-module-kit/types/structure.md]
- Sample and bytecode checks. [ev: go/internal/jarversion/classfile.go] [ev: go/internal/verifymodule/jarchecks.go]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Check each generated Doc cell against its guide line. A correct-looking total can hide shifted fields.
