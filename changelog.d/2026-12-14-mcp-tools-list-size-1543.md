### Changed — mcp-n4: `tools/list` sends short descriptions, the full text moves to `n4_help` (#1543)

- `tools/list` sent every tool's whole description and schema: 106 tools, about 393 KB (about 98k tokens) on every
  model request of a harness. It now sends one authored description per tool (`short_description` in
  `registry.json`, at most 200 characters) and the first sentence (at most 90 characters) of each schema property
  description. Names, types, enums, defaults and `required` are unchanged. The read tools went from 269,138 to
  76,962 bytes.
- New read tool `n4_help {tool}`: the full description and the complete input schema, unchanged, plus `listed`,
  `needs_session` and `annotations`. An unknown name is a tool error that lists the close names. It needs no
  session and no station request.
- `registry.json` keeps the full text in `description` and `inputSchema`; the server refuses to start with a tool
  that has no `short_description` or one over 200 characters. The goldens `testdata/tools/<tool>.json` now hold
  the listing form; `go test ./internal/mcpn4/registry -run TestListingMatchesTheToolsListGoldens -update`
  rewrites them after a deliberate edit.
- `n4_reorder_slots` now says in its listing that it moves dynamic properties, not actions or topics.
- Tests: `registry/listing_test.go`, `registry/golden_test.go`, `jsonrpc/help_test.go`.
- `--tools PROFILE[,PROFILE...]` (repeatable) lists and serves only the tools of those profiles, plus `n4_connect`
  and `n4_help`: `core`, `health`, `alarms`, `history`, `security`, `schedules`, `drivers`, `tags`, `write`. The
  default `all` is today's list. `write` still needs `--allow-writes`. An unknown profile is a start error, exit 2,
  that lists the known names. A tool outside the selection is refused with its profile. Each tool carries
  `profile` in `registry.json` (required). `n4_help` with no argument lists the profiles and their tools.
- Tests: `registry/profiles_test.go`, `jsonrpc/profiles_test.go`, `cli/tools_test.go`, `blackbox/help_test.go`;
  the `--help` replies of `cli/testdata/argv.golden.jsonl` name the new flag.
