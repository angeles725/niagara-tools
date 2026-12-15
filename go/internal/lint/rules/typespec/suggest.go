package typespec

import (
	"sort"
	"strings"
)

// nearest is up to three spec names (with the given prefix) whose type is within two edits of typ, or equal to it
// ignoring case, or
// (at four letters or more) one that contains the other; closest first, then by name.
func nearest(typ string, types map[string]string, prefix string) []string {
	type cand struct {
		spec string
		d    int
	}
	var cs []cand
	low := strings.ToLower(typ)
	for spec := range types {
		if !strings.HasPrefix(spec, prefix) {
			continue
		}
		name := spec[len(prefix):]
		d := distance(low, strings.ToLower(name))
		lname := strings.ToLower(name)
		if d > 2 && len(low) >= 4 && len(name) >= 4 && (strings.Contains(lname, low) || strings.Contains(low, lname)) {
			d = 2
		}
		if d <= 2 {
			cs = append(cs, cand{spec, d})
		}
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].d < cs[j].d || cs[i].d == cs[j].d && cs[i].spec < cs[j].spec })
	var out []string
	for i := 0; i < len(cs) && i < 3; i++ {
		out = append(out, cs[i].spec)
	}
	return out
}

// distance is the Levenshtein distance of a and b.
func distance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}
