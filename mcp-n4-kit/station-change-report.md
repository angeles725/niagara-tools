# Compare station changes offline

`n4-report` prints one JSON report from saved files. It never connects to a station,
opens a session or writes a file.

## Run from the repository's `go/` directory

```sh
go run ./cmd/n4-report --before before.json --after after.json --links links.json
```

Only `--before` and `--after` are required. Use the **export files** from
`n4_inventory_snapshot`, not the receipts containing their paths. Both must be
`mcp-n4.inventory-snapshot/v1` for the same station, slot base, depth, contract
availability and slot selection. Put the earlier export first; ties are allowed.

For `--links`, save the JSON result of `n4_list_links`, not an MCP envelope.
Its `ord` must name a component in the after inventory. Targets must be at or
below that base but can extend beyond the inventory depth. Verify the station,
capture time and scan depth separately: the result does not establish them.

## Read the evidence

- `inventory` lists paths and types in the after export. `changes` compares paths,
  not identities. A type change supersedes a slot comparison; a handle change
  is informational. `slots_changed` lists names, never old or new values.
- With `explicit_slots:true` only selected slots were sampled. With `contracts:false`
  runtime data may appear as configuration changes. If `before_truncated` or
  `after_truncated` is true, only common paths can be compared: `added` and
  `removed` are both `null`.
- `links:null` means no links file was supplied. An empty `links.edges` array
  means the supplied scan returned no links. A null `source_path` means the
  source was unresolved, not that the link is broken.

## File handling and exits

Use trusted local regular UTF-8 JSON files, not symlinks. Each is limited to
16 MiB, nesting depth 32 and 200,000 entries per collection. Repeated keys and
duplicate inventory paths are rejected. Keep inputs and output private: the report
omits raw slot values, handles and source ORDs but retains station, path and slot names.

The binary exits `0` for a report (including partial evidence) or `--help`, `2` for
usage, `1` for invalid, incompatible or unreadable input or an output failure.
Input errors name the flag on stderr and produce no report.
