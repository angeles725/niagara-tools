package readtools_test

// n4_list_alarm_classes audit=true reads the delivery state of a Station recipient from the
// alarms extension of the NiagaraStation it names (#1212), through the in-memory station.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
)

const (
	stationsHead   = "Slot Path,Name,Enabled,Status,Worker State,Last Send,Last Send Failure,Cause\n"
	stationsNeedle = "from niagaraDriver:NiagaraStation"
	stationsOrd    = "station:|slot:/|bql:select slotPath, name, enabled, status, alarms.workerState, " +
		"alarms.lastSendTime.encodeToString, alarms.lastSendFailureTime.encodeToString, alarms.lastSendFailureCause " +
		"from niagaraDriver:NiagaraStation|view:file:ITableToCsv"
	sendOK    = "2026-11-30T10:00:00.000-06:00"
	sendFail  = "2026-11-30T11:30:00.000-06:00"
	epochTime = "1969-12-31T18:00:00.000-06:00"
)

// deliveryServer is classesServer plus a Station recipient Sup naming remote and a station list
// of stationRows (the CSV rows after the header).
func deliveryServer(t *testing.T, remote, stationRows string) *readtoolstest.Server {
	t.Helper()
	s := classesServer(t)
	s.Station.OrdRoutes[1].Body += "slot:/Services/AlarmService/Sup,alarm:StationRecipient\n"
	s.Station.OrdRoutes = append(s.Station.OrdRoutes, readtoolstest.OrdRoute{Needle: stationsNeedle, Body: stationsHead + stationRows})
	s.Station.Trees["station:|slot:"+servicePath+"/Sup"] = nodes([]any{"", "h", "r9"},
		[]any{"remoteStation", "v", remote}, []any{"transitions", "v", "7"})
	return s
}

func supEntry(t *testing.T, out *pyjson.Object) *pyjson.Object {
	t.Helper()
	for _, r := range field(out, "recipients").([]any) {
		if e := r.(*pyjson.Object); field(e, "path") == servicePath+"/Sup" {
			return e
		}
	}
	t.Fatalf("no Sup recipient: %s", pyjson.Repr(field(out, "recipients")))
	return nil
}

func station(name, enabled, status, worker, send, fail, cause string) string {
	return "slot:/Drivers/NiagaraNetwork/" + name + "," + name + "," + enabled + "," + status + "," + worker + "," + send + "," + fail + "," + cause + "\n"
}

func TestAuditReadsTheDeliveryStateOfAStationRecipient(t *testing.T) {
	s := deliveryServer(t, "Supervisor", station("Supervisor", "true", "{ok}", "running", sendOK, epochTime, ""))
	e := supEntry(t, callOK(t, s, "n4_list_alarm_classes", "audit", true))
	if got := sentWithoutAccounts(s); len(got) != 3 || got[2] != stationsOrd { // the two selects, one station select
		t.Errorf("ORDs sent %q", got)
	}
	want := "{'station_exists': True, 'station': 'Supervisor', 'enabled': True, 'status': '{ok}', " +
		"'last_send': '" + sendOK + "', 'last_send_failure': None, 'last_send_failure_cause': None, 'worker_state': 'running'}"
	if got := pyjson.Repr(field(e, "delivery")); got != want {
		t.Errorf("delivery\n got %s\nwant %s", got, want)
	}
	if got := pyjson.Repr(field(e, "problems")); got != "[]" {
		t.Errorf("a healthy pair has problems %s", got)
	}
	if got := pyjson.Repr(field(e, "settings")); got != "{'remoteStation': 'Supervisor', 'transitions': '7'}" {
		t.Errorf("settings %s", got)
	}
}

func TestAuditNamesAStationRecipientWhoseStationDoesNotExist(t *testing.T) {
	s := deliveryServer(t, "Supervisr", station("Supervisor", "true", "{ok}", "running", sendOK, epochTime, ""))
	e := supEntry(t, callOK(t, s, "n4_list_alarm_classes", "audit", true))
	if got := pyjson.Repr(field(e, "problems")); !strings.Contains(got, "station_not_found: remoteStation \"Supervisr\" names no NiagaraStation") {
		t.Errorf("problems %s", got)
	}
	if got := pyjson.Repr(field(e, "delivery")); got != "{'station_exists': False, 'station': 'Supervisr', 'enabled': None, "+
		"'status': None, 'last_send': None, 'last_send_failure': None, 'last_send_failure_cause': None, 'worker_state': None}" {
		t.Errorf("delivery %s", got)
	}
}

