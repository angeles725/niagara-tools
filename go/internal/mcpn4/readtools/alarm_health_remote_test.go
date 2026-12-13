package readtools_test

// n4_alarm_health remote=true (#1217): for each NiagaraStation a Station recipient names, how many alarm
// records of the classes routed to it still wait to be replayed (lastUpdate later than the station's
// lastSendTime mark), the oldest of them, and how many more appends the alarm database can take
// before the trim reaches it. Read-only; a figure the station does not give is null or not_checked.

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
)

const (
	oldestPending = "2026-11-30T10:05:00.000-06:00"
	remoteCap     = "500"
	remoteTotal   = "450"
	remoteOlder   = 40 // records older than the oldest pending one: 500 - 450 + 40 = 90 appends before the trim
)

// markMs is the epoch milliseconds of a BAbsTime text.
func markMs(t *testing.T, text string) int64 {
	t.Helper()
	at, err := time.Parse("2006-01-02T15:04:05.999999999Z07:00", text)
	if err != nil {
		t.Fatal(err)
	}
	return at.UnixMilli()
}

// remoteServer is healthServer with the alarm classes and recipients of classesServer, a Station
// recipient Sup (routed from defaultAlarmClass) that names remote, the stations answered by
// stationRows, an alarm database of remoteTotal records and capacity remoteCap. pending is the count of
// records after the mark.
func remoteServer(t *testing.T, remote, stationRows string, pending int) *readtoolstest.Server {
	t.Helper()
	s := healthServer(t)
	classes := classesServer(t)
	routes := []readtoolstest.OrdRoute{
		{Needle: "select count(*) where (alarmClass", Body: fmt.Sprintf("count(toString)\n%d\n", pending)},
		{Needle: "select count(*) where timestamp.millis <", Body: fmt.Sprintf("count(toString)\n%d\n", remoteOlder)},
		{Needle: "select timestamp.encodeToString where", Body: "Encode To String\n" + oldestPending + "\n2026-11-30T10:06:00.000-06:00\n"},
	}
	routes = append(routes, s.Station.OrdRoutes...) // the window and the open reads
	routes = append(routes, classes.Station.OrdRoutes...)
	routes[len(routes)-1].Body += "slot:/Services/AlarmService/Sup,alarm:StationRecipient\n" // the recipients select
	routes = append(routes, readtoolstest.OrdRoute{Needle: stationsNeedle, Body: stationsHead + stationRows},
		readtoolstest.OrdRoute{Needle: "select count(*)", Body: "count(toString)\n" + remoteTotal + "\n"})
	s.Station.OrdRoutes = routes
	sup := append([][]any{{"", "h", "r9"}, {"remoteStation", "v", remote}}, routeLink("Link", "h:c1", "alarm", "routeAlarm")...)
	s.Station.Trees = classes.Station.Trees
	s.Station.Trees["station:|slot:"+servicePath+"/Sup"] = nodes(sup...)
	s.Station.Trees[alarmDbOrd] = dbConfig(remoteCap)
	return s
}

func remoteStation(t *testing.T, out *pyjson.Object, name string) *pyjson.Object {
	t.Helper()
	remote, _ := field(out, "remote").(*pyjson.Object)
	if remote == nil {
		t.Fatalf("remote = %v", field(out, "remote"))
	}
	for _, e := range field(remote, "stations").([]any) {
		if o := e.(*pyjson.Object); field(o, "station") == name {
			return o
		}
	}
	t.Fatalf("no station %s in %s", name, pyjson.Repr(field(remote, "stations")))
	return nil
}

func TestAlarmHealthRemoteCountsTheAlarmsAStationStillWaitsFor(t *testing.T) {
	s := remoteServer(t, "Supervisor", station("Supervisor", "true", "{ok}", "running", sendOK, epochTime, ""), 3)
	out := callOK(t, s, "n4_alarm_health", "remote", true)
	e := remoteStation(t, out, "Supervisor")
	want := "{'count': 3, 'oldest_alarm_time': '" + oldestPending + "', 'records_before_trim': 90}"
	if got := pyjson.Repr(field(e, "pending_replay")); got != want {
		t.Errorf("pending_replay\n got %s\nwant %s", got, want)
	}
	if got := pyjson.Repr(field(e, "classes")); got != "['defaultAlarmClass']" {
		t.Errorf("classes %s", got)
	}
	if field(e, "last_send") != sendOK || pyjson.Repr(field(e, "recipients")) != "['"+servicePath+"/Sup']" {
		t.Errorf("entry %s", pyjson.Repr(e))
	}
	var asked []string
	for _, ord := range sent(s) {
		if strings.Contains(ord, "lastUpdate") || strings.Contains(ord, "timestamp.millis <") {
			asked = append(asked, ord)
		}
	}
	pending := fmt.Sprintf("alarm:|bql:select count(*) where (alarmClass = 'defaultAlarmClass') and lastUpdate.millis > %d|view:file:ITableToCsv", markMs(t, sendOK))
	oldest := fmt.Sprintf("alarm:|bql:select timestamp.encodeToString where (alarmClass = 'defaultAlarmClass') and lastUpdate.millis > %d order by timestamp asc|view:file:ITableToCsv", markMs(t, sendOK))
	older := fmt.Sprintf("alarm:|bql:select count(*) where timestamp.millis < %d|view:file:ITableToCsv", markMs(t, oldestPending))
	if strings.Join(asked, "\n") != strings.Join([]string{pending, oldest, older}, "\n") {
		t.Errorf("the replay reads\n%s\nwant\n%s", strings.Join(asked, "\n"), strings.Join([]string{pending, oldest, older}, "\n"))
	}
	note, _ := field(field(out, "remote").(*pyjson.Object), "note").(string)
	if !strings.Contains(note, "never sent cannot be detected") {
		t.Errorf("note %q", note)
	}
}

