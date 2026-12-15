// Command n4kit is the kit's one entry command: a dispatcher over the existing tools (new, build, deploy,
// lint, state, doctor, verify). Run it through toolbelt/n4kit.sh, which builds this binary on demand.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/n4kit"
)

func main() { cli.Run(n4kit.Main) }
