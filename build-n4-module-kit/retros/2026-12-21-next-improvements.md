<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 4 -->
# 2026-12-21 · kit · next-improvements

**Session**: finish NEXT so that it can replace the Stable skill (`odd/tasks/next-improvements.md`)
**Delta count**: 4

## What happened
Audits of the rules, tools, templates, MCP server and tests, then corrections (issues #1744 to #1810), then the first refactoring. No
station was used: what needs one is still open.

## Evidence
Commits and issues are in the task table and log of `odd/tasks/next-improvements.md`. The full CI passed on `409b760e2`: 28 passed,
0 failed, 19 steps skipped by the local replay on purpose.

## Proposed kit deltas
| # | Delta | Target |
|---|---|---|
| Δ1 | A security check or a guard is finished only after somebody who did not write it attacked it: #1798 and #1805 passed their tests and the attack still found leaks, twice for #1805 | `BUILD-LOOP.md` §7 |
| Δ2 | Join the copies of a helper before adding a rule that needs one more, and read where they differ: three defects were found there #1796 | `go/README.md` |
| Δ3 | The local CI replay does not run the citation and retro gates of the pre-push hook: four citations of `types/algorithms.md` passed it and were refused at the push #1811 | `scripts/ci-local.sh` |
| Δ4 | An attack needs a closing criterion before it starts: four rounds on #1805 went on because names were judged as guarantees; the fourth, with four guarantees stated first, ended it #1805 | `BUILD-LOOP.md` §7 |

## Lessons
- Tools that said nothing when they could not read a file hid most of the defects: "could not check" is never "fine".
- Goldens recorded from the old scripts had pinned their faults.
- An exact comparison with an old baseline fails on every change made on purpose. Compare with the tracked document.
- More than three workers at once saturate the machine, and tests with short limits then fail for no defect.
