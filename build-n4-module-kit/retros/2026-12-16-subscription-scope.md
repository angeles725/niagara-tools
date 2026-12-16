<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · subscription-scope

**Session**: #1178 · Subscription scope
**Delta count**: 0

## What happened
The loop warning did not link to the explanation of proxy synchronization costs. Cite that cost at the warning and
separate the kit's recommendation from the framework lifecycle.

## Evidence
- Proxy cost and the loop rule. [ev: build-n4-module-kit/types/logic-authoring.md]
- Generated Doc link regression. [ev: tests/lint-doc-citations.bats]
- Bounds and explicit exceptions. [ev: tests/lint-subscribe-in-loop.bats]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- A relative cost does not establish a threshold. Keep subscription count and cleanup as separate checks.
