# Compare station changes offline

`n4-report` prints one JSON report from saved files. It never connects to a station,
opens a session or writes a file. Use it to review changes, not to attribute them
to a person.

## Run from the repository's `go/` directory

```sh
go run ./cmd/n4-report --before before.json --after after.json \
  --links links.json --users users.json --audit audit.json
```

Only `--before` and `--after` are required. Use the **export files** from
`n4_inventory_snapshot`, not the receipts containing their paths. Both must be
`mcp-n4.inventory-snapshot/v1` for the same station, slot base, depth, contract
availability and slot selection. Put the earlier export first; ties are allowed.
Both `taken_at` timestamps must be valid for JSON output. An invalid time zone
offset such as `-24:00` is an input error, not a failure to write the report.

For each optional file, save the JSON result itself, not an MCP envelope or CSV.
Omit a flag to leave its section `null`. An explicitly empty file path is an
input error, as is a selected event timestamp that cannot be encoded as JSON.

- `--links`: `n4_list_links` with an `ord` in the after inventory. Targets must be
  at or below that base but can extend beyond the inventory depth. Verify the
  station, capture time and scan depth separately.
- `--users`: `n4_users_audit` with `permissions_on` naming one component in the
  after inventory. Verify station and capture time separately. The bits apply
  only to that target, not its descendants or the user's own object. A missing,
  null or empty category mask gives no evidence of write access. A supplied mask
  containing a null or negative category is invalid and rejects the file.
  A null element in an account's `flags` array also rejects the file. An empty
  array is valid; a missing or null array provides no evidence of write access.
- `--audit`: `n4_read_audit` for `/<station>/AuditHistory`. Check the original
  filters, time window, warnings, retention and clock alignment. An empty result
  does not prove nothing happened.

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
- `permissions.accounts[].write` reports `operator` (`w`), `admin` (`W`),
  `operator+admin` or `none` from `permissions_on_target`, never from role names.
  Disabled, locked and expired accounts are marked separately. Missing evidence,
  including a null category mask or null bits, gives `unknown`. These are not
  verified access rights: app maps, forced resets and restrictions on super-user
  objects can affect the result.
- `audit.events` lists operations on paths observed in either inventory, between
  the two timestamps inclusive. `excluded` counts rows outside this scope or
  without usable evidence. Check both `permissions.truncated` and `audit.truncated`
  before drawing conclusions about coverage.

For example, a changed `setpoint` slot on `/Plant/A` and an `operator` write bit
for `ops` on that path do not establish that `ops` made the change. Even an audit
event on that path during the interval is not proof of causation.

## File handling and exits

Use trusted local regular UTF-8 JSON files, not symlinks. Each is limited to
16 MiB, nesting depth 32 and 200,000 entries per collection. Repeated keys and
duplicate inventory paths are rejected. Keep inputs and output private: the report
omits raw values, handles, source ORDs, audit messages, contact details and full
names, but retains station, path, slot and operator identifiers.

The binary exits `0` for a report (including partial evidence) or `--help`, `2` for
usage, `1` for invalid, incompatible or unreadable input or an output failure.
Input errors name the flag on stderr and produce no report.
