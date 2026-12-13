package readtools_test

// n4_alarm_health without remote=true, and remote=true on a station with no Station recipient: nothing
// more is read (#1217).

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
)

func TestAlarmHealthRemoteWithoutRemoteReadsNothingMore(t *testing.T) {
	s := remoteServer(t, "Supervisor", station("Supervisor", "true", "{ok}", "running", sendOK, epochTime, ""), 3)
	out := callOK(t, s, "n4_alarm_health")
	if _, has := out.Get("remote"); has {
		t.Errorf("remote without the argument: %s", pyjson.Repr(field(out, "remote")))
	}
	if got := sent(s); len(got) != 3 {
		t.Errorf("ORDs sent %q, want the window, the open records and the count", got)
	}
}

func TestAlarmHealthRemoteWithoutAStationRecipientHasNoStationsAndNoReplayRead(t *testing.T) {
	s := healthServer(t)
	classes := classesServer(t)
	s.Station.OrdRoutes = append(append([]readtoolstest.OrdRoute{}, classes.Station.OrdRoutes...), s.Station.OrdRoutes...)
	s.Station.Trees = classes.Station.Trees
	out := callOK(t, s, "n4_alarm_health", "remote", true)
	remote := field(out, "remote").(*pyjson.Object)
	if got := pyjson.Repr(field(remote, "stations")); got != "[]" {
		t.Errorf("stations %s", got)
	}
	for _, ord := range sent(s) {
		if strings.Contains(ord, "lastUpdate") || strings.Contains(ord, "NiagaraStation") {
			t.Errorf("no Station recipient, yet %s was read", ord)
		}
	}
}
