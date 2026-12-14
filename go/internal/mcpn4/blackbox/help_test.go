package blackbox

// n4_help over the real binary: tools/list sends short forms, n4_help the full text.

import (
	"strings"
	"testing"
)

func TestNHelpServesTheFullTextWhileToolsListIsShort(t *testing.T) {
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
	srv := Start(t, Options{})
	got := srv.Err("n4_help", Args{"tool": "station_health"})
	if !strings.Contains(got, "unknown tool: station_health") || !strings.Contains(got, "n4_station_health") {
		t.Errorf("error = %q", got)
	}
	if srv.CallError("n4_help", Args{}) == 0 {
		t.Errorf("n4_help without a tool was accepted")
	}
}
