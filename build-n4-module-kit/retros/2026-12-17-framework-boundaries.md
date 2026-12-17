<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-17 · kit · framework-boundaries

**Session**: #1178 · document what the official references actually support
**Delta count**: 0

## What happened
A documented API does not by itself establish a lint rule. The guides now name the documented behavior and
separately identify policy or implementation evidence. No detection or waiver behavior changed.

## Evidence
- The Developer Guide shows assertions and test classes, not the kit's structural or vacuous test checks.
- Logger Configuration describes operator controls. The Developer Guide also uses console output in examples.
- BajaDoc distinguishes the two lexicon overloads. The escaping rule comes from the implementation.
- ORD syntax, OPC UA trust decisions, OPERATOR scope and template version selection are distinct from kit checks.
- The index checks pin the cited lines. [ev: tests/lint-doc-citations.bats]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
Do not attribute a local prohibition to an API signature or a sample program.
