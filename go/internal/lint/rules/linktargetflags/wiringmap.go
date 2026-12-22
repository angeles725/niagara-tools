package linktargetflags

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

var (
	section  = regexp.MustCompile(`^##[[:space:]]`)
	slotCell = regexp.MustCompile("^`[A-Za-z_][A-Za-z0-9_]*`$")
	selfCell = regexp.MustCompile(`^\(?(self|self-set|n/a|none)\)?$`)
	letter   = regexp.MustCompile(`[a-z]`)
)

// Configure reads the --wiring-map file. A path that is not a regular file is the bash lint's error; a
// file that cannot be read is an env error too (the bash awk printed its error and went on with no target).
func (*rule) Configure(a lint.Args) (lint.Configured, error) {
	path := a.Last("--wiring-map")
	if path == "" {
		return &rule{targets: map[string]bool{}}, nil
	}
	if st, err := os.Stat(path); err != nil || !st.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: --wiring-map file not found: %s\n", ID, path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: cannot read --wiring-map %s: %v\n", ID, path, err)
	}
	return &rule{targets: tableTwo(strings.TrimSuffix(string(data), "\n"))}, nil
}

// tableTwo is the awk harvest: the backticked first-column slots of each Table 2 section whose Source cell,
// lowered, trimmed and with backticks removed, names a source (a letter, and not _(fill)_, self, self-set,
// n/a or none, optionally parenthesised).
func tableTwo(text string) map[string]bool {
	targets := map[string]bool{}
	in2, header, scol := false, false, 3
	for _, ln := range strings.Split(text, "\n") {
		if section.MatchString(ln) {
			in2, header, scol = strings.Contains(ln, "Table 2"), false, 3
			continue
		}
		if !in2 || !strings.HasPrefix(ln, "|") {
			continue
		}
		c := strings.Split(ln, "|") // c[0] is the text before the leading pipe, as awk's c[1]
		if !header {
			header = true
			for k := 1; k < len(c); k++ {
				if strings.HasPrefix(linescan.Trimmed(c[k]), "Source") {
					scol = k
				}
			}
			continue
		}
		slot, src := cell(c, 1), lint.ASCIILower(cell(c, scol))
		src = linescan.Trimmed(strings.ReplaceAll(src, "`", ""))
		if !slotCell.MatchString(slot) || !letter.MatchString(src) || src == "_(fill)_" || selfCell.MatchString(src) {
			continue
		}
		targets[strings.ReplaceAll(slot, "`", "")] = true
	}
	return targets
}

// cell is the trimmed k-th cell (0-based after the text before the leading pipe), "" past the last one.
func cell(c []string, k int) string {
	if k < len(c) {
		return linescan.Trimmed(c[k])
	}
	return ""
}
