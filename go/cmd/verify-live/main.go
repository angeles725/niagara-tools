// Command verify-live is the read-only live check of a deployed Niagara module (issue #1573). Run it through
// build-n4-module-kit/toolbelt/verify-live.sh, which builds this binary on demand and keeps the header that documents
// the options and the exit codes.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/verifylive"
)

func main() { cli.Run(verifylive.Main) }
