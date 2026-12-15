// Command kit-doctor is the one doctor command of the developer environment: one PASS, WARN or FAIL row per
// check, with the fix, over the kit's existing checks. scripts/doctor.sh builds and runs it; see
// go/internal/kitdoctor for the rules.
package main

import (
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/kitdoctor"
)

func main() { cli.Run(kitdoctor.Main) }
