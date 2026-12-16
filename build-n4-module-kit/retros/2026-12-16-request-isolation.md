<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · request-isolation

**Session**: #1561 · concurrent request test template
**Delta count**: 0

## What happened
The guide warned against sharing per-request state but had no executable example. Eight workers call the same
pure servlet stand-in. A barrier inside its lookup makes all requests overlap before any reply is assembled.

## Evidence
- With a shared volatile recipient, JUnit failed: caller 0 received `user-7:reading-0` in the observed run.
  With a local variable, both tests passed on JDK 8 and 21. [ev: tests/template-request-isolation.bats]
- The negative control swaps only the final caller's reading. It checks the expected and actual full answers,
  not just that an exception occurred. [ev: templates/request-isolation/README.md]
- No HTTP server or station was involved. Web pool scheduling and session isolation remain separate lab checks.

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Force the overlap at the lookup, not before starting the requests. A common start alone can still run serially.
- Retrieve each worker's result on the test thread so worker failures cannot produce a passing test.
