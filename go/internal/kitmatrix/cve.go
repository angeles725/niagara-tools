package kitmatrix

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// parseVersion is the numbers of a dotted version, padded to four.
func parseVersion(v string) ([]int, bool) {
	parts := strings.Split(v, ".")
	if len(parts) < 2 || len(parts) > 4 {
		return nil, false
	}
	out := make([]int, 4)
	for i, p := range parts {
		n, err := strconv.ParseUint(p, 10, 31)
		if err != nil {
			return nil, false
		}
		out[i] = int(n)
	}
	return out, true
}

// rangeFor is the range of c with the longest line that version is on.
func rangeFor(c cve, version string) (best affected, ok bool) {
	for _, r := range c.Ranges {
		if strings.HasPrefix(version, r.Line+".") && len(r.Line) > len(best.Line) {
			best, ok = r, true
		}
	}
	return best, ok
}

// lookup prints the rows that apply to version and returns how many did.
func lookup(d versionData, version string, w io.Writer) int {
	v, _ := parseVersion(version)
	applied, covered := 0, false
	for _, c := range d.CVEs {
		r, ok := rangeFor(c, version)
		if !ok {
			continue
		}
		covered = true
		before, _ := parseVersion(r.Before)
		if slices.Compare(v, before) >= 0 {
			continue
		}
		applied++
		fmt.Fprintf(w, "%s  %s\n  %s\n  checked %s: %s\n", c.ID, c.Summary, r, c.Checked, strings.Join(c.Sources, " "))
	}
	switch {
	case !covered:
		fmt.Fprintf(w, "kit-matrix: no row covers %s\n", version)
	case applied == 0:
		fmt.Fprintf(w, "kit-matrix: no row applies to %s\n", version)
	}
	fmt.Fprintf(w, "kit-matrix: no match is not proof of safety: only the %d CVEs of %s.json (checked %s) were "+
		"compared; read the vendor's current bulletins.\n", len(d.CVEs), versionsStem, d.Checked)
	return applied
}
