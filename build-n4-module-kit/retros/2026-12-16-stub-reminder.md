<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · stub-reminder

**Session**: #1626 · interactive local compilation reminders
**Delta count**: 0

## What happened
Public checks do not have the licensed installation used for local stub compilation. An interactive
reminder can surface the local check without starting a compiler or scheduling a service.

## Evidence
- The reminder uses a seven-day interval and stays silent in unattended use. [ev: tests/stub-reminder.bats]
- A redirected run and the opt-out path leave the check result alone. [ev: local terminal and cache probes]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- A reminder stamp records the reminder, never a successful compilation.
- Cache and lock failures must not break a normal check.
