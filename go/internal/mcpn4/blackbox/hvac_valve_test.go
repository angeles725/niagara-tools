package blackbox

// n4_hvac_faults, valve and damper rules (#1232): command_feedback_mismatch (a numeric pair or a boolean pair),
// output_at_limit (at_least or at_most) and leak_when_closed (a valve at or under closed_at_most, past settle_minutes,
// with the temperature across the coil still differing by more than max_delta).

import (
	"strings"
	"testing"
)

const fbRule, limRule, leakRule = "command_feedback_mismatch", "output_at_limit", "leak_when_closed"

// refuseRule asserts the call is refused (a tool error) with text naming want.
func refuseRule(t *testing.T, r *Rig, rule string, spec Args, want string) {
	t.Helper()
	text := r.Srv.Err("n4_hvac_faults", Args{"rules": Args{rule: spec}, "start": hvStart, "end": hvEnd})
	if !strings.Contains(text, want) {
		t.Errorf("%s: %q, want it to name %q", rule, text, want)
	}
}

// refuseMissing asserts that dropping each key from spec is refused as a missing required argument.
func refuseMissing(t *testing.T, r *Rig, rule string, spec func() Args, keys ...string) {
	t.Helper()
	for _, drop := range keys {
		s := spec()
		delete(s, drop)
		res := r.Srv.Request("tools/call", Args{"name": "n4_hvac_faults", "arguments": Args{"rules": Args{rule: s}, "period": "today"}})
		if msg, _ := Dig(res, "error", "message").(string); !strings.Contains(msg, "missing required argument: rules."+rule+"."+drop) {
			t.Errorf("%s without %s: %v", rule, drop, res)
		}
	}
}

func fbSpec() Args {
	return Args{"command_history": "Cmd", "feedback_history": "Fb", "max_difference": 10, "min_minutes": 15}
}

func TestHvacCommandFeedbackNumericPairFindsAFeedbackThatLeftTheCommand(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, map[string][]string{"Cmd": {"0:50.0"}, "Fb": {"0:50.0", "10:20.0", "40:50.0"}})
	out := hvCall(r, fbRule, fbSpec())
	want := `{"count":1,"items":[{"compared_as":"numeric","fact":"command_feedback_mismatch","mean_command":50,"mean_feedback":20,` +
		`"period":{"end":"2026-11-16T10:40:00-06:00","minutes":30,"open":false,"start":"2026-11-16T10:10:00-06:00"}}],"more":0}`
	if got := hvJSON(t, hvSection(t, out, fbRule)); got != want {
		t.Errorf("section\n got %s\nwant %s", got, want)
	}
	r, _ = hvRig(t, map[string][]string{"Cmd": {"0:50.0"}, "Fb": {"0:50.0", "10:45.0", "40:50.0"}}) // 5 apart, under max_difference
	if hvSummary(hvCall(r, fbRule, fbSpec()), fbRule) != "ok" {
		t.Errorf("a difference of 5 with max_difference 10")
	}
}

func TestHvacCommandFeedbackBooleanPairNeedsNoMaxDifference(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, map[string][]string{"Cmd": {"0:true"}, "Fb": {"0:true", "10:false", "40:true"}})
	spec := fbSpec()
	delete(spec, "max_difference")
	out := hvCall(r, fbRule, spec)
	items := hvSection(t, out, fbRule)["items"].([]any)
	if len(items) != 1 || !strings.Contains(hvJSON(t, items[0]), `"compared_as":"boolean"`) || !strings.Contains(hvJSON(t, items[0]), `"minutes":30`) {
		t.Errorf("%v", out)
	}
}

func TestHvacCommandFeedbackRefusesANumericPairWithoutMaxDifferenceAndAMixedPair(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, map[string][]string{"Cmd": {"0:50.0"}, "Fb": {"0:50.0"}, "BCmd": {"0:true"}})
	spec := fbSpec()
	delete(spec, "max_difference")
	refuseRule(t, r, fbRule, spec, "max_difference")
	mixed := fbSpec()
	mixed["command_history"] = "BCmd"
	refuseRule(t, r, fbRule, mixed, "command_history is boolean and feedback_history is numeric")
	refuseMissing(t, r, fbRule, fbSpec, "command_history", "feedback_history", "min_minutes")
}

func limSpec() Args {
	return Args{"output_history": "Out", "at_least": 95, "min_minutes": 30}
}

