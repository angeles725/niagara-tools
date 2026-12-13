package niagaraversion

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/winpath"
)

// readWindows reads a Windows drive path (C:\Niagara\... or C:/Niagara/...) as its /mnt/c/... mount and says so
// once on stderr, so the operator does not translate it by hand (#1498). Any other value, a UNC path included,
// comes back as given.
func readWindows(s cli.Stdio, p string) string {
	out, changed, err := winpath.ToWSL(p)
	if err != nil || !changed {
		return p
	}
	fmt.Fprintf(s.Err, "check-target-version: INFO — %s read as %s\n", p, out)
	return out
}
