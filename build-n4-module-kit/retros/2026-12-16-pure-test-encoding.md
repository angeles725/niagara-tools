<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · pure-test-encoding

**Session**: #1568 · checking the placement suite on a JDK 8 host
**Delta count**: 0

## What happened
WR1, WR2 and WR4 failed before JUnit ran. Under the C locale, javac 8 read UTF-8 comments as ASCII.
The standalone runner did not specify an encoding, unlike the module compiler.

## Evidence
- On JDK 8, WsRelayoutTest returned 3 with `LC_ALL=C` and 0 with `LC_ALL=C.UTF-8`. JDK 21 returned 0
  in both environments. An explicit source encoding fixed the JDK 8 failure. [ev: tests/ws-placement-template.bats WR2]
- A Java character literal verifies the decoded value rather than just successful compilation.
  [ev: tests/run-pure-test.bats P1b]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Check the oldest supported compiler under the C locale. A newer compiler can mask an implicit encoding.
- Set the encoding for the compiler, not the parent process or the JVM running the tests.