func TestHvacOutputAtLimitFindsAnOutputHeldAtTheTop(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, map[string][]string{"Out": {"0:50.0", "20:100.0", "55:80.0"}})
	out := hvCall(r, limRule, limSpec())
	want := `{"count":1,"items":[{"fact":"output_at_limit","mean_output":100,` +
		`"period":{"end":"2026-11-16T10:55:00-06:00","minutes":35,"open":false,"start":"2026-11-16T10:20:00-06:00"}}],"more":0}`
	if got := hvJSON(t, hvSection(t, out, limRule)); got != want {
		t.Errorf("section\n got %s\nwant %s", got, want)
	}
	r, _ = hvRig(t, map[string][]string{"Out": {"0:50.0", "20:100.0", "35:80.0"}}) // 15 minutes at 100: under min_minutes
	if hvSummary(hvCall(r, limRule, limSpec()), limRule) != "ok" {
		t.Errorf("15 minutes at the limit with min_minutes 30")
	}
}

func TestHvacOutputAtLimitAtMostAndTheRefusals(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, map[string][]string{"Out": {"0:0.0", "50:40.0"}})
	if got := hvSection(t, hvCall(r, limRule, Args{"output_history": "Out", "at_most": 1, "min_minutes": 30}), limRule)["count"]; got != float64(1) {
		t.Errorf("at_most: count %v", got)
	}
	refuseRule(t, r, limRule, Args{"output_history": "Out", "min_minutes": 30}, "at_least or at_most")
	refuseRule(t, r, limRule, Args{"output_history": "Out", "at_least": 95, "at_most": 1, "min_minutes": 30}, "not both")
	refuseMissing(t, r, limRule, limSpec, "output_history", "min_minutes")
}

func leakSpec(settle float64) Args {
	return Args{"command_history": "Valve", "upstream_history": "Up", "downstream_history": "Down",
		"closed_at_most": 2, "max_delta": 5, "min_minutes": 20, "settle_minutes": settle}
}

// leakHist: the valve closes at minute 10; the coil still adds 15 degrees from minute 12.
func leakHist() map[string][]string {
	return map[string][]string{"Valve": {"0:50.0", "10:0.0"}, "Up": {"0:10.0"}, "Down": {"0:10.0", "12:25.0"}, "Fan": {"0:true"}}
}

func TestHvacLeakWhenClosedFindsTheCoilStillChangingTheAirAndSettleSkipsTheFirstMinutes(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, leakHist())
	out := hvCall(r, leakRule, leakSpec(5))
	want := `{"count":1,"items":[{"fact":"leak_when_closed","mean_command":0,"mean_downstream":25,"mean_upstream":10,"peak_delta":15,` +
		`"period":{"end":"2026-11-16T11:00:00-06:00","minutes":45,"open":true,"start":"2026-11-16T10:15:00-06:00"}}],"more":0}`
	if got := hvJSON(t, hvSection(t, out, leakRule)); got != want {
		t.Errorf("section\n got %s\nwant %s", got, want)
	}
	items := hvSection(t, hvCall(r, leakRule, leakSpec(0)), leakRule)["items"].([]any)
	if len(items) != 1 || !strings.Contains(hvJSON(t, items[0]), `"start":"2026-11-16T10:12:00-06:00"`) {
		t.Errorf("without settle the period starts when the delta does: %v", items)
	}
	if out := hvCall(r, leakRule, leakSpec(40)); hvSummary(out, leakRule) != "ok" { // counted from minute 50: 10 minutes
		t.Errorf("settle 40 leaves 10 minutes under min_minutes 20: %v", out)
	}
}

func TestHvacLeakWhenClosedIgnoresAnOpenValveAndAFanThatIsOff(t *testing.T) {
	t.Parallel()
	h := leakHist()
	h["Valve"] = []string{"0:50.0"}
	r, _ := hvRig(t, h)
	if hvSummary(hvCall(r, leakRule, leakSpec(5)), leakRule) != "ok" {
		t.Errorf("an open valve is meant to change the air")
	}
	h = leakHist()
	h["Fan"] = []string{"0:false"}
	r, _ = hvRig(t, h)
	spec := leakSpec(5)
	spec["fan_history"] = "Fan"
	if got := hvSection(t, hvCall(r, leakRule, spec), leakRule)["count"]; got != float64(0) {
		t.Errorf("fan off: count %v", got)
	}
}

func TestHvacLeakWhenClosedRefusesAMissingThresholdAndReportsAnUnreadableHistory(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, map[string][]string{"Valve": {"0:0.0"}, "Up": {"0:10.0"}}) // Down: 404
	refuseMissing(t, r, leakRule, func() Args { return leakSpec(5) }, "closed_at_most", "max_delta", "min_minutes", "settle_minutes", "upstream_history")
	if got := hvSummary(hvCall(r, leakRule, leakSpec(5)), leakRule); !strings.HasPrefix(got, "not checked: downstream_history /FakeStation/Down could not be read") {
		t.Errorf("summary %q", got)
	}
}
