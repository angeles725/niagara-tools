// Command bql-lex lexes the BQL strings of a module with the tokenizer a Niagara install ships (issue #1556).
// Run it through build-n4-module-kit/toolbelt/bql-lex.sh, which builds this binary on demand.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/bqllex"
	"github.com/angeles725/niagara-tools/go/internal/cli"
)

func main() { cli.Run(bqllex.Main) }
