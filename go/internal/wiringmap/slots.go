// Package wiringmap is generate-wiring-map (toolbelt/generate-wiring-map.sh): it scaffolds the wiring-map.md
// of a facade source tree, its OPERATOR slots in Table 1 and its SUMMARY/READONLY slots in Table 2, each row
// with the Workbench display name from the module lexicon, then the commissioning checklist.
package wiringmap

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// slotName is the first `name = "<slot>"` of an annotation, blanks as awk's [[:space:]] in the C locale. Any
// identifier ending in "name" matches, as in the bash scan.
var slotName = regexp.MustCompile(`name[ \t\n\v\f\r]*=[ \t\n\v\f\r]*"([^"]+)"`)

// Slots returns the slot names of the @NiagaraProperty annotations of one Java source, in source order:
// op those whose annotation code holds "OPERATOR", sum the others that hold "SUMMARY" or "READONLY". The
// annotations are javasrc.Annotations: a commented-out one is no slot, and name and flags are read from the
// code with comments blanked. One with no name, or never closed, is skipped.
func Slots(src string) (op, sum []string) {
	lines, _ := javasrc.Lines(strings.NewReader(src))
	for _, a := range javasrc.Annotations(lines, javasrc.OpensProperty) {
		m := slotName.FindStringSubmatch(a.Code)
		switch {
		case !a.Closed || m == nil:
		case strings.Contains(a.Code, "OPERATOR"):
			op = append(op, m[1])
		case strings.Contains(a.Code, "SUMMARY") || strings.Contains(a.Code, "READONLY"):
			sum = append(sum, m[1])
		}
	}
	return op, sum
}
