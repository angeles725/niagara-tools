### Fixed — mcp-n4: export cells that start with a formula character are prefixed

- A cell of a CSV the server writes (`n4_bql_query` `output_file`, `n4_export_history`, `n4_export_audit`) that starts
  with `=`, `+`, `-`, `@`, a tab or a carriage return is prefixed with `'`, so a spreadsheet shows it as text. A cell
  that is a plain number (`-3.5`, `+2`, `1e3`) is left as it is.
- One helper (`textCell`, called by `csvLine`) serves the three files. The SHA-256 of an audit export is of the file as
  written, so it already covers the prefix.
