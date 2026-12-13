// Command n4call is the bench client of the mcp-n4 server: the same command as cmd/mcp-n4/n4call, under the name
// go/go-tool.sh `go_tool_bin <go-dir> n4call` builds (./cmd/<tool>), so a toolbelt script that drives the server
// (toolbelt/live-write-check.sh) runs a binary that is never older than its Go sources (issue #1501).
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
