### Changed — live-write-check.sh: the logic is Go (go/internal/livewrite), the script is a launcher (#1501)

- `go/cmd/live-write-check` holds the spec checks, the plan, the real run, the rollback and the end-state comparison.
- `toolbelt/live-write-check.sh` builds it through `go_tool_bin` and execs it: 460 lines of bash, now a 78-line launcher.
- Options, messages and exit codes are the bash script's: 115 fixture runs gave the same output, exit code and calls.
- Only a parallel race's curl call order and the `race.N.status` scratch files of a kept work dir are not the same.
- jq, curl, diff and timeout stay external tools; n4call and mcp-n4 are made current through go_tool_bin as before.
