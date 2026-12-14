// Command registry-merge is the git merge driver of go/internal/mcpn4/registry/registry.json.
// Run it through scripts/registry-merge.sh (git calls it as `registry-merge %O %A %B %P`).
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/registrymerge"
)

func main() { cli.Run(registrymerge.Main) }
