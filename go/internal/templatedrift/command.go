package templatedrift

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// Exit codes of template-drift.
const (
	ExitOK    = 0 // every template copy found is current, or no module holds template code
	ExitDrift = 1 // a module root holds an old shape of a template
	ExitUsage = 2
	ExitNone  = 3 // no module root below any path given
	// ExitIncomplete is a source that exists and could not be read, when no drift was found.
	ExitIncomplete = 4
)

const usage = "usage: template-drift.sh [--summary] <path>...\n" +
	"  <path>   a module root, or a directory with module roots below it (a part is <Module>-rt|ux|wb|se with src/)\n" +
	"  --summary  print only the counts line: no path is named (for a sweep over client folders)\n" +
	"exit 0 current · 1 an old shape · 2 usage · 3 no module root · 4 INCOMPLETE: a source could not be read\n"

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
	u := &unread{}
	for _, path := range paths {
		from := len(u.list)
		roots := findRoots(path, u)
		u.report(s.Err, from, quiet)
		if len(roots) == 0 && len(u.list) == from {
			why := "below " + path
			if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
				why = path + " (not found)"
			}
			fmt.Fprintf(s.Err, "template-drift: no module root %s\n", why)
			continue
		}
		for _, root := range roots {
			from := len(u.list)
			states := check(root, u)
			u.report(s.Err, from, quiet)
			printRoot(s.Out, &t, root, states, len(u.list) > from, quiet)
		}
	}
	if t.roots == 0 && len(u.list) == 0 {
		return ExitNone
	}
	t.unread = len(u.list)
	printSummary(s.Out, t)
	switch {
	case t.drift > 0:
		return ExitDrift
	case t.unread > 0:
		return ExitIncomplete
	}
	return ExitOK
}
