package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
)

// freezeReadback checks every frozen extension under its renamed path: the historyName still holds
// the frozen text and historyConfig.id is the id it held before the batch (a difference is a
// mismatch, with both ids). An id the station does not give leaves the verdict unverified. It
// returns the entries to append to requested and observed and the verdict reached so far.
func freezeReadback(c plan.Client, frozen []frozenName, verdict string) (requested, observed []any, _ string, err error) {
	for _, f := range frozen {
		_, nodes, err := plan.Handle(c, "station:|slot:"+f.newPath, 2)
		if err != nil {
			return nil, nil, "", err
		}
		got, err := plan.Observe(nodes, "historyName", "baja:Format")
		if err != nil {
			return nil, nil, "", err
		}
		var id any // null when the station gave none: never guessed
		if n, err := plan.Observe(nodes, "historyConfig/id", "history:HistoryId"); err != nil {
			return nil, nil, "", err
		} else if n != "" {
			id = n
		}
		requested = append(requested, obj("history_ext", f.newPath, "historyName", f.text, "stored_id", f.id,
			"pattern_lost", true, "old_pattern", f.pattern))
		observed = append(observed, obj("history_ext", f.newPath, "historyName", got, "stored_id", id))
		switch {
		case got != f.text || (id != nil && id != f.id):
			verdict = "mismatch"
		case id == nil && verdict == "verified":
			verdict = "unverified"
		}
	}
	return requested, observed, verdict, nil
}
