// Command template-drift reports which kit fixes a module's own copy of a template (the dashboard login, the
// service export) lacks. Run it through toolbelt/template-drift.sh, which builds this binary on demand.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/templatedrift"
)

func main() { cli.Run(templatedrift.Main) }
