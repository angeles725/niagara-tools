package schedule

import "github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"

// FirstSevenDaysBefore is the first week-of-month value a 4.14 station does not have: 13, "7 Days
// Before Last 7" (Weeks[13]); 14 and 15 follow it. A 4.15 station's rule accepts up to 15
// (BWeekOfMonthSchedule.getMax()), a 4.14.0.162 station's up to 12.
const FirstSevenDaysBefore = 13

// WeekOrdinals are the week-of-month ordinals a rule as given names: the week of a week_and_day
// rule, the weeks of a custom one. A name that is no week is left out (the rule's own fault
// names it); "*" is ordinal 0.
func WeekOrdinals(kind string, rule *pyjson.Object) []int {
	var names []any
	switch kind {
	case "week_and_day":
		names = []any{field(rule, "week")}
	case "custom":
		names, _ = field(rule, "weeks").([]any)
	}
	var out []int
	for _, n := range names {
		if name, ok := n.(string); ok {
			if i := enumOrdinal(Weeks, name); i >= 0 {
				out = append(out, i)
			}
		}
	}
	return out
}

// WeekName is the name of week-of-month ordinal n.
func WeekName(n int) string {
	name, _ := enumName(Weeks, n).(string)
	return name
}
