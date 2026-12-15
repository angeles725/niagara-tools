### Fixed — mcp-n4 inventory snapshots in the same millisecond

- `n4_inventory_snapshot` saves a second snapshot of one station taken in the same millisecond as `<name>-2.json` (up to `-9`) instead of failing with "already exists"; the reply names the file it wrote. Two blackbox tests failed intermittently on this.
