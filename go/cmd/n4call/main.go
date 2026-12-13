// Command n4call is the bench client of the mcp-n4 server: it starts the server command given after "--" over stdio
// and runs the tool calls of a JSON-lines file in one session. A write is a dry run only unless --execute is given,
// then dry run -> confirmation token -> execute; a destructive write also needs --allow-destructive and its own
// line's "execute": true. One JSON line of output per request; credential values are masked. It lives at
// go/cmd/n4call, the name go/go-tool.sh `go_tool_bin <go-dir> n4call` builds (./cmd/<tool>), so a toolbelt script that
// drives the server (toolbelt/live-write-check.sh) runs a binary never older than its Go sources (issue #1501).
//
//	n4call --calls FILE [--execute [--allow-destructive] | --dry-run-only] [--call-timeout SECONDS] -- SERVER [SERVER ARGS...]
//
// Exit: 0 every call answered without error; 1 a tool error or a server failure; 2 usage.
package main

import (
	"os"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/benchcall"
)

var command = func(args []string, s cli.Stdio) int { return benchcall.Main(args, s, os.Environ()) }

func main() { cli.Run(command) }
