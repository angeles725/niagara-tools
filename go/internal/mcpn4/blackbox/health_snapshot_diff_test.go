package blackbox

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

func TestHealthDiffSaysTheStationRestartedBetweenTwoSnapshots(t *testing.T) {
	t.Parallel()
	r, sv := hsRig(t)
	hsSnap(r, "a", nil)
	hsUptime(sv, 40)
	hsSnap(r, "b", nil)
	out := r.Srv.OK("n4_health_diff", Args{"before": "a", "after": "b"})
	note, _ := out["restart_note"].(string)
	if out["station_restarted"] != true || !strings.Contains(note, "cumulative") {
		t.Errorf("restart = %v / %q", out["station_restarted"], note)
	}
	if before := out["before"].(map[string]any); before["uptime_s"] != 1000.0 || out["after"].(map[string]any)["uptime_s"] != 40.0 {
		t.Errorf("sides = %v", out)
	}
}

func TestHealthDiffDoesNotGuessARestartWithoutTwoUptimes(t *testing.T) {
	t.Parallel()
	r, sv := hsRig(t)
	hsSnap(r, "a", nil)
	shxServeSpy(sv, "sysInfo", boxstation.SpyPage{Body: []byte("<html><body>nothing</body></html>")})
	hsSnap(r, "b", nil)
	out := r.Srv.OK("n4_health_diff", Args{"before": "a", "after": "b"})
	if _, null := out["station_restarted"]; !null || out["station_restarted"] != nil ||
		!strings.Contains(out["restart_note"].(string), "uptime") {
		t.Errorf("restart = %v / %v", out["station_restarted"], out["restart_note"])
	}
}

func TestHealthDiffListsAValueReadOnOneSideAsNotReadNeverAsZero(t *testing.T) {
	t.Parallel()
	r, sv := hsRig(t)
	hsSnap(r, "a", nil)
	shxServeSpy(sv, pfJmxPath, boxstation.SpyPage{Body: []byte(strings.Replace(string(pfJmxPage("2097152")),
		"<tr><td>peak thread count</td>", "<tr><td>current thread count</td><td>77</td></tr><tr><td>peak thread count</td>", 1))})
	hsSnap(r, "b", nil)
	out := r.Srv.OK("n4_health_diff", Args{"before": "a", "after": "b"})
	if got := hsChanged(t, out); len(got) != 0 {
		t.Errorf("changed = %v", got)
	}
	want := []any{map[string]any{"key": "platform.threads.current", "read_in": "after", "value": 77.0}}
	if got := out["not_read"]; asJSONText(t, got) != asJSONText(t, want) {
		t.Errorf("not_read = %v", got)
	}
}

func TestHealthDiffRefusesAMissingOrForeignSnapshot(t *testing.T) {
	t.Parallel()
	r, _ := hsRig(t)
	hsSnap(r, "a", nil)
	r.Srv.OK("n4_behavior_snapshot", Args{"name": "beh"})
	if text := r.Srv.Err("n4_health_diff", Args{"before": "a", "after": "none"}); !strings.Contains(text, "take it first with n4_health_snapshot") {
		t.Errorf("missing: %s", text)
	}
	if text := r.Srv.Err("n4_health_diff", Args{"before": "a", "after": "beh"}); !strings.Contains(text, "not a mcp-n4.health-snapshot/v1 file") {
		t.Errorf("foreign: %s", text)
	}
	if text := r.Srv.Err("n4_behavior_diff", Args{"before": "beh", "after": "a"}); !strings.Contains(text, "not a mcp-n4.behavior-snapshot/v1 file") {
		t.Errorf("behaviour diff on a health file: %s", text)
	}
}
