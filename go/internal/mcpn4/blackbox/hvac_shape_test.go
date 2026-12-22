package blackbox

// n4_hvac_faults, single-history rules (#1231): hunting (an output that swings back and forth within a window) and
// setpoint_never_resets (a setpoint that stayed within max_setpoint_span while the load moved over min_load_span).
// A window with too little data is insufficient_data, never clean.

import (
	"fmt"
	"strings"
	"testing"
)

const huntRule, resetRule = "hunting", "setpoint_never_resets"

// huntPairs are samples every 5 minutes from 0 to 55 with values f(i).
func huntPairs(f func(i int) float64) []string {
	var out []string
	for i := 0; i < 12; i++ {
		out = append(out, fmt.Sprintf("%d:%v", i*5, f(i)))
	}
	return out
}

func huntSpec(window float64) Args {
	return Args{"output_history": "Out", "window_minutes": window, "min_span": 20, "min_reversals": 4, "deadband": 0.5}
}

func sawtooth(i int) float64 { return float64(i%2) * 30 }

func TestHvacHuntingFindsASawToothWindow(t *testing.T) {
	t.Parallel()
	r, sv := hvRig(t, map[string][]string{"Out": huntPairs(sawtooth)})
	out := hvCall(r, huntRule, huntSpec(60))
	want := `{"count":1,"insufficient_data":{"count":0,"items":[],"more":0},"items":[{"fact":"hunting",` +
		`"reversals":10,"samples":12,"span":30,"window":{"end":"2026-11-16T11:00:00-06:00","minutes":60,"start":"2026-11-16T10:00:00-06:00"}}],"more":0,"windows":1}`
	if got := hvJSON(t, hvSection(t, out, huntRule)); got != want {
		t.Errorf("section\n got %s\nwant %s", got, want)
	}
	if n := len(ordRequests(sv)); n != 1 {
		t.Errorf("%d reads for one history", n)
	}
}

func TestHvacHuntingIgnoresASlowRampAndNoiseUnderTheDeadband(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, map[string][]string{"Out": huntPairs(func(i int) float64 { return float64(i) * 2.5 })})
	if out := hvCall(r, huntRule, huntSpec(60)); hvSummary(out, huntRule) != "ok" {
		t.Errorf("a slow ramp over 27.5: %v", out)
	}
	r, _ = hvRig(t, map[string][]string{"Out": huntPairs(func(i int) float64 { return 10 + float64(i%2)*0.4 })})
	spec := huntSpec(60)
	spec["min_span"] = 0.1
	if out := hvCall(r, huntRule, spec); hvSummary(out, huntRule) != "ok" {
		t.Errorf("noise of 0.4 under deadband 0.5 counted: %v", out)
	}
	spec["deadband"] = 0.1
	if got := hvSection(t, hvCall(r, huntRule, spec), huntRule)["count"]; got != float64(1) {
		t.Errorf("the same noise over a deadband of 0.1: count %v", got)
	}
}

func TestHvacHuntingTooLittleDataIsInsufficientNotClean(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, map[string][]string{"Out": {"0:10.0", "30:20.0"}}) // two records cannot show 4 reversals
	out := hvCall(r, huntRule, huntSpec(60))
	if got := hvSummary(out, huntRule); got != "no findings; 1 insufficient_data (not a clean result)" {
		t.Errorf("summary %q", got)
	}
	sec := hvSection(t, out, huntRule)
	if got := hvJSON(t, sec["insufficient_data"]); !strings.Contains(got, `"count":1`) || !strings.Contains(got, `"reason":"2 samples, fewer than the 6 that 4 reversals need"`) {
		t.Errorf("insufficient_data %s", got)
	}
	// a window that runs past the end of the read is partial: the second of two 45-minute windows
	r, _ = hvRig(t, map[string][]string{"Out": huntPairs(sawtooth)})
	sec = hvSection(t, hvCall(r, huntRule, huntSpec(45)), huntRule)
	if sec["count"] != float64(1) || !strings.Contains(hvJSON(t, sec["insufficient_data"]), `"count":1`) ||
		!strings.Contains(hvJSON(t, sec["insufficient_data"]), "ends after the end of the period read") {
		t.Errorf("45 minute windows: %v", sec)
	}
}

