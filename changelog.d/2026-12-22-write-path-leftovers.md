### Fixed — five leftovers of the write path in mcp-n4 (#1820)

- `n4_remove_component` leaves out a `templateConfig` slot that the station copies to a password, as a copy does: its
  value is in no reply, journal or audit line, and the reply lists it in `secrets_not_restored`.
- The token of `n4_remove_component` is refused when the flags of a link, of a link slot or of a slot under a left-out
  output changed after the dry run.
- Every journal line ends with its CRC-32 (`crc`). A line changed after it was written is listed as unreadable
  (`ChecksumError`) and refuses every rollback, so damage cannot make a batch look not rolled back. Lines written
  before have no `crc` and are read and rolled back as before.
- A request line longer than 4 MiB is refused with JSON-RPC -32600 instead of being kept in memory, and the session
  goes on.
- The MS/TP token statistics report `solemaster` as `null` when the second reading lacks it, not 0.
