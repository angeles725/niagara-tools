// Command help-page-missing checks staged help filenames for palette entries.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/helppage"
)

func main() { cli.Run(helppage.Main) }
