// Command stub-gen writes signature-only Java stubs of a Niagara install into a cache directory, for stub-compile.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/stubgen"
)

func main() { cli.Run(stubgen.Main) }
