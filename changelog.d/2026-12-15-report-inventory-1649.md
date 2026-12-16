### Added — internal inventory comparison (#1649)

- `go/internal/n4report` compares two saved v1 MCP inventory exports offline. It reports changed slot names without values and leaves additions and removals unknown if either export was truncated.
