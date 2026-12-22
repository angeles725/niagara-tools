package blackbox

// n4_hvac_faults, economizer rules (#1230): economizer_not_used (outdoor air below oat_below and the damper at or
// under damper_at_most_pct for min_minutes) and mixed_air_out_of_range (mixed air outside the range of return and
// outdoor air by more than tolerance). Two histories are aligned by holding the last value; a gap longer than
// max_gap_minutes breaks a period instead of bridging it; the gate histories suppress a finding when off.

import (
	"strings"
	"testing"
)

const ecoRule, matRule = "economizer_not_used", "mixed_air_out_of_range"

// ecoHist: damper at 10% all hour, outdoor air at 18 until minute 45, then 25.
func ecoHist() map[string][]string {
	return map[string][]string{"Damper": {"0:10.0"}, "Oat": {"0:18.0", "45:25.0"}, "Cool": {"0:true"}, "Occ": {"0:true"}}
}

func ecoSpec() Args {
	return Args{"damper_history": "Damper", "oat_history": "Oat", "oat_below": 20, "damper_at_most_pct": 15, "min_minutes": 30}
}

func TestHvacEconomizerNotUsedFindsFreeCoolingLeftUnused(t *testing.T) {
	t.Parallel()
	r, sv := hvRig(t, ecoHist())
	out := hvCall(r, ecoRule, ecoSpec())
	want := `{"count":1,"items":[{"fact":"economizer_not_used","mean_damper":10,"mean_oat":18,` +
		`"period":{"end":"2026-11-16T10:45:00-06:00","minutes":45,"open":false,"start":"2026-11-16T10:00:00-06:00"}}],"more":0}`
	if got := hvJSON(t, hvSection(t, out, ecoRule)); got != want {
		t.Errorf("section\n got %s\nwant %s", got, want)
	}
	if n := len(ordRequests(sv)); n != 2 {
		t.Errorf("%d station reads for two histories", n)
	}
}

func TestHvacEconomizerNotUsedIsCleanWhenTheDamperOpens(t *testing.T) {
	t.Parallel()
	h := ecoHist()
	h["Damper"] = []string{"0:10.0", "5:80.0"} // open after 5 minutes: the 5 minutes at minimum are under min_minutes
	r, _ := hvRig(t, h)
	out := hvCall(r, ecoRule, ecoSpec())
	if hvSummary(out, ecoRule) != "ok" {
		t.Errorf("%v", out)
	}
}

func TestHvacEconomizerNotUsedGatesSuppressTheFindingWhenOff(t *testing.T) {
	t.Parallel()
	for gate, hist := range map[string]string{"cooling_history": "Cool", "occupied_history": "Occ"} {
		h := ecoHist()
		h[hist] = []string{"0:false"}
		r, _ := hvRig(t, h)
		spec := ecoSpec()
		spec[gate] = hist
		if got := hvSection(t, hvCall(r, ecoRule, spec), ecoRule)["count"]; got != float64(0) {
			t.Errorf("%s off: count %v", gate, got)
		}
		h[hist] = []string{"0:true"} // the same gate on: the finding stands
		r, _ = hvRig(t, h)
		if got := hvSection(t, hvCall(r, ecoRule, spec), ecoRule)["count"]; got != float64(1) {
			t.Errorf("%s on: count %v", gate, got)
		}
	}
}

func TestHvacEconomizerMaxGapBreaksAPeriodInsteadOfBridgingIt(t *testing.T) {
	t.Parallel()
	h := ecoHist()
	h["Oat"] = []string{"0:18.0", "50:25.0"} // no record for 50 minutes
	r, _ := hvRig(t, h)
	spec := ecoSpec()
	if got := hvSection(t, hvCall(r, ecoRule, spec), ecoRule)["count"]; got != float64(1) {
		t.Errorf("no max_gap_minutes: the sample holds, count %v", got)
	}
	spec["max_gap_minutes"] = 20
	if out := hvCall(r, ecoRule, spec); hvSection(t, out, ecoRule)["count"] != float64(0) {
		t.Errorf("a 20 minute hold under min_minutes 30: %v", out)
	}
	spec["min_minutes"] = 15
	items := hvSection(t, hvCall(r, ecoRule, spec), ecoRule)["items"].([]any)
	if len(items) != 1 || !strings.Contains(hvJSON(t, items[0]), `"end":"2026-11-16T10:20:00-06:00","minutes":20`) {
		t.Errorf("the period ends where the oat sample stopped holding: %v", items)
	}
}

