package buildstatefields

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/gen"
)

// indexRows checks every INDEX row against its retro (present, marker in domain and equal to the
// row's status) and returns the set of indexed retro files.
func indexRows(indexText, retrodir string, s cli.Stdio) (map[string]bool, string, int) {
	rows := map[string]bool{}
	for _, line := range Lines(indexText) {
		r, ok := ParseIndexRow(line)
		if !ok {
			continue
		}
		if r.Status == "" {
			return nil, fmt.Sprintf("INDEX row for %s has no valid review-status (pending|folded)", r.File), ExitFail
		}
		path := retrodir + "/" + r.File
		if !gen.IsRegular(path) {
			return nil, "INDEX row points at a missing retro: " + r.File, ExitFail
		}
		b, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(s.Err, "sweep: cannot read %s: %v\n", path, err) // no marker read: tolerated, as before
		}
		if m := Marker(string(b)); m != "" {
			if m != "pending" && m != "folded" {
				return nil, fmt.Sprintf("retro marker out of domain: %s has review-status '%s' (pending|folded)", r.File, m), ExitFail
			}
			if m != r.Status {
				return nil, fmt.Sprintf("retro marker disagrees with INDEX row: %s marker='%s' INDEX='%s'", r.File, m, r.Status), ExitFail
			}
		}
		rows[r.File] = true
	}
	return rows, "", ExitOK
}

// unindexedRetro names the first retro (sorted, INDEX.md and dot-files excluded) with no INDEX row.
func unindexedRetro(retrodir string, rows map[string]bool) (string, int) {
	entries, err := os.ReadDir(retrodir)
	if err != nil {
		return fmt.Sprintf("cannot list retros dir: %s: %v", retrodir, err), ExitEnv
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if n := e.Name(); strings.HasSuffix(n, ".md") && !strings.HasPrefix(n, ".") && n != "INDEX.md" {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		if !rows[n] {
			return "retro has no INDEX row: " + n, ExitFail
		}
	}
	return "", ExitOK
}
