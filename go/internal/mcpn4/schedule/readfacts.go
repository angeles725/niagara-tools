package schedule

import (
	"strconv"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// WeekOfMonthType is the type of the week-of-month rule set of a WeekAndDay or Custom rule.
const WeekOfMonthType = "schedule:WeekOfMonthSchedule"

// SlotFinder is the station's declaration of a property slot ({st, n, f?, x?, v}): the slot name
// of typeSpec or its nearest supertype that declares it, nil when none does (plan.DeclaredSlot).
type SlotFinder func(typeSpec, name string) (*pyjson.Object, error)

// Imported is whether the schedule has a child named ext (an import extension: another station
// owns it) and that child's type. It is the test the stock editor uses to open a schedule
// read-only (BScheduleSnapshotHandler: source.get("ext") != null), shared by every tool that
// reads or writes a schedule.
func Imported(nodes *pyjson.Object) (bool, any) {
	n := box.Node(nodes, "ext")
	if n == nil {
		return false, nil
	}
	if typ, _ := field(n, "t").(string); typ != "" {
		return true, typ
	}
	return true, nil
}

// CleanupExpired is the cleanupExpiredEvents slot of the schedule (the station deletes an
// expired one-time event right after a write when it is true); an error when neither the
// station nor its type registry gives it (a trigger schedule has none).
func CleanupExpired(nodes *pyjson.Object, def Defaults) (bool, error) {
	v, err := (&tree{nodes: nodes, def: def}).simple("", "cleanupExpiredEvents")
	return v == "true", err
}

// WeekOfMonthMax is the highest value the station's week-of-month rule accepts, read from the
// facets (x) of the `set` slot of schedule:WeekOfMonthSchedule in its type registry (12 on
// 4.14.0.162, 15 on 4.15.6.20); nil with the reason when the registry does not give it.
func WeekOfMonthMax(find SlotFinder) (any, string) {
	slot, err := find(WeekOfMonthType, "set")
	if err != nil {
		return nil, "week_of_month_max: the station's type registry could not be read (" + err.Error() + ")"
	}
	text, _ := field(slot, "x").(string)
	max, found := 0, false
	for _, m := range rangeOrdinal.FindAllStringSubmatch(text, -1) {
		if n, err := strconv.Atoi(m[1]); err == nil && (!found || n > max) {
			max, found = n, true
		}
	}
	if !found {
		return nil, "week_of_month_max: the station's type registry gives no range for " + WeekOfMonthType +
			" set, so the highest week-of-month value it accepts is not known"
	}
	return max, ""
}

// Facts are the facts of a read that decide whether an edit is safe, as the keys n4_read_schedule
// adds to its reply (cleanup_expired_events, imported, week_of_month_max, editor_readonly) and
// the note of each value the tool cannot read: null with a note, never a guess. last_modified is
// part of the decoded model already.
func Facts(nodes *pyjson.Object, def Defaults, find SlotFinder) (*pyjson.Object, []any) {
	var notes []any
	out := pyjson.NewObject()
	cleanup, err := CleanupExpired(nodes, def)
	if err != nil {
		notes = append(notes, "cleanup_expired_events: "+err.Error())
		out.Set("cleanup_expired_events", nil)
	} else {
		out.Set("cleanup_expired_events", cleanup)
	}
	imported, extType := Imported(nodes)
	out.Set("imported", obj("value", imported, "ext_type", extType))
	max, why := WeekOfMonthMax(find)
	if why != "" {
		notes = append(notes, why)
	}
	out.Set("week_of_month_max", max)
	// The editor opens a schedule read-only when its parent slot is read-only, when the user has
	// no operator write on it, or when it has an ext child. Only the third is in the load.
	var readonly any
	if imported {
		readonly = true
	} else {
		notes = append(notes, "editor_readonly: the parent slot's flags and this account's operator write permission "+
			"on the schedule are not in the load, so only the ext child is known (false); the value is null, not false")
	}
	out.Set("editor_readonly", obj("value", readonly, "reasons", obj("parent_slot_readonly", nil,
		"no_operator_write", nil, "has_ext_child", imported)))
	return out, notes
}