func TestAuditNamesADisabledStationAndAStationInFault(t *testing.T) {
	rows := station("Off", "false", "{disabled}", "idle", sendOK, epochTime, "") + station("Bad", "true", "{fault}", "idle", sendOK, epochTime, "")
	for remote, want := range map[string]string{"Off": "station_disabled", "Bad": "station_fault"} {
		e := supEntry(t, callOK(t, deliveryServer(t, remote, rows), "n4_list_alarm_classes", "audit", true))
		problems := pyjson.Repr(field(e, "problems"))
		if !strings.Contains(problems, want+": ") {
			t.Errorf("%s: problems %s", remote, problems)
		}
		other := map[string]string{"station_disabled": "station_fault", "station_fault": "station_disabled"}[want]
		if strings.Contains(problems, other) {
			t.Errorf("%s: %s also reported: %s", remote, other, problems)
		}
	}
}

func TestAuditNamesASendThatFailsAfterTheLastSuccess(t *testing.T) {
	s := deliveryServer(t, "Supervisor", station("Supervisor", "true", "{ok}", "running", sendOK, sendFail, "Connection refused: no route"))
	out := callOK(t, s, "n4_list_alarm_classes", "audit", true)
	e := supEntry(t, out)
	if got := pyjson.Repr(field(e, "problems")); got != "['send_failing: the last send failed at "+sendFail+", after the last send at "+
		sendOK+": Connection refused: no route']" {
		t.Errorf("problems %s", got)
	}
	if got := pyjson.Repr(field(e, "delivery")); !strings.Contains(got, "'last_send_failure_cause': 'Connection refused: no route'") {
		t.Errorf("delivery %s", got)
	}
	if got := pyjson.Repr(field(out, "audit_counts")); !strings.Contains(got, "'recipients_with_problems': 2") {
		t.Errorf("counts %s", got) // Mail has no address; Sup is the second
	}
	// a failure older than the last send is not a failing send
	old := deliveryServer(t, "Supervisor", station("Supervisor", "true", "{ok}", "running", sendFail, sendOK, "old"))
	if got := pyjson.Repr(field(supEntry(t, callOK(t, old, "n4_list_alarm_classes", "audit", true)), "problems")); got != "[]" {
		t.Errorf("an old failure: %s", got)
	}
}

func TestAuditLeavesDeliveryNullAndNotCleanWhenTheStationsCannotBeRead(t *testing.T) {
	s := deliveryServer(t, "Supervisor", "")
	s.Station.OrdRoutes[len(s.Station.OrdRoutes)-1].Code = 400
	out := callOK(t, s, "n4_list_alarm_classes", "audit", true)
	e := supEntry(t, out)
	if v, ok := e.Get("delivery"); !ok || v != nil {
		t.Errorf("delivery %v", v)
	}
	if got := pyjson.Str(field(e, "delivery_note")); !strings.Contains(got, "NiagaraStation") || !strings.Contains(got, "not read") {
		t.Errorf("note %q", got)
	}
	if got := pyjson.Repr(field(e, "problems")); !strings.Contains(got, "delivery_unread: ") {
		t.Errorf("problems %s", got)
	}
}

func TestAuditAsksForTheStationsOnlyWhenAStationRecipientExists(t *testing.T) {
	plain := classesServer(t)
	callOK(t, plain, "n4_list_alarm_classes", "audit", true)
	if got := sentWithoutAccounts(plain); len(got) != 2 {
		t.Errorf("no Station recipient: %q", got)
	}
	s := deliveryServer(t, "Supervisor", station("Supervisor", "true", "{ok}", "running", sendOK, epochTime, ""))
	e := supEntry(t, callOK(t, s, "n4_list_alarm_classes"))
	if _, has := e.Get("delivery"); has || len(sentWithoutAccounts(s)) != 2 {
		t.Errorf("audit off: delivery %v, ORDs %q", field(e, "delivery"), sent(s))
	}
	if got := s.Station.Requests; got == 0 {
		t.Errorf("no tree loads")
	}
}

func TestAuditNoDeliveryForAStationRecipientWithoutARemoteStation(t *testing.T) {
	s := deliveryServer(t, "", station("Supervisor", "true", "{ok}", "running", sendOK, epochTime, ""))
	e := supEntry(t, callOK(t, s, "n4_list_alarm_classes", "audit", true))
	if v, ok := e.Get("delivery"); !ok || v != nil {
		t.Errorf("delivery %v", v)
	}
	if got := pyjson.Repr(field(e, "problems")); !strings.Contains(got, "remoteStation is empty") || strings.Contains(got, "station_not_found") {
		t.Errorf("problems %s", got)
	}
}

// sentWithoutAccounts is the ORDs sent but for the outgoing account select of the email recipients (#1214).
func sentWithoutAccounts(s *readtoolstest.Server) (out []string) {
	for _, ord := range sent(s) {
		if !strings.Contains(ord, "OutgoingAccount") {
			out = append(out, ord)
		}
	}
	return out
}
