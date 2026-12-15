// Package launchergen generates the body of the toolbelt launchers that differ only in their tool name: the lines
// from the first non-comment line (`set -u`) to the end of the file. The leading `#` header stays hand-written, as the
// lint index and the docs read it. The table is build-n4-module-kit/toolbelt/launchers.tsv.
package launchergen

import (
	"fmt"
	"regexp"
	"strings"
)

// Row is one generated launcher: toolbelt/<Name>.sh runs go/bin/<Binary> with Args, then "$@".
type Row struct {
	Name   string // the script name without .sh; it prefixes the "no Go module" message
	Binary string // the go/cmd tool go_tool_bin builds
	Args   string // text between `exec "$BIN"` and "$@" (an n4lint rule name); "" when the table says "-"
	Lead   string // which comment and blank lines follow `set -u`: a key of leads
}

// leads are the comment and blank lines the launchers carry between `set -u` and `here=`; each is one hand-written
// variant of the same stanza, kept so adopting the table changes no byte.
var leads = map[string]string{
	"plain": "",
	"blank": "\n",
	"symlink": "# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) " +
		"links this script from another dir.\n",
	"readlink": "\n# readlink -f: resolve a symlinked copy of this file (report-module test toolbelts) to the real kit, " +
		"so ../../go exists.\n",
	"readlink-short": "\n# readlink -f: resolve a symlinked copy of this file to the real kit, so ../../go exists.\n",
}

var wordRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ParseTable reads the tab-separated table: name, binary, args ("-" for none), lead. Blank lines and lines starting
// with # are skipped. Every error names the 1-based line.
func ParseTable(text string) ([]Row, error) {
	var rows []Row
	seen := map[string]int{}
	for i, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" || line[0] == '#' {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 4 {
			return nil, fmt.Errorf("line %d: want 4 tab-separated fields (name binary args lead), got %d", i+1, len(f))
		}
		r := Row{Name: f[0], Binary: f[1], Args: f[2], Lead: f[3]}
		if r.Args == "-" {
			r.Args = ""
		}
		switch _, known := leads[r.Lead]; {
		case !wordRE.MatchString(r.Name) || !wordRE.MatchString(r.Binary):
			return nil, fmt.Errorf("line %d: name %q and binary %q must be plain words", i+1, r.Name, r.Binary)
		case !known:
			return nil, fmt.Errorf("line %d: unknown lead %q", i+1, r.Lead)
		case seen[r.Name] != 0:
			return nil, fmt.Errorf("line %d: %s is already listed on line %d", i+1, r.Name, seen[r.Name])
		}
		seen[r.Name] = i + 1
		rows = append(rows, r)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("no launcher is listed")
	}
	return rows, nil
}
