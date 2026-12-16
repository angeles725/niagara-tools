<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · bajaux-guide

**Session**: #1560 · browser widget lifecycle
**Delta count**: 0

## What happened
The Workbench guide had a data-channel choice but no route through the browser widget's load, edit,
save and teardown sequence. Added a separate card with source references and acceptance checks.

## Evidence
- The prior card covers RPC choices. [ev: build-n4-module-kit/types/wb-widgets.md]
- The new card distinguishes framework cleanup and module-owned resources. [ev: build-n4-module-kit/types/bajaux-widgets.md]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- A Widget property change and a subscribed component change use different callbacks.
- Subscription ownership and visibility are separate concerns. A rendering check still needs a browser.
