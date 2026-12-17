<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-17 · kit · jdk8-compile-checks

**Session**: Local build checks on JDK 8
**Delta count**: 0

## What happened
The stub generator passed a missing output directory to javac. The runtime lab and Spy recipes also used newer JDK features. Two signer fixtures inherited Gradle settings from the host.

## Evidence
On JDK 8, the focused Go tests reproduced missing output, source launch and inherited environment failures. Spy compilation rejected --release. A conflicting fixture alias reproduced the signer mismatch. After the fix, three Go and seven Bats cases passed with JDK 8, including both negative Spy checks.

## Proposed kit deltas
None. The fixes and the existing regression cases travel together.

## Lessons
Compile helpers before launching them and create the output directory before javac. Keep user settings local to each fixture, without changing project wrappers or signing policy.
