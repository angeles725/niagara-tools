### Added — api-inventory --state-line: the summary as the api_inventory field of BUILD-STATE (#1266)

- `api-inventory.sh --state-line <module-root>` ends with `INFO  api-state  api_inventory: <summary>`, ready to paste.
- BUILD-STATE.src.md documents the optional DECLARED field `api_inventory`; the run stays read-only and exits 0.
- Without the flag the report is unchanged. Still not done: classes with no bajadoc page in the next version (no data).
