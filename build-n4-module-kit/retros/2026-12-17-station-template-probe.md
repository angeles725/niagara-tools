<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-17 · kit · station-template-probe

**Session**: JDK 8 template compilation
**Delta count**: 0

## What happened
The template probe sent the unexpanded link slot token to javac. JDK 8 reported parse errors before it could check the referenced types.

## Evidence
The new regression reproduced the parse error, then passed after substitution in the staged copy. A broken sibling and the token in another template still fail. The mandatory local stub check found no new diagnostics with JDK 8; three files and one snippet still have known failures.

## Proposed kit deltas
None. The change and test are in this commit.

## Lessons
Check the instantiated Java syntax. Leave the source intact and do not expand the diagnostic baseline to accommodate parser differences.
