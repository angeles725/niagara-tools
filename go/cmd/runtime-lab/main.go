// Command runtime-lab runs the lab experiments of build-n4-module-kit/labs on a lab station through the mcp-n4 write
// tools (issue #1577). It prints the plan by default; --run needs the station name, its URL and
// --i-understand-this-writes, and refuses a station whose name does not look like a lab. Build it with
// `cd go && go build -o bin/ ./cmd/runtime-lab ./cmd/n4call ./cmd/mcp-n4`.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/runtimelab"
)

func main() { cli.Run(runtimelab.Main) }
