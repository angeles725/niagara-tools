package templatedrift

import (
	"fmt"
	"os"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// Exit codes of template-drift.
const (
	ExitOK    = 0 // every template copy found is current, or no module holds template code
	ExitDrift = 1 // a module root holds an old shape of a template
	ExitUsage = 2
	ExitNone  = 3 // no module root below any path given
)

const usage = "usage: template-drift.sh [--summary] <path>...\n" +
	"  <path>   a module root, or a directory with module roots below it (a part is <Module>-rt|ux|wb|se with src/)\n" +
	"  --summary  print only the counts line: no path is named (for a sweep over client folders)\n"

// Main implements `template-drift [--summary] <path>...`: read-only, it never writes and never starts version
// control. Per module root it prints the template it came from, the shape found and the kit fixes missing; the last
// line counts roots, roots with drift and the old copies of each template.
func Main(args []string, s cli.Stdio) int {
	quiet := false
	var paths []string
	for _, a := range args {
		switch {
		case a == "--summary":
			quiet = true
		case a == "-h" || a == "--help":
			fmt.Fprint(s.Out, usage)
			return ExitOK
		case len(a) > 1 && a[0] == '-':
			fmt.Fprintf(s.Err, "template-drift: unknown option: %s\n%s", a, usage)
			return ExitUsage
		default:
			paths = append(paths, a)
		}
	}
	if len(paths) == 0 {
		fmt.Fprint(s.Err, usage)
		return ExitUsage
	}
	t := tally{old: map[string]int{}}
	for _, path := range paths {
		roots := findRoots(path)
		if len(roots) == 0 {
			why := "below " + path
			if _, err := os.Stat(path); err != nil {
				why = path + " (not found)"
			}
			fmt.Fprintf(s.Err, "template-drift: no module root %s\n", why)
			continue
		}
		for _, root := range roots {
			printRoot(s.Out, &t, root, check(root), quiet)
		}
	}
	if t.roots == 0 {
		return ExitNone
	}
	printSummary(s.Out, t)
	if t.drift > 0 {
		return ExitDrift
	}
	return ExitOK
}