func TestHvacEconomizerRulesRefuseAMissingThresholdAndReportAnUnreadableHistory(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, map[string][]string{"Damper": {"0:10.0"}})
	for _, drop := range []string{"oat_below", "damper_at_most_pct", "min_minutes"} {
		spec := ecoSpec()
		delete(spec, drop)
		res := r.Srv.Request("tools/call", Args{"name": "n4_hvac_faults", "arguments": Args{"rules": Args{ecoRule: spec}, "period": "today"}})
		if msg, _ := Dig(res, "error", "message").(string); !strings.Contains(msg, "missing required argument: rules."+ecoRule+"."+drop) {
			t.Errorf("%s: %v", drop, res)
		}
	}
	out := hvCall(r, ecoRule, ecoSpec()) // Oat: the station answers 404
	if got := hvSummary(out, ecoRule); !strings.HasPrefix(got, "not checked: oat_history /FakeStation/Oat could not be read") {
		t.Errorf("summary %q", got)
	}
}

// matHist: return air 22, outdoor air 5 (range 5..22), mixed air in range but 0 from minute 10 to 40.
func matHist() map[string][]string {
	return map[string][]string{"Mat": {"0:15.0", "10:0.0", "40:15.0"}, "Rat": {"0:22.0"}, "Oat": {"0:5.0"}, "Fan": {"0:true"}}
}

func matSpec() Args {
	return Args{"mat_history": "Mat", "rat_history": "Rat", "oat_history": "Oat", "tolerance": 2, "min_minutes": 20}
}

func TestHvacMixedAirOutOfRangeFindsAReadingBelowBothSources(t *testing.T) {
	t.Parallel()
	r, _ := hvRig(t, matHist())
	out := hvCall(r, matRule, matSpec())
	want := `{"count":1,"items":[{"fact":"mixed_air_out_of_range","max_excess":5,"mean_mat":0,"mean_oat":5,"mean_rat":22,` +
		`"period":{"end":"2026-11-16T10:40:00-06:00","minutes":30,"open":false,"start":"2026-11-16T10:10:00-06:00"}}],"more":0}`
	if got := hvJSON(t, hvSection(t, out, matRule)); got != want {
		t.Errorf("section\n got %s\nwant %s", got, want)
	}
}

func TestHvacMixedAirOutOfRangeFindsAReadingAboveBothSourcesAndToleratesASmallExcess(t *testing.T) {
	t.Parallel()
	h := matHist()
	h["Mat"] = []string{"0:15.0", "10:25.5", "40:15.0"} // 3.5 above the higher source (22): over tolerance 2
	r, _ := hvRig(t, h)
	if got := hvSection(t, hvCall(r, matRule, matSpec()), matRule)["count"]; got != float64(1) {
		t.Errorf("above: count %v", got)
	}
	h["Mat"] = []string{"0:15.0", "10:23.5", "40:15.0"} // 1.5 above: inside the tolerance
	r, _ = hvRig(t, h)
	if out := hvCall(r, matRule, matSpec()); hvSummary(out, matRule) != "ok" {
		t.Errorf("inside the tolerance: %v", out)
	}
}

func TestHvacMixedAirOutOfRangeFanGateAndRefusals(t *testing.T) {
	t.Parallel()
	h := matHist()
	h["Fan"] = []string{"0:false"}
	r, _ := hvRig(t, h)
	spec := matSpec()
	spec["fan_history"] = "Fan"
	if got := hvSection(t, hvCall(r, matRule, spec), matRule)["count"]; got != float64(0) {
		t.Errorf("fan off: count %v", got)
	}
	for _, drop := range []string{"tolerance", "min_minutes"} {
		s := matSpec()
		delete(s, drop)
		res := r.Srv.Request("tools/call", Args{"name": "n4_hvac_faults", "arguments": Args{"rules": Args{matRule: s}, "period": "today"}})
		if msg, _ := Dig(res, "error", "message").(string); !strings.Contains(msg, "missing required argument: rules."+matRule+"."+drop) {
			t.Errorf("%s: %v", drop, res)
		}
	}
	r2, _ := hvRig(t, map[string][]string{"Mat": {"0:15.0"}, "Rat": {"0:22.0"}})
	if got := hvSummary(hvCall(r2, matRule, matSpec()), matRule); !strings.HasPrefix(got, "not checked: oat_history") {
		t.Errorf("summary %q", got)
	}
}
