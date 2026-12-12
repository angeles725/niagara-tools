package writeops

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The station names a refused alarm class by its display name ("Default Alarm Class"); the slot
// name (defaultAlarmClass) is what alarm_class takes. permission_failed_class_slots maps each
// refused text to the slot name, with one read of the class table, and only when a class was refused.

// alarmClassNamesQuery reads each alarm class's slot path and display name, by position.
const alarmClassNamesQuery = "select slotPath, displayName from alarm:AlarmClass"

const slotsKey = "permission_failed_class_slots"

// withClassSlots adds permission_failed_class_slots to observed when shown (the station's reply)
// is a non-empty list of refused classes.
func withClassSlots(observed *pyjson.Object, c plan.Client, shown any) *pyjson.Object {
	refused, _ := shown.([]any)
	if len(refused) == 0 {
		return observed
	}
	slots, display := alarmClassNames(c)
	out := make([]any, len(refused))
	for i, raw := range refused {
		var class any
		if text, ok := raw.(string); ok {
			class = resolveClass(text, slots, display)
		}
		out[i] = obj("class", class, "as_reported", raw)
	}
	observed.Set(slotsKey, out)
	return observed
}

// resolveClass is the slot name text is: a slot name itself, else the one class whose display
// name is text; nil when none or several match (never guessed).
func resolveClass(text string, slots map[string]bool, display map[string][]string) any {
	if slots[text] {
		return text
	}
	if names := display[text]; len(names) == 1 {
		return names[0]
	}
	return nil
}

// alarmClassNames is the slot names of the station's alarm classes and, per display name, the
// slot names that show it. A read that fails leaves both empty: the refusal is already reported.
func alarmClassNames(c plan.Client) (map[string]bool, map[string][]string) {
	slots, display := map[string]bool{}, map[string][]string{}
	g, ok := c.(ordGetter)
	if !ok {
		return slots, display
	}
	ord, err := bql.ComposeOrd(historyIDsBase, alarmClassNamesQuery)
	if err != nil {
		return slots, display
	}
	text, cut, err := g.GetOrd(ord, historyIDsTimeout, bql.MaxResponseBytes)
	if err != nil {
		return slots, display
	}
	if cut {
		text = bql.CompleteRecords(text)
	}
	columns, rows, _, err := bql.ParseCSV(text, bql.MaxRowsLimit, nil)
	if err != nil || len(columns) < 2 {
		return slots, display
	}
	for _, row := range rows { // by position: a localized station translates the header
		p, _ := row.Get(columns[0])
		d, _ := row.Get(columns[1])
		path := pyjson.Str(p)
		i := strings.LastIndexByte(path, '/')
		if i < 0 || i == len(path)-1 {
			continue
		}
		name := path[i+1:]
		slots[name] = true
		display[pyjson.Str(d)] = append(display[pyjson.Str(d)], name)
	}
	return slots, display
}
