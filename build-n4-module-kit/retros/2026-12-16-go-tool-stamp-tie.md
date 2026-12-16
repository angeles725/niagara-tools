<!-- review-status: pending -->
<!-- module: kit -->
<!-- deltas: 0 -->
# 2026-12-16 · kit · go-tool-stamp-tie

**Session**: #1501 · dry-run build freshness
**Manual**: n/a (no station or operator workflow changes)
**Delta count**: 0

## What happened

A dry run rechecked two of three binaries after an edit. The third stamp had exactly the source mtime.
`find -newer` excluded the tie, so that tool kept its old hash. Stamped tools now check content on ties.

## Evidence

- GT20 returned the v1 binary after a v2 edit at the exact stamp time before the fix. It now runs v2.
  GT21 reuses unchanged content with the same timestamp even without Go on PATH.
- Local probe, not a committed test: in a scratch tree run the launcher with `--spec` and `spec-small.json`.
  Touch `readtools/inventory_diff.go`, run again, then append a comment and copy the mcp-n4 stamp time
  onto the source. The edit triggered three builds instead of two. Neither the touch nor a repeat rebuilt.
  The dry-run plan was unchanged. No station was used.

## Proposed kit deltas (propose-never-apply)

| Δ | Delta | Target file / § | Token |
|---|---|---|---|

## Lessons

A timestamp tie is not proof of equal content. Backdated edits and unstamped legacy binaries are outside this fix.

---
**Status**: PENDING — implementation evidence only; no proposed changes to policy.
