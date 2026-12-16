<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · wr5-licensed-compile

**Session**: #1568 rR5 · ws-placement template compilation
**Delta count**: 0

## What happened
Moving WsGrid to kit-common left WR5 without the shared source. After restoring it, a JDK 8 compiler
also needed the destination directory, and an ASCII locale exposed an implicit source encoding.

## Evidence
- Niagara 4.15.6.20: 13 compiler errors before including WsGrid; WR1–WR5 passed after the fix with
  explicit UTF-8 and an existing destination. [ev: tests/ws-placement-template.bats WR5]
- A configured runner must fail on an empty selection, a skip or failed compilation. The changed-file
  gate leaves unconfigured hosts explicitly unchecked. [ev: TestWsCompileGate]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Check the oldest supported compiler and a non-UTF-8 locale when moving shared template sources.
- Compiling against a licensed local installation neither tests the live station nor proves public CI compiled it.
