// Command widget-checks reviews selected patterns in AMD widget classes.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/widgetchecks"
)

func main() { cli.Run(widgetchecks.Main) }
