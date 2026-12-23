package blackbox

// n4_hvac_faults, rule simultaneous_heat_cool (#1229): the periods both the heating and the cooling signal were
// above min_open_pct for at least min_minutes. Read-only, every threshold an argument, a history that cannot be read
// makes the rule not_checked, an event still open at the end of the window is cut there.

import (
	"strings"
	"testing"
)

// simHist: heating open from minute 0; cooling open 10..30 (20 minutes of overlap), at 20% and 40%.
func simHist() map[string][]string {
	return map[string][]string{
		"Heat": {"0:50.0"},
		"Cool": {"0:0.0", "10:40.0", "30:0.0"},
		"Fan":  {"0:true"},
	}
}

func simSpec(minutes float64) Args {
	return Args{"heating_history": "Heat", "cooling_history": "Cool", "min_open_pct": 5, "min_minutes": minutes}
}

func TestHvacSimultaneousHeatCoolFindsA20MinuteOverlap(t *testing.T) {
	t.Parallel()
	r, sv := hvRig(t, simHist())
	out := hvCall(r, "simultaneous_heat_cool", simSpec(15))
	want := `{"count":1,"items":[{"fact":"simultaneous_heat_cool","mean_cooling":40,"mean_heating":50,` +
		`"period":{"end":"2026-11-16T10:30:00-06:00","minutes":20,"open":false,"start":"2026-11-16T10:10:00-06:00"}}],"more":0}`
	if got := hvJSON(t, hvSection(t, out, "simultaneous_heat_cool")); got != want {
		t.Errorf("section\n got %s\nwant %s", got, want)
	}
	if got := hvSummary(out, "simultaneous_heat_cool"); got != "1 finding(s)" {
		t.Errorf("summary %q", got)
	}
	if n := len(ordRequests(sv)); n != 2 || out["requests"] != float64(2) {
		t.Errorf("%d station reads, requests %v: each history is read once", n, out["requests"])
	}
}

func TestHvacSimultaneousHeatCoolIgnoresAnOverlapShorterThanMinMinutes(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, map[string][]string{"Heat": {"0:50.0"}, "Cool": {"0:0.0", "10:40.0", "20:0.0"}})
	out := hvCall(r, "simultaneous_heat_cool", simSpec(15))
	if hvSummary(out, "simultaneous_heat_cool") != "ok" || hvSection(t, out, "simultaneous_heat_cool")["count"] != float64(0) {
		t.Errorf("a 10 minute overlap with min_minutes 15: %v", out)
	}
}

func TestHvacSimultaneousHeatCoolNeedsBothAboveTheThreshold(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, map[string][]string{"Heat": {"0:4.0"}, "Cool": {"0:40.0"}})
	out := hvCall(r, "simultaneous_heat_cool", simSpec(15))
	if hvSection(t, out, "simultaneous_heat_cool")["count"] != float64(0) {
		t.Errorf("heating at 4 with min_open_pct 5: %v", out)
	}
}

func TestHvacSimultaneousHeatCoolFanOffSuppressesTheFinding(t *testing.T) {
	t.Parallel()
	h := simHist()
	h["Fan"] = []string{"0:false"}
	r, _ := hvRig(t, h)
	spec := simSpec(15)
	spec["fan_history"] = "Fan"
	out := hvCall(r, "simultaneous_heat_cool", spec)
	if got := hvSection(t, out, "simultaneous_heat_cool")["count"]; got != float64(0) {
		t.Errorf("fan off: count %v", got)
	}
	h["Fan"] = []string{"0:true", "20:false"} // on for 10 of the 20 minutes
	r, _ = hvRig(t, h)
	if got := hvSection(t, hvCall(r, "simultaneous_heat_cool", spec), "simultaneous_heat_cool")["count"]; got != float64(0) {
		t.Errorf("fan on for 10 minutes of the overlap: count %v", got)
	}
	h["Fan"] = []string{"0:true"}
	r, _ = hvRig(t, h)
	if got := hvSection(t, hvCall(r, "simultaneous_heat_cool", spec), "simultaneous_heat_cool")["count"]; got != float64(1) {
		t.Errorf("fan on: count %v", got)
	}
}

func TestHvacSimultaneousHeatCoolOccupiedHistoryGatesToo(t *testing.T) {
	t.Parallel()
	h := simHist()
	h["Occ"] = []string{"0:false"}
	r, _ := hvRig(t, h)
	spec := simSpec(15)
	spec["occupied_history"] = "Occ"
	if got := hvSection(t, hvCall(r, "simultaneous_heat_cool", spec), "simultaneous_heat_cool")["count"]; got != float64(0) {
		t.Errorf("unoccupied: count %v", got)
	}
}

func TestHvacSimultaneousHeatCoolCutsAnOpenEventAtTheEndOfTheWindow(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, map[string][]string{"Heat": {"0:50.0"}, "Cool": {"0:0.0", "40:40.0"}})
	out := hvCall(r, "simultaneous_heat_cool", simSpec(15))
	items := hvSection(t, out, "simultaneous_heat_cool")["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("%v", out)
	}
	if got := hvJSON(t, items[0].(map[string]any)["period"]); got != `{"end":"2026-11-16T11:00:00-06:00","minutes":20,"open":true,"start":"2026-11-16T10:40:00-06:00"}` {
		t.Errorf("period %s", got)
	}
}

func TestHvacSimultaneousHeatCoolUnreadableHistoryIsNotCheckedNeverClean(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, map[string][]string{"Heat": {"0:50.0"}}) // Cool: the station answers 404
	out := hvCall(r, "simultaneous_heat_cool", simSpec(15))
	if got := hvSummary(out, "simultaneous_heat_cool"); !strings.HasPrefix(got, "not checked: cooling_history /FakeStation/Cool could not be read") {
		t.Errorf("summary %q", got)
	}
	if _, has := hvSection(t, out, "simultaneous_heat_cool")["count"]; has {
		t.Errorf("a rule that could not run has no count: %v", out)
	}
}

func TestHvacRefusesAMissingThresholdByName(t *testing.T) {
	t.Parallel()
	r, sv := hvRig(t, simHist())
	for _, drop := range []string{"min_open_pct", "min_minutes"} {
		spec := simSpec(15)
		delete(spec, drop)
		res := r.Srv.Request("tools/call", Args{"name": "n4_hvac_faults", "arguments": Args{"rules": Args{"simultaneous_heat_cool": spec}, "period": "today"}})
		if msg, _ := Dig(res, "error", "message").(string); !strings.Contains(msg, "missing required argument: rules.simultaneous_heat_cool."+drop) {
			t.Errorf("%s: %v", drop, res)
		}
	}
	if len(ordRequests(sv)) != 0 {
		t.Errorf("a refused call read the station: %v", ordRequests(sv))
	}
	if text := r.Srv.Err("n4_hvac_faults", Args{"rules": Args{}, "period": "today"}); !strings.Contains(text, "rules must name at least one of") {
		t.Errorf("empty rules: %s", text)
	}
}
