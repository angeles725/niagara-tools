// Command doc-html-shape checks the generated help directory before packaging.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/docshape"
)

func main() { cli.Run(docshape.Main) }
