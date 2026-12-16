<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · help-page-missing

**Session**: compare palette entries with staged help
**Delta count**: 0

## What happened
The owning module and the location of its help need not match. The caller supplies both so a missing local
file is not mistaken for missing help across an installation.

## Evidence
- The command checks names without opening paths from the palette. [ev: go/internal/helppage/command.go]
- Synthetic palettes exercise aliases, nested folders, foreign types and missing files. [ev: go/internal/helppage/command_test.go]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Do not count a nested component property as another entry. Reject ambiguous mappings rather than guessing.