func TestAlarmHealthRemoteSaysZeroWhenNothingWaits(t *testing.T) {
	s := remoteServer(t, "Supervisor", station("Supervisor", "true", "{ok}", "running", sendOK, epochTime, ""), 0)
	e := remoteStation(t, callOK(t, s, "n4_alarm_health", "remote", true), "Supervisor")
	if got := pyjson.Repr(field(e, "pending_replay")); got != "{'count': 0, 'oldest_alarm_time': None, 'records_before_trim': None}" {
		t.Errorf("pending_replay %s", got)
	}
	for _, ord := range sent(s) {
		if strings.Contains(ord, "order by timestamp asc") || strings.Contains(ord, "timestamp.millis <") {
			t.Errorf("nothing waits, yet %s was read", ord)
		}
	}
}

func TestAlarmHealthRemoteReportsAStationNeverSentToAsNeverSentNotZero(t *testing.T) {
	s := remoteServer(t, "Supervisor", station("Supervisor", "true", "{ok}", "running", epochTime, epochTime, ""), 7)
	e := remoteStation(t, callOK(t, s, "n4_alarm_health", "remote", true), "Supervisor")
	if field(e, "pending_replay") != "never_sent" || field(e, "last_send") != nil {
		t.Errorf("pending_replay %v, last_send %v", field(e, "pending_replay"), field(e, "last_send"))
	}
	for _, ord := range sent(s) {
		if strings.Contains(ord, "lastUpdate") {
			t.Errorf("a station never sent to was counted: %s", ord)
		}
	}
}

func TestAlarmHealthRemoteFailedCountIsNullWithANote(t *testing.T) {
	s := remoteServer(t, "Supervisor", station("Supervisor", "true", "{ok}", "running", sendOK, epochTime, ""), 3)
	s.Station.OrdRoutes[0].Code = 500
	e := remoteStation(t, callOK(t, s, "n4_alarm_health", "remote", true), "Supervisor")
	if v, ok := e.Get("pending_replay"); !ok || v != nil {
		t.Errorf("pending_replay %v", v)
	}
	if note, _ := field(e, "pending_replay_note").(string); !strings.Contains(note, "count") {
		t.Errorf("pending_replay_note %q", note)
	}
}

func TestAlarmHealthRemoteWithoutACapacityKeepsTheCountAndMarksTheHeadRoomNotChecked(t *testing.T) {
	s := remoteServer(t, "Supervisor", station("Supervisor", "true", "{ok}", "running", sendOK, epochTime, ""), 3)
	s.Station.Trees[alarmDbOrd] = nil
	got := field(remoteStation(t, callOK(t, s, "n4_alarm_health", "remote", true), "Supervisor"), "pending_replay").(*pyjson.Object)
	if field(got, "count") != 3 || field(got, "records_before_trim") != "not_checked" ||
		!strings.Contains(pyjson.Str(field(got, "records_before_trim_note")), "capacity") {
		t.Errorf("pending_replay %s", pyjson.Repr(got))
	}
}

func TestAlarmHealthRemoteIsNotCheckedWhereTheStationJoinIsMissing(t *testing.T) {
	for name, tc := range map[string]struct{ remote, rows, want string }{
		"no such station": {"Nowhere", station("Supervisor", "true", "{ok}", "running", sendOK, epochTime, ""), "names no NiagaraStation"},
		"no remote name":  {"", station("Supervisor", "true", "{ok}", "running", sendOK, epochTime, ""), "remoteStation is empty"},
	} {
		s := remoteServer(t, tc.remote, tc.rows, 3)
		out := callOK(t, s, "n4_alarm_health", "remote", true)
		remote := field(out, "remote").(*pyjson.Object)
		stations := field(remote, "stations").([]any)
		if len(stations) != 1 {
			t.Errorf("%s: stations %s", name, pyjson.Repr(stations))
			continue
		}
		e := stations[0].(*pyjson.Object)
		if field(e, "pending_replay") != "not_checked" || !strings.Contains(pyjson.Str(field(e, "pending_replay_note")), tc.want) {
			t.Errorf("%s: %s", name, pyjson.Repr(e))
		}
	}
	s := remoteServer(t, "Supervisor", "", 3)
	s.Station.OrdRoutes[len(s.Station.OrdRoutes)-2].Code = 400 // the station list fails
	e := remoteStation(t, callOK(t, s, "n4_alarm_health", "remote", true), "Supervisor")
	if field(e, "pending_replay") != "not_checked" || !strings.Contains(pyjson.Str(field(e, "pending_replay_note")), "not read") {
		t.Errorf("stations unread: %s", pyjson.Repr(e))
	}
}
