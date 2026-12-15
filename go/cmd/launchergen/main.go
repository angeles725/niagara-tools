// Command launchergen rewrites the body of the generated toolbelt launchers listed in toolbelt/launchers.tsv and, with
// --check, fails when a listed launcher's body differs from the table. Run it through toolbelt/gen-launchers.sh, which
// builds this binary on demand and passes the default kit root.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/launchergen"
)

func main() { cli.Run(launchergen.Main) }
