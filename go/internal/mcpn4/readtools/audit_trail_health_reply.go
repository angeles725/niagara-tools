package readtools

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// trailLists are the record lists of the reply, in order; the notes say what each is and is not.
var trailLists = []string{"gaps", "out_of_order", "clear_records", "empty_user"}

// reply is the reply of the call: the sources, the findings and the record lists, each cut to
// trailListCap with counts holding the totals.
func (r *trailRun) reply(span string, sources []any) *pyjson.Object {
	out := obj("gap_threshold", span, "sources", sources, "findings", r.findings)
	counts := obj("findings", len(r.findings))
	notes := append([]any{}, r.notes...)
	for _, l := range trailLists {
		items := r.lists[l]
		counts.Set(l, len(items))
		if len(items) > trailListCap {
			notes = append(notes, fmt.Sprintf(trailCapped, l, trailListCap, len(items)))
			items = items[:trailListCap]
		}
		out.Set(l, list(haCapped(items)))
	}
	out.Set("counts", counts)
	out.Set("gap_note", trailGapNote)
	out.Set("list_notes", obj("out_of_order", trailOutOfOrderNote, "clear_records", trailClearNote, "empty_user", trailEmptyNote))
	out.Set("statement", trailStatement)
	if len(notes) > 0 {
		out.Set("notes", notes)
	}
	out.Set("elapsed_ms", r.ms)
	return out
}
