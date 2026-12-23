<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 1 -->
# 2026-12-22 · kit · java-names-capture

**Session**: JavaNames (#1847) was merged with a name that could change what the code reads
**Delta count**: 1

## What happened
A local used inside an anonymous class was renamed to `text`. The class inherited a field `text` from a file that JavaNames does not
read, so the printed value changed from the local to the field. An independent audit found it after #1848 and #1849 were merged.

## Evidence
`tests/java-names.bats`, "a local used inside a class with unseen members keeps its name": it failed before the fix. The program
compiled from the copy now prints the same as the original for an anonymous class, a local class and an interface constant.

## Proposed kit deltas
| # | Delta | Target |
|---|---|---|
| Δ1 | A tool that promises "nothing else changes" is merged only after somebody who did not write it attacked that promise with input the tool cannot see, such as a missing base class #1847 | `BUILD-LOOP.md` §7 |

## Lessons
- The documentation already said that inherited members are not read. A known limit must make the tool abstain, not only be written down.
- The check after the rename shared the blind spot of the rename, so it could not find the error.
