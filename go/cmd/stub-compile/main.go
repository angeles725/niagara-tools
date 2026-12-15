// Command stub-compile compiles the kit's template and fixture Java, and the java snippets of its guides, against
// the signature-only stubs stub-gen wrote from a Niagara install. Exit 3 means the stubs are not available.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/stubcompile"
)

func main() { cli.Run(stubcompile.Main) }
