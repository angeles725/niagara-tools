### Changed — mcp-n4 `n4_set_flags` refuses to add the no-audit flag without `allow_no_audit` (#1187)

- `n4_set_flags` refuses, at the dry run and before any token, a call that adds the no-audit flag `A` (through `flags`
  or `add`) to a slot that does not hold it, unless it passes `allow_no_audit=true`. The refusal names the argument and
  says what the flag does: the slot leaves the station's audit trail, so writes to it and invocations of it are not
  recorded in AuditHistory, whoever the user is. With the argument the plan carries a note with that text.
- Removing `A`, and a set that already holds `A` and keeps it, are never gated. An `n4_rollback` that puts back an `A`
  the slot had is allowed and its plan carries the same note.
- The `n4_set_flags` description and schema (`registry.json`) and `mcp-n4-kit/README.md` name the argument and the note.
  Not in this change: the read that lists the slots flagged `A` (part (b) of the issue).
