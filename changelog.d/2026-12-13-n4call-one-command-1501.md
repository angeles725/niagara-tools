### Removed — the duplicate bench client go/cmd/mcp-n4/n4call (#1501)

- `go/cmd/mcp-n4/n4call` is gone: `go/cmd/n4call` is the one n4call command, the name `go_tool_bin` builds.
- Nothing in scripts, toolbelt, tests or CI used the old path; the README and n4-probe usage now name the new one.
