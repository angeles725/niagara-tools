<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · card-reflow

**Session**: #1568 rQ5 · read-only guide wrapping preview
**Delta count**: 0

## What happened
Previewing two guide cards showed why wrapping cannot be applied blindly. A normalized Markdown tree
can stay identical even when another file cites line numbers that moved.

## Evidence
- The previews reduced combined cardwidth findings from 398 to 46 and a second pass produced identical
  bytes. Both GFM trees matched after normalizing soft breaks. [ev: card-reflow, logic.md and logic-authoring.md]
- The citation of logic-authoring.md lines 62–70 would need review. [ev: lint-ext-writable-shape.sh:38]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Review links and line references separately from rendered Markdown. Keep reflow and its baseline changes together.
- Measure with the actual cardwidth rule; counting physical lines over 120 characters is not equivalent.
