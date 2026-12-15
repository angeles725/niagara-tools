// Command module-package-overlap lists every Java package that two or more module jars of an installation's
// modules/ directory carry, with each pair's module.xml dependency relation. Read-only. Run it through
// toolbelt/module-package-overlap.sh, which builds this binary on demand.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/pkgoverlap"
)

func main() { cli.Run(pkgoverlap.Main) }
