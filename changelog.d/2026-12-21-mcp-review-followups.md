### mcp-n4: write journal and reply follow-ups of two reviews (#1787)

- A journal intent that cannot be written or synced to disk sends nothing and is now recorded as `not-sent`
  instead of reading as `in-doubt`; `n4_rollback` refuses it and it no longer blocks another rollback.
- A rollback intent cut by a full disk no longer blocks the first batch for ever, when the line proves it was never
  sent. Every other torn line still refuses, and the message now says what to check before removing it.
- `n4_list_batches` shows `sent`, `inverse` and `inverse_plan` for a batch stopped after some of its ops, so a
  cancelled write, which gets no reply, keeps the way to undo it.
- `n4_subscribe_point` leaves the proxy fields out of a `proxyExt` node without a type.
- Tests: every write tool can list the inverse of a half-sent batch; the order of a rename with history updates and
  of a multi-part schedule change; a station call after a cancelled call; a rejected login at each audit read.
  `METHODOLOGY.md` row L6 now states what a torn line blocks.
