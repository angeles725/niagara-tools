package wsplacement

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// A relayout of the nodes a module created (issue #1353) goes wrong in two ways the add( rule above never sees. WSP3: it moves a node
// by remove and add, which drops every link into and out of it (a move is set("wsAnnotation", ...), which keeps the component).
// WSP4: a method named *relayout* that sets positions and looks at nothing on the sheet, so two blocks end in the same cell. Both read one method (javasrc
// Methods), literal contents masked, comments blanked; both are advisory rows a reviewer confirms: a collision check made in a
// helper method, or a Map's remove in a layout method, is a false WARN.
var (
	removeCall = rx(`(^|[^A-Za-z0-9_])(remove|removeAll)[[:space:]]*\([^)]`)
	slotAdd    = rx(`(^|[^A-Za-z0-9_])add[[:space:]]*\([[:space:]]*[^0-9[:space:]][^;]*,`)
	layoutName = rx(`[Ll]ayout`)
	relayoutNm = rx(`[Rr]e[Ll]ayout`)
	collision  = rx(`WsRelayout|[Oo]verlap|[Cc]ollid|[Cc]ollision|[Oo]ccupied|[Oo]ccupancy|isFree`)
)

const (
	msgWsp3 = "WSP3: %s() moves a node by remove and add -- the remove drops every link into and out of it; move it with " +
		"set(\"wsAnnotation\", BWsAnnotation.make(p, q, w)) and keep the component (types/logic-authoring.md §Wire-sheet placement)"
	msgWsp4 = "WSP4: %s() places nodes with no collision check -- build the occupancy of every sibling first " +
		"(WsRelayout, types/logic-authoring.md §Wire-sheet placement)"
)

// fileRows are the whole-file rows: WSP2 (a frozen component property never placed), then WSP3 and WSP4 per method.
func fileRows(f *javasrc.File, text []string) []lint.Finding {
	var out []lint.Finding
	if fd, ok := frozenFinding(f, text); ok {
		out = append(out, fd)
	}
	mask := javasrc.MaskLiterals(text)
	for _, m := range f.Methods() {
		lines, code := text[m.Start-1:m.End], mask[m.Start-1:m.End]
		placed := guarded(lines)
		if placed && relayoutNm.MatchString(m.Name) && !anyMatch(code, collision) {
			out = append(out, lint.Finding{Line: m.Start, Msg: strings.Replace(msgWsp4, "%s", m.Name, 1)})
		}
		if placed || layoutName.MatchString(m.Name) {
			if at := removeAndAdd(code); at > 0 {
				out = append(out, lint.Finding{Line: m.Start + at - 1, Msg: strings.Replace(msgWsp3, "%s", m.Name, 1)})
			}
		}
	}
	return out
}

// removeAndAdd is the 1-based line, in the method, of the first remove( that has a slot add( after it or on the same line; 0 when the
// method does not both remove and add.
func removeAndAdd(code []string) int {
	first := 0
	for i, c := range code {
		if first == 0 && removeCall.MatchString(c) {
			first = i + 1
		}
		if first > 0 && slotAdd.MatchString(c) {
			return first
		}
	}
	return 0
}

func anyMatch(lines []string, re interface{ MatchString(string) bool }) bool {
	for _, l := range lines {
		if re.MatchString(l) {
			return true
		}
	}
	return false
}
