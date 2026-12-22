### Security — `mcp-n4`: the value of a password or other secret slot is no longer shown or recorded

- `n4_remove_component` put the stored value of a `baja:Password` slot in its reply and journal, and `n4_set_slot` with
  a simple `value_type` put the old and the new value in the reply, the journal and the audit log. Both were possible
  with writes allowed; `n4_read_slots`, the copy tools, `n4_apply` and template settings reached the same values.
- A slot holds a secret by its type, or by its name when it is a string or the station omits the type. Its value
  is masked at load, writes to it are refused, and remove, copy, replicate, apply and deploy leave it out and say so; a rollback lists
  `secrets_not_restored`.
- The audit line of a call refused before its plan was made no longer keeps the values it was asked to write.
- The journal intent record no longer keeps the server's own password when a station slot holds that text (the
  result record already did not), so `n4_list_batches` does not show it for a batch stopped halfway.
- Journal and audit files written before this change are not rewritten: see *Slots that hold a secret* in the
  `mcp-n4-kit` README to find old values and what to do.
