package readtools

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The total of n4_read_alarms and n4_event_report (#1433): the station's select count(*), and
// when it answers no whole number, what is known for certain instead, never a guess.

// Where a total came from (total_source).
const (
	totalFromCount       = "count"
	totalFromRows        = "rows"
	totalFromStateCounts = "state_counts"
)

// Messages of the fallback, as data.
const (
	msgTotalFromRows   = "%s; total is the %d %s returned, none cut (total_source rows)"
	msgTotalFromStates = "%s; total is the records_counted of the complete state_counts (total_source state_counts)"
)

// certainTotal is the total to report: the count when it answered one, else the number of rows
// (unit names them in the note: rows, events) when the answer was not cut, else records_counted of complete state counts (a reply object
// holding records_counted and complete), else nil. source says which, nil with the total; note
// is the count's note, extended with the source used when the count failed.
func certainTotal(count any, countNote string, rows int, unit string, truncated bool, states any) (total any, source any, note string) {
	if count != nil {
		return count, totalFromCount, countNote
	}
	if !truncated {
		return rows, totalFromRows, fmt.Sprintf(msgTotalFromRows, countNote, rows, unit)
	}
	if o, ok := states.(*pyjson.Object); ok {
		done, _ := o.Get("complete")
		n, _ := o.Get("records_counted")
		if c, isInt := n.(int); isInt && done == true {
			return c, totalFromStateCounts, fmt.Sprintf(msgTotalFromStates, countNote)
		}
	}
	return nil, nil, countNote
}
