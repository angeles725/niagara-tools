// Command audit-signing-roots lists Gradle roots flagged by lint-structure L15.
// Run through scripts/audit-signing-roots.sh, which builds the binary on demand.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/signingaudit"
)

func main() { cli.Run(signingaudit.Main) }
