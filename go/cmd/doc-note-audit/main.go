// Command doc-note-audit finds local help passages for manual review.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/docnoteaudit"
)

func main() { cli.Run(docnoteaudit.Main) }
