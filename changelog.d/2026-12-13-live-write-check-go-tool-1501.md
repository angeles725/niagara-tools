### Changed — live-write-check.sh builds mcp-n4 and n4call through go_tool_bin, new go/cmd/n4call (#1501)

- A binary no `--n4call` / `--mcp-n4` flag names is made current by `go_tool_bin`: no stale one runs on a station.
- The dry run makes them current too (a failed build is a note, the plan prints); a real run that cannot is exit 3.
- New launcher name `go/cmd/n4call` (the bench client, same code as `cmd/mcp-n4/n4call`) so `go_tool_bin` can build it.
- The script shrinks from 464 to 460 lines; its `script-debt.txt` entry is lowered.
- Not done: the port of the suite to `go/internal/livewrite` and `manual-shots.sh` on the same list.
