package writeops

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/schedule"
)

// exportNote is what a write that uses week-of-month 13 to 15 says about an export: a schedule
// holding one of them exported to a station older than 4.15.5 throws (ScheduleUtil
// checkRemoteMustSupportSevenDaysBeforeEventValues).
const exportNote = "this schedule uses week-of-month values 13 to 15 ('7 Days Before Last 7 / 14 / 21'): " +
	"not exportable to a station older than 4.15.5"

// weekRange checks the week-of-month values of the special events and dates the call adds against
// the highest value the station's own rule accepts (week_of_month_max, read from its type
// registry; no version is compared). A value above it is a fault naming the value and the
// maximum. It returns the notes of a write that uses 13 to 15: the export note, or, when the
// station's range is not known and so nothing could be refused, that the values were not checked.
func weekRange(s *scheduleState, args *pyjson.Object, f *schedule.Faults) []string {
	type use struct {
		where string
		week  int
	}
	var uses []use
	for _, arg := range []string{"add_special_event", "add_date"} {
		list, _ := get(args, arg).([]any)
		for i, item := range list {
			o, ok := item.(*pyjson.Object)
			if !ok {
				continue
			}
			rule, _ := get(o, "rule").(*pyjson.Object)
			kind, _ := get(o, "kind").(string)
			key := map[string]string{"week_and_day": "week", "custom": "weeks"}[kind]
			for _, w := range schedule.WeekOrdinals(kind, rule) {
				if w >= schedule.FirstSevenDaysBefore {
					uses = append(uses, use{fmt.Sprintf("%s[%d].rule.%s", arg, i, key), w})
				}
			}
		}
	}
	if len(uses) == 0 {
		return nil
	}
	var max any
	if tl, ok := s.c.(plan.TypeLoader); ok {
		max, _ = schedule.WeekOfMonthMax(func(typeSpec, name string) (*pyjson.Object, error) {
			return plan.DeclaredSlot(tl, typeSpec, name)
		})
	}
	limit, known := max.(int)
	if !known {
		return []string{"week-of-month values 13 to 15 were not checked against this station's range (its type " +
			"registry does not give one); " + exportNote}
	}
	refused := false
	for _, u := range uses {
		if u.week > limit {
			refused = true
			*f = append(*f, fmt.Sprintf("%s: week-of-month value %d (%s) is above this station's maximum %d; values 13 to 15 "+
				"('7 Days Before Last 7 / 14 / 21') exist on 4.15 only", u.where, u.week, schedule.WeekName(u.week), limit))
		}
	}
	if refused {
		return nil
	}
	return []string{exportNote}
}
