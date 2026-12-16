<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · shared-build-cache

**Session**: #1567 · concurrent worktree checks
**Manual**: n/a (no operator-visible change)
**Delta count**: 0

## What happened

Two processes that missed the same binary cache entry could both compile it. The shared lock now covers
only an individual tool and hash. Waiters recheck their sources before linking. If locking fails, Bash
subshells with BASHPID have distinct temporary output names even though they share the same parent PID.

## Evidence

- Two concurrent consumers of the same cold entry invoked the compiler twice before the change and once
  after. Different keys kept running independently. [ev: GC11, GC13, GC14]
- A source edited while waiting was rejected without publishing a local link. [ev: GC12]
- With a failing lock command, the baseline sometimes lost a temporary file. The updated helper passed
  all twelve independent sibling probes on Bash 5.2. [ev: GC15, GC16]

- In Bash POSIX mode, a redirection error on bare `exec` exited the subshell before fallback. Using
  `command exec` makes that error recoverable. [ev: GC17]

## Proposed kit deltas (propose-never-apply)

| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons

- Count compiler invocations separately from elapsed time. A warm compiler cache and a warm tool cache
  are different conditions.
- Test unavailable locking with sibling subshells as well as independent processes. A timeout is not
  mutual exclusion, and Bash versions without BASHPID retain the previous naming limitation.

---
**Status**: PENDING — implementation evidence only; no proposed changes to policy.
