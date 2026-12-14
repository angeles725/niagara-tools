package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_unaudited_sources (#1218): the configured things that change the station with no audit record.
// A record is written only when a change reaches the slot map with a user, so a link into a property
// or an action, a schedule output, a Program, a schedule import and a user sync leave none. Read-only:
// one BQL per type, one link scan; a type that answers no rows is count 0, a read that fails is
// not_checked, never 0. No plan, no token, nothing journaled.

const (
	unsDefaultLimit = 50
	unsNote         = "These are places where the station changes without an audit record, not faults: for them 'no record' " +
		"does not mean 'no change'. The list says what is configured, not whether it acted."
	unsTypesUnconfirmed = "type not confirmed"
	unsLiveCheck        = "Read on a 4.15.6.20 station (#1218): the types exist (a type the station refuses is not_checked, never 0), the " +
		"user extension's slot is syncInEnabled (there is no syncIn), cleanupExpiredEvents is a slot of the schedules and their " +
		"events are the children of schedule/specialEvents, and a link into an action is told by the type registry. Not seen: a " +
		"ScheduleImportExt, a Program that ran, a BACnet writable export."
	unsBacnetFact = "an inbound BACnet write is audited as the user `BACnet`, one name for every BACnet client"
)

// unsGroup is one group read by BQL: the types asked (one query each), the slots selected after
// slotPath, the test of a row and the fact of a kept row.
type unsGroup struct {
	name  string
	types []string
	slots []string
	keep  func(row *pyjson.Object) bool
	fact  string
}

func isTrue(row *pyjson.Object, key string) bool {
	return strings.EqualFold(strings.TrimSpace(cellText(row, key)), "true")
}

var unsGroups = []unsGroup{
	{"user_sync_in", []string{"niagaraDriver:NiagaraUserDeviceExt"}, []string{"syncInEnabled"},
		func(r *pyjson.Object) bool { return isTrue(r, "syncInEnabled") },
		"Sync In is enabled: users received from the remote station are written with no user in the context"},
	{"schedule_imports", []string{"driver:ScheduleImportExt"}, nil, nil,
		"a schedule import writes the imported schedule with no user in the context"},
	{"schedules_cleanup", []string{"schedule:ControlSchedule"}, []string{"cleanupExpiredEvents"},
		func(r *pyjson.Object) bool { return isTrue(r, "cleanupExpiredEvents") },
		"cleanupExpiredEvents is true and the schedule has special events: an expired one is removed with no record"},
	{"programs", []string{"program:Program"}, nil, nil, "a Program changes components from its code with no user in the context"},
	{"bacnet_exports", []string{"bacnet:BacnetAnalogWritableDescriptor", "bacnet:BacnetBinaryWritableDescriptor",
		"bacnet:BacnetMultiStateWritableDescriptor"}, nil, nil, unsBacnetFact},
}

// UnauditedSources is n4_unaudited_sources.
func (t *Tools) UnauditedSources(args *pyjson.Object) (*pyjson.Object, error) {
	base := strArg(args, "base", RootOrd)
	slot, err := bql.BaseSlot(base)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	limit, scope := intArg(args, "limit", unsDefaultLimit), bql.StationSlot+slot
	groups, total := pyjson.NewObject(), 0
	for _, g := range unsGroups {
		res, err := t.unsGroup(scope, g, limit)
		if err != nil {
			return nil, err
		}
		groups.Set(g.name, res)
	}
	links, err := t.unsLinks(scope, limit)
	if err != nil {
		return nil, err
	}
	groups.Set("links_into_actions", links)
	groups.Set("null_context_inbound", obj("status", notChecked, "reason", unsTypesUnconfirmed,
		"types", strs([]string{"jsonToolkit inbound points", "Modbus slave points", "MQTT subscriber points"})))
	for _, k := range groups.Keys() {
		n, _ := lookup(lookup(groups, k).(*pyjson.Object), "count").(int)
		total += n
	}
	t.recordRead("n4_unaudited_sources", "base", args, total)
	return obj("base", base, "status", "ok", "limit", limit, "groups", groups, "note", unsNote, "live_check", unsLiveCheck), nil
}
