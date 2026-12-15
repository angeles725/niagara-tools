// Command type-index builds and queries the per-version index of an install's types and slots (issue #1557). Run it
// through
// toolbelt/type-index.sh, which builds this binary on demand.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

func main() { cli.Run(typeindex.Main) }
