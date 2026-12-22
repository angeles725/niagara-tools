package blackbox

// n4_help over the real binary: tools/list sends short forms, n4_help the full text.

import (
	"strings"
	"testing"
)

func TestNHelpServesTheFullTextWhileToolsListIsShort(t *testing.T) {
	t.Parallel()
	srv := Start(t, Options{})
	listed, _ := listedTools(srv)["n4_station_health"]["description"].(string)
	if len(listed) == 0 || len(listed) > 200 {
		t.Errorf("listed n4_station_health description is %d bytes", len(listed))
	}
	out := srv.OK("n4_help", Args{"tool": "n4_station_health"})
	full, _ := out["description"].(string)
	if len(full) < 10000 || !strings.Contains(full, "Two counts sit side by side in a resource") {
		t.Errorf("n4_help description is %d bytes", len(full))
	}
	if schema, _ := out["inputSchema"].(map[string]any); schema["type"] != "object" {
		t.Errorf("inputSchema = %v", out["inputSchema"])
	}
}

func TestNHelpUnknownToolListsCloseNames(t *testing.T) {
	t.Parallel()
	srv := Start(t, Options{})
	got := srv.Err("n4_help", Args{"tool": "station_health"})
	if !strings.Contains(got, "unknown tool: station_health") || !strings.Contains(got, "n4_station_health") {
		t.Errorf("error = %q", got)
	}
}

func TestToolsFlagOverTheRealBinary(t *testing.T) {
	t.Parallel()
	srv := Start(t, Options{Extra: []string{"--tools", "alarms"}})
	listed := listedTools(srv)
	for _, want := range []string{"n4_connect", "n4_help", "n4_read_alarms"} {
		if listed[want] == nil {
			t.Errorf("--tools alarms does not list %s", want)
		}
	}
	if listed["n4_station_health"] != nil || len(listed) > 12 {
		t.Errorf("--tools alarms lists %d tools including n4_station_health", len(listed))
	}
	if got := srv.CallError("n4_station_health", Args{}); got == 0 {
		t.Errorf("a tool outside the profiles was callable")
	}
	help := srv.OK("n4_help", Args{})
	if profiles, _ := help["profiles"].([]any); len(profiles) != 9 {
		t.Errorf("n4_help without a tool lists %d profiles: %v", len(profiles), help["profiles"])
	}
}

func TestUnknownProfileIsAStartupErrorWithExit2(t *testing.T) {
	t.Parallel()
	_, err := StartErr(t, Options{Extra: []string{"--tools", "core,bogus"}})
	se, ok := err.(*StartupError)
	if !ok || se.Code != 2 || !strings.Contains(se.Stderr, "unknown profile 'bogus'") || !strings.Contains(se.Stderr, "known: all, core") {
		t.Errorf("err = %#v", err)
	}
}
