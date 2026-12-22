### Security — `mcp-n4`: the value of a password or other secret slot is no longer shown or recorded

- `n4_remove_component` put the stored value of a `baja:Password` slot in its reply and journal, and `n4_set_slot` with
  a simple `value_type` put the old and the new value in the reply, the journal and the audit log. Both were possible
  with writes allowed; `n4_read_slots`, the copy tools, `n4_apply` and template settings reached the same values.
- `n4_set_tags` removing a String tag such as `tst:password` and `n4_rollback` afterwards wrote `***` to the station
  and said `verified`; changing such a tag put its new value in the reply, the journal and the audit log.
- A slot holds a secret by its type, or by the words of its name when it is a string or its type is not known. Its
  value is masked at load. One check for every write tool now refuses a plan that writes such a slot, or a masked value,
  before anything is recorded or sent. A text of `***` that no load masked is ordinary.
- Copy, replicate, apply and deploy leave a secret slot out, list `secrets_not_written` in the executed reply and answer
  `partial`. Remove and tag removal list `secrets_not_restored`; a rollback of them answers `partial`.
- `n4_bql_query`, `n4_poll` and `n4_neql_query` refuse a query that names a secret slot. A `select *` column is masked
  by its header only, so a localized header can escape it.
- The display string of a struct that holds a secret is masked too; a refused rollback no longer quotes the value of a
  secret slot; `n4_rename_component` refuses to rename a password kept in a string to a name that hides what it is.
- `n4_set_slot` on a slot that the station loads with no type records its declared type, so `n4_rollback` restores that
  type and not `None`. It refuses when the declared type cannot be read.
- A rollback of a removal whose snapshot was cut at its depth answers `partial`, not `verified`.
- A `templateConfig` value that the station copies to a secret slot, directly or through other config slots, is refused
  or left out by set, apply, copy, replicate and deploy. A binding whose target or type cannot be found counts as secret.
- The audit line of a call refused before its plan was made no longer keeps the values it was asked to write.
- The journal intent record no longer keeps the server's own password when a station slot holds that text (the
  result record already did not), so `n4_list_batches` does not show it for a batch stopped halfway.
- Journal and audit files written before this change are not rewritten: see *Slots that hold a secret* in the
  `mcp-n4-kit` README to find old values and what to do.
