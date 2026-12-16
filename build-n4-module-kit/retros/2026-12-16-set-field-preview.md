<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · set-field-preview

**Session**: #1568 rR2 · read-only version preview
**Delta count**: 0

## What happened
Resolving a module path lexically before following a directory symlink selected the wrong ledger when the
path included a parent component. A failed output write could also look like a successful preview.

## Evidence
- Two synthetic module ledgers distinguished the physical path from its lexical counterpart. [ev: setfield_test.go]
- Output redirected to `/dev/full` failed with exit 3. A closed pipe still follows normal SIGPIPE handling.
  [ev: kit-state set-field local probes]

## Proposed kit deltas (propose-never-apply)
| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons
- Resolve directory links before parent components, and reject links to the ledger itself.
- A preview is only useful if the caller receives it. Check returned write errors even on read-only commands.
