// Command live-write-check runs a dashboard module's write-API checks against a fixture that it makes and removes
// (issue #1501). Run it through build-n4-module-kit/toolbelt/live-write-check.sh, which builds this binary on demand
// and keeps the header that documents the spec file, the options and the exit codes.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/livewrite"
)

func main() { cli.Run(livewrite.Main) }
