package pkgoverlap

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/jarversion"
	"github.com/angeles725/niagara-tools/go/internal/modulejars"
)

// Exit codes: the report is not a verdict, so it is 0 whatever it finds.
const (
	ExitOK    = 0
	ExitUsage = 2 // usage: not one <modules-dir>, an unknown option
	ExitEnv   = 3 // a root that is not a directory or holds no jar, a jar that cannot be read
)

const tool = "module-package-overlap"
const usage = "usage: module-package-overlap [--counts] <modules-dir>\n"

// Main implements `module-package-overlap [--counts] <modules-dir>`. Each overlapping package is one OVERLAP
// row (the package, the jars that hold it, how many class names two jars both hold, each pair's relation);
// --counts prints the SUMMARY row alone. A jar that cannot be read is named on stderr and the exit is 3, after
// the report of the jars that could be.
func Main(args []string, s cli.Stdio) int {
	counts := len(args) > 0 && args[0] == "--counts"
	if counts {
		args = args[1:]
	}
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		fmt.Fprint(s.Err, usage)
		return ExitUsage
	}
	dir := args[0]
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		fmt.Fprintf(s.Err, "%s: not a directory: %s\n", tool, dir)
		return ExitEnv
	}
	names, err := modulejars.Regular(dir)
	if err != nil {
		fmt.Fprintf(s.Err, "%s: cannot list %s: %s\n", tool, dir, jarversion.Reason(err))
		return ExitEnv
	}
	if len(names) == 0 {
		fmt.Fprintf(s.Err, "%s: no *.jar under %s\n", tool, dir)
		return ExitEnv
	}
	sort.Strings(names)
	var mods []*module
	code := ExitOK
	for _, n := range names {
		m, err := readModule(dir+"/"+n, n)
		if err != nil {
			fmt.Fprintf(s.Err, "%s: cannot read %s: %s\n", tool, dir+"/"+n, jarversion.Reason(err))
			code = ExitEnv
			continue
		}
		mods = append(mods, m)
	}
	rep := build(mods)
	if !counts {
		for _, r := range rep.rows {
			fmt.Fprintln(s.Out, r)
		}
	}
	fmt.Fprintln(s.Out, rep.summary())
	return code
}
