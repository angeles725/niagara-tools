package readtools_test

// n4_alarm_health database capacity (#1191): Services/AlarmService/alarmDbConfig/capacity (one
// slot load) and one select count(*) over alarm:, as db {records, capacity, fraction} and a
// warning from 90 % full; any value the station does not give is null with a note.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
)

const alarmDbOrd = "station:|slot:/Services/AlarmService/alarmDbConfig"

// dbServer is healthServer with an alarm database of records records and the config entries
// (nil: the station has no such component).
func dbServer(t *testing.T, records string, config *pyjson.Object) *readtoolstest.Server {
	t.Helper()
	s := healthServer(t)
	s.Station.OrdRoutes = append(s.Station.OrdRoutes, readtoolstest.OrdRoute{Needle: "select count(*)", Body: "count(toString)\n" + records + "\n"})
	s.Station.Trees = map[string]*pyjson.Object{alarmDbOrd: config}
	return s
}

// dbConfig is the load of a file alarm database configured for capacity records ("" omits the slot).
func dbConfig(capacity string) *pyjson.Object {
	entries := [][]any{{"", "h", "d1", "t", "alarm:FileAlarmDbConfig"}}
	if capacity != "" {
		entries = append(entries, []any{"capacity", "t", "baja:Integer", "v", capacity})
	}
	return nodes(entries...)
}

func TestAlarmHealthWarnsFromNinetyPercentOfTheAlarmDatabaseCapacity(t *testing.T) {
	out := callOK(t, dbServer(t, "450", dbConfig("500")), "n4_alarm_health")
	if got := pyjson.Repr(field(out, "db")); got != "{'records': 450, 'capacity': 500, 'fraction': 0.9, 'capacity_source': 'slot'}" {
		t.Errorf("db %s", got)
	}
	if w, _ := field(out, "warning").(string); !strings.Contains(w, "450 of 500") || !strings.Contains(w, "oldest") {
		t.Errorf("warning %v", field(out, "warning"))
	}
}

func TestAlarmHealthHasNoWarningBelowNinetyPercent(t *testing.T) {
	out := callOK(t, dbServer(t, "100", dbConfig("500")), "n4_alarm_health")
	if got := pyjson.Repr(field(out, "db")); got != "{'records': 100, 'capacity': 500, 'fraction': 0.2, 'capacity_source': 'slot'}" {
		t.Errorf("db %s", got)
	}
	if _, ok := out.Get("warning"); ok {
		t.Errorf("warning %v", field(out, "warning"))
	}
}

func TestAlarmHealthTakesTheDeclaredDefaultWhenTheLoadOmitsTheCapacity(t *testing.T) {
	out := callOK(t, dbServer(t, "460", dbConfig("")), "n4_alarm_health")
	got := field(out, "db").(*pyjson.Object)
	if field(got, "capacity") != 500 || !strings.Contains(field(got, "capacity_source").(string), "declared default") ||
		field(out, "warning") == nil {
		t.Errorf("db %s warning %v", pyjson.Repr(got), field(out, "warning"))
	}
}

func TestAlarmHealthDbIsNullWithANoteWhenTheCapacityCannotBeRead(t *testing.T) {
	other := nodes([]any{"", "h", "d1", "t", "alarm:MemoryAlarmDbConfig"})
	for name, config := range map[string]*pyjson.Object{"no component": nil, "omitted, not a file database": other} {
		out := callOK(t, dbServer(t, "450", config), "n4_alarm_health")
		if v, ok := out.Get("db"); !ok || v != nil {
			t.Errorf("%s: db %v", name, v)
		}
		if note, _ := field(out, "db_note").(string); !strings.Contains(note, "capacity") {
			t.Errorf("%s: db_note %q", name, note)
		}
		if _, ok := out.Get("warning"); ok || field(out, "counts") == nil {
			t.Errorf("%s: warning without a capacity, or the other items lost: %s", name, pyjson.Repr(out))
		}
	}
}

func TestAlarmHealthDbIsNullWithANoteWhenTheCountFails(t *testing.T) {
	s := dbServer(t, "450", dbConfig("500"))
	s.Station.OrdRoutes[2].Code = 500
	out := callOK(t, s, "n4_alarm_health")
	if v, ok := out.Get("db"); !ok || v != nil || !strings.Contains(field(out, "db_note").(string), "count") {
		t.Errorf("db %v note %v", v, field(out, "db_note"))
	}
	if got := pyjson.Repr(field(out, "chattering")); !strings.Contains(got, "Pump") {
		t.Errorf("the other items are still returned: %s", got)
	}
}
