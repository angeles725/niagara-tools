package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The reads of the orphan candidates (#1295).

// readOrphans reads, for each candidate, the newest record (its time and what its status says about the
// record type) and, when the page gave no record count, the count, haWorkers at a time. A failed read leaves
// its field null and says why in read_note. The result is each candidate's kind.
func (r *haRun) readOrphans(items []*pyjson.Object) []recordKind {
	kinds := make([]recordKind, len(items))
	notes := make([]string, len(items))
	reads := make([]int, len(items))
	r.beginPool()
	errs := runPool(len(items), func(i int) {
		id := cellText(items[i], "id")
		reads[i] = 1
		defer r.finished("orphans", len(items), 2)
		if lookup(items[i], "records") == nil {
			total, note, _ := r.t.countHistory(id, "", r.timeout)
			items[i].Set("records", total)
			notes[i], reads[i] = note, 2
		}
		last, kind, kindNote := r.t.probeHistory(id, r.timeout)
		items[i].Set("last_record", last)
		kinds[i], notes[i] = kind, strings.TrimSpace(notes[i]+" "+kindNote)
	})
	for i, item := range items {
		r.requests += max(reads[i], 1)
		if errs[i] != nil {
			kinds[i], notes[i] = kindUnknown, errs[i].Error()
		}
		if notes[i] != "" {
			item.Set("read_note", notes[i])
		}
	}
	return kinds
}
