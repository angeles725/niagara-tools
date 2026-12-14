### Changed — mcp-n4: a short `tools/list`, `n4_help`, `--tools` profiles and a size gate (#1543)

- `tools/list` sent every tool's whole description and schema: 106 tools, about 393 KB (about 98k tokens) on every
  model request of a harness. It now sends one authored description per tool (`short_description` in
  `registry.json`, at most 200 characters) and the first sentence (at most 90 characters) of each schema property
  description. Names, types, enums, defaults and `required` are unchanged. The reply went from 268,785 bytes
  (read-only) to 77,150 and from 391,744 (with `--allow-writes`) to 123,805: 72 % and 69 % less.
- New read tool `n4_help {tool}`: the full description and the complete input schema, unchanged, plus `profile`,
  `listed`, `needs_session` and `annotations`. An unknown name is a tool error that lists the close names. With no
  tool it lists the profiles and their tools. It needs no session and no station request.
- `registry.json` keeps the full text in `description` and `inputSchema`; the server refuses to start with a tool
  that has no `short_description` (or one over 200 characters) or no known `profile`. The goldens
  `testdata/tools/<tool>.json` now hold the listing form; `go test ./internal/mcpn4/registry -run
  TestListingMatchesTheToolsListGoldens -update` rewrites them after a deliberate edit.
- `--tools PROFILE[,PROFILE...]` (repeatable) lists and serves only the tools of those profiles, plus
  `n4_connect` and `n4_help`: `core`, `health`, `alarms`, `history`, `security`, `schedules`, `drivers`, `tags`,
  `write`. The default `all` is today's list. `write` still needs `--allow-writes`. An unknown profile is a start
  error, exit 2, that lists the known names. A tool outside the selection is refused with its profile.
- Size gate: `registry/size_test.go` measures the reply for the default, with writes and for each profile, and
  fails above a per-selection budget: `core` 14,804 bytes, `health` 18,472, `alarms` 7,149, `history` 22,026,
  `security` 7,096, `schedules` 3,497, `drivers` 4,920, `tags` 7,642, `write` 47,863 (budgets 5 % above).
- One server for several stations: design only, `mcp-n4-kit/docs/multi-station.md` (options, credentials per station,
  recommendation: per-station credentials for `n4_connect`, no `station` argument on every tool). No code.
- `n4_reorder_slots` now says in its listing that it moves dynamic properties, not actions or topics.
- Tests: `registry/{listing,golden,profiles,size}_test.go`, `jsonrpc/{help,profiles}_test.go`, `cli/tools_test.go`,
  `blackbox/help_test.go`; the `--help` replies of `cli/testdata/argv.golden.jsonl` name the new flag.
