package silentprotection

import "strings"

// surfaceWriteLines marks the lines that write a surface slot (get<Slot>().setValue or set<Slot>( ).
func (ix *index) surfaceWriteLines(lines []string) []bool {
	marks := make([]bool, len(lines)+1)
	for i, ln := range lines {
		for _, s := range ix.surfSlots {
			if strings.Contains(ln, s.setValue) || strings.Contains(ln, s.setCall) {
				marks[i+1] = true
				break
			}
		}
	}
	return marks
}

// surfaced reports a local surface for the trip: its condition field is written to a surface slot
// somewhere in the tree (ii-B), its method writes a surface slot (2), or a non-private field written to a
// surface slot is assigned within followLines lines from the trip, inside the method (3).
func (ix *index) surfaced(t trip, lines []string, surfLine []bool, priv map[string]int) bool {
	if t.cond != "" && inList(t.cond, ix.surfList) {
		return true
	}
	for i := t.method.Start; i <= t.method.End; i++ {
		if surfLine[i] {
			return true
		}
	}
	for j := t.line; j <= t.line+followLines && j <= t.method.End; j++ {
		ln := cutComment(lines[j-1])
		for _, fld := range ix.surfFields {
			if _, p := priv[fld]; p {
				continue
			}
			// only the first occurrence of the field on the line is tested, as awk's index() finds it
			if pos := strings.Index(ln, fld); pos >= 0 {
				rest := strings.TrimLeft(ln[pos+len(fld):], space)
				if strings.HasPrefix(rest, "=") && !strings.HasPrefix(rest, "==") {
					return true
				}
			}
		}
	}
	return false
}