func TestHvacHuntingRefusesAMissingThresholdAndReportsAnUnreadableHistory(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, nil)
	for _, drop := range []string{"window_minutes", "min_span", "min_reversals", "deadband"} {
		spec := huntSpec(60)
		delete(spec, drop)
		res := r.Srv.Request("tools/call", Args{"name": "n4_hvac_faults", "arguments": Args{"rules": Args{huntRule: spec}, "period": "today"}})
		if msg, _ := Dig(res, "error", "message").(string); !strings.Contains(msg, "missing required argument: rules."+huntRule+"."+drop) {
			t.Errorf("%s: %v", drop, res)
		}
	}
	if got := hvSummary(hvCall(r, huntRule, huntSpec(60)), huntRule); !strings.HasPrefix(got, "not checked: output_history /FakeStation/Out could not be read") {
		t.Errorf("summary %q", got)
	}
}

func resetSpec() Args {
	return Args{"setpoint_history": "Sp", "load_history": "Load", "max_setpoint_span": 0.5, "min_load_span": 10}
}

func TestHvacSetpointNeverResetsFindsAFlatSetpointUnderAMovingLoad(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, map[string][]string{"Sp": {"0:12.0", "20:12.1"}, "Load": {"0:5.0", "30:25.0"}})
	out := hvCall(r, resetRule, resetSpec())
	want := `{"count":1,"insufficient_data":{"count":0,"items":[],"more":0},"items":[{"fact":"setpoint_never_resets",` +
		`"load":{"max":25,"min":5,"samples":2,"span":20},"setpoint":{"max":12.1,"min":12,"samples":2,"span":0.1}}],"more":0}`
	if got := hvJSON(t, hvSection(t, out, resetRule)); got != want {
		t.Errorf("section\n got %s\nwant %s", got, want)
	}
}

func TestHvacSetpointNeverResetsIsCleanWhenTheSetpointMovesOrTheLoadIsFlat(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, map[string][]string{"Sp": {"0:12.0", "20:15.0"}, "Load": {"0:5.0", "30:25.0"}})
	if hvSummary(hvCall(r, resetRule, resetSpec()), resetRule) != "ok" {
		t.Errorf("a setpoint that moved 3")
	}
	r, _ = hvRig(t, map[string][]string{"Sp": {"0:12.0", "20:12.1"}, "Load": {"0:5.0", "30:6.0"}})
	if hvSummary(hvCall(r, resetRule, resetSpec()), resetRule) != "ok" {
		t.Errorf("a load that moved 1")
	}
}

func TestHvacSetpointNeverResetsNeedsRecordsOfBothAndTheThresholds(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, map[string][]string{"Sp": {"0:12.0"}, "Load": {}}) // no record of the load in the window
	out := hvCall(r, resetRule, resetSpec())
	if got := hvSummary(out, resetRule); got != "no findings; 1 insufficient_data (not a clean result)" {
		t.Errorf("summary %q", got)
	}
	if got := hvJSON(t, hvSection(t, out, resetRule)["insufficient_data"]); !strings.Contains(got, "load_history /FakeStation/Load has no records in the window") {
		t.Errorf("insufficient_data %s", got)
	}
	for _, drop := range []string{"max_setpoint_span", "min_load_span"} {
		spec := resetSpec()
		delete(spec, drop)
		res := r.Srv.Request("tools/call", Args{"name": "n4_hvac_faults", "arguments": Args{"rules": Args{resetRule: spec}, "period": "today"}})
		if msg, _ := Dig(res, "error", "message").(string); !strings.Contains(msg, "missing required argument: rules."+resetRule+"."+drop) {
			t.Errorf("%s: %v", drop, res)
		}
	}
	r, _ = hvRig(t, map[string][]string{"Sp": {"0:12.0"}})
	if got := hvSummary(hvCall(r, resetRule, resetSpec()), resetRule); !strings.HasPrefix(got, "not checked: load_history") {
		t.Errorf("summary %q", got)
	}
}
