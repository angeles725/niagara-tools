<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-17 · kit · n4kit-command-map

**Session**: #1579 · Command lookup and exit codes
**Delta count**: 0

## What happened
The doctor launcher notes lagged behind dispatch. The first rewrite described an optional fallback as a required file. The link and width checks caught that reference and an overlong line.

## Evidence
A temporary kit returned 69 without a doctor command, ran the fallback alone and preferred the primary when both were present. The generated exit table matched. All 23 launcher and link checks passed after wrapping the skill.

## Proposed kit deltas
None. The reference and tests ship together.

## Lessons
Run link and width checks together. In no-JDK fixtures, clear both JAVA8 and JAVA8_HOME. Clearing only the latter let the installed Java 8 override the fake compiler in J5 and J6; all six tests passed after isolation.
