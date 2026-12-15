// Command quickref generates build-n4-module-kit/quickref/<kind>.md, the one-page card of each module kind, and
// with --check fails when a committed card differs from a fresh generation. Run it through
// toolbelt/gen-quickref.sh, which builds this binary on demand and passes the default kit root.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/quickref"
)

func main() { cli.Run(quickref.Main) }
