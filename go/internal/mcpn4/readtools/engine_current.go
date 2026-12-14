package readtools

import "github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"

// The rows of the summary page that say what the engine is doing now: suspended, and under the "Actions" title the
// component and the action it is running (EngineManager.SummaryPage :658-716). Read on 4.15.6.20 (#1194): an idle
// engine prints "false" and the word "null" for both names.

const (
	engSuspendedRow = "suspended"
	engComponentRow = "currentComponent"
	engActionRow    = "currentAction"
	engNullWord     = "null"
)

// engineSuspended is the suspended item of the scan: true or false as the page prints it, else null with a note.
func engineSuspended(rows []engineRow, out *pyjson.Object) {
	v, ok := engineValue(rows, "", engSuspendedRow)
	if !ok || (v != "true" && v != "false") {
		setItem(out, "suspended", nil, rowNote(engSuspendedRow, v, ok, engNotBool))
		return
	}
	out.Set("suspended", v == "true")
}

// engineCurrent is the component and the action the engine runs now: the page's text, null for the word null, and
// null with a note for a row the page does not have.
func engineCurrent(rows []engineRow) *pyjson.Object {
	out := pyjson.NewObject()
	for _, f := range []struct{ key, row string }{{"component", engComponentRow}, {"action", engActionRow}} {
		v, ok := engineValue(rows, "", f.row)
		switch {
		case !ok:
			setItem(out, f.key, nil, rowNote(f.row, v, ok, engNotBool))
		case v == engNullWord || v == "":
			out.Set(f.key, nil)
		default:
			out.Set(f.key, v)
		}
	}
	return out
}
