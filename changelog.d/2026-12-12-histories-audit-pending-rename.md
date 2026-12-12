### Added — mcp-n4 `n4_histories_audit` lists the extensions whose history will be renamed at their next start (#1294)

- `n4_histories_audit` reads each extension's `historyName` pattern in the select it already makes (a wider select, no
  extra request) and adds `pending_rename`: the extensions whose stored history id differs from the name the pattern
  gives now, `{ext, stored_id, resolved_id, trigger: "next start of the extension", deferred}`. A pattern of literals,
  `%parent.name%`, `%parent.parent.name%` and `%name%` is computed (literals get the slot-name escape); any other pattern
  goes to `unresolvable` (`{ext, stored_id, pattern}`), never to `pending_rename`. A disabled extension is listed with
  `deferred: true`. `pending_rename_note` says the stored id changes at the next start, an enable, an edit of
  `historyName` or Update History Id, not at the rename. Both lists keep the 100-item cap; `counts` holds the totals.
- A stored id with a `_cfg<n>` suffix is no special case: on 4.15.6.20 an interval change leaves the old data under that name
  and the extension keeps its id. An empty pattern counts in `not_answered` as `history_name`.
- The `n4_histories_audit` description (`registry.json`, tools/list golden) and `mcp-n4-kit/README.md` describe the lists
  and the five triggers. Not proven on a station: `%name%` as the extension's own name, and how the station prints a stored
  id with an escaped slot name (gap B1485-G1).
