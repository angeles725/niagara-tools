<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · scaffold-start

**Session**: #1563 · quick start by scaffold type
**Delta count**: 0

## What happened
The first command in the README listed five types. The launcher accepts twelve. A generated card
can describe one output tree, so the data access card cannot double as a file map for all three variants.

## Evidence
- Compared the README table with the twelve choices in `toolbelt/scaffold-module.sh`. Nine rows link
  to generated cards and three to specific guides. [ev: build-n4-module-kit/README.md § Quick reference]
- Ran the example once per type with separate temporary output directories, vendor Example and target
  4.15. All twelve produced nonempty projects. No build, signing or station access was involved.
  [ev: build-n4-module-kit/toolbelt/scaffold-module.sh]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Match the options to the launcher, not to card filenames. The data access card uses `--type rpc-endpoint`.
