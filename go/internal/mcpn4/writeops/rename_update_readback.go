package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
)

// updateReadback checks each extension the action ran on, under its renamed path: its stored id
// equals the id its pattern resolves to now and its record count did not fall (records written
// since the count was read still count). An id that differs is a mismatch naming the extension and
// its fault text; a count that was not read leaves the verdict unverified.
func updateReadback(c plan.Client, u updateData, verdict string) (requested, observed []any, _ string, err error) {
	r, _ := c.(ordReader)
	for i, e := range u.exts {
		_, nodes, err := plan.Handle(c, "station:|slot:"+e.newPath, 2)
		if err != nil {
			return nil, nil, "", err
		}
		var stored, fault any // null when the station gave none: never guessed
		if v, err := plan.Observe(nodes, "historyConfig/id", "history:HistoryId"); err != nil {
			return nil, nil, "", err
		} else if v != "" {
			stored = v
		}
		if v, err := plan.Observe(nodes, "faultCause", "baja:String"); err != nil {
			return nil, nil, "", err
		} else if v != "" {
			fault = v
		}
		var after any
		if r != nil {
			if _, n, _, err := readHistoryCount(r, e.newID()); err == nil {
				after = n
			}
		}
		requested = append(requested, obj("history_ext", e.newPath, "stored_id", e.newID(), "record_count_at_least", u.counts[i]))
		observed = append(observed, obj("history_ext", e.newPath, "stored_id", stored, "expected_id", e.newID(),
			"fault_cause", fault, "record_count", obj("before", u.counts[i], "after", after)))
		before, b := u.counts[i].(int)
		now, a := after.(int)
		switch {
		case stored != nil && stored != e.newID(), b && a && now < before:
			verdict = "mismatch"
		case (stored == nil || !b || !a) && verdict == "verified":
			verdict = "unverified"
		}
	}
	return requested, observed, verdict, nil
}
