<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · observability-citations

**Session**: #1178 · diagnostic rules
**Delta count**: 0

## What happened
The index had no Doc entry for three observability rules. The guide now separates documented APIs and
settings from the kit's advice about category names, repeated messages and spy page lifecycle.

## Evidence
- The 4.15.6.20 Platform and Histories guides disagree on the initial log threshold. The 4.14.0.162
  implementation agrees with Platform. Check the actual setting rather than assuming a 4.15 default.
  [ev: build-n4-module-kit/types/observability.md §1, corpus B1418 §1418.2 b]
- LDC-observability failed on the original guide and again when the threshold citation was too far from
  the lint. With each citation next to the lint, the generated index moved from 65 to 68 of 132.
  [ev: tests/lint-doc-citations.bats, build-n4-module-kit/doc-citations-baseline.txt]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- The index measures citation proximity, not whether a framework requires a local policy.
