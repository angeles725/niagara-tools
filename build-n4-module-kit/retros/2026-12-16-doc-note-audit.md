<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · doc-note-audit

**Session**: #1568 rQ2 · guide claims and local help
**Delta count**: 0

## What happened
A note that a topic was undocumented needed checking against local help rather than another keyword assertion.
The offline tool reports possible passages to read, not conclusions about what the vendor documents.

## Evidence
- Against the 4.15.6.20 developer guide, 39 notes produced 74 candidate matches, 15 unmatched terms
  and four notes without a searchable symbol. [ev: doc-note-audit, types/ against devguide-clean]
- The command rejects unreadable input instead of presenting a partial search as a complete one.
  [ev: go/internal/docnoteaudit/command_test.go]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Keep one help version per run. Read the surrounding passage before changing a guide, even on a literal hit.
- Distinguish missing evidence from unreadable input. Neither establishes that a feature is undocumented.
