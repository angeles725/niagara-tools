package readtools

import (
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/hvac"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// HVAC fault rules over history data (the published studies' most common problems), report only, built
// like n4_refrigeration_faults: every threshold is an argument with no default, each history is one GET read
// once per call, and a rule whose history could not be read is not_checked, never clean. A rule reads
// the histories its spec names; the caller names them, the tool finds none by tag or by name.

// hvacRuleNames lists the rules n4_hvac_faults knows, as its refusals name them.
const hvacRuleNames = "simultaneous_heat_cool, economizer_not_used, mixed_air_out_of_range, hunting, setpoint_never_resets, command_feedback_mismatch, output_at_limit, leak_when_closed"

var hvacChecks = map[string]refrigCheck{
	"simultaneous_heat_cool":    checkSimultaneousHeatCool,
	"economizer_not_used":       checkEconomizerNotUsed,
	"mixed_air_out_of_range":    checkMixedAirOutOfRange,
	"hunting":                   checkHunting,
	"setpoint_never_resets":     checkSetpointNeverResets,
	"command_feedback_mismatch": checkCommandFeedback,
	"output_at_limit":           checkOutputAtLimit,
	"leak_when_closed":          checkLeakWhenClosed,
}

// HvacFaults is n4_hvac_faults: the rules named in rules, each on its histories.
func (t *Tools) HvacFaults(args *pyjson.Object) (*pyjson.Object, error) {
	return t.faultRules(args, hvacRuleNames, hvacChecks)
}

// hvacPeriods reads the histories of spec named by the keys req (all needed) and gates (read only when
// the spec gives them: the period needs each of them above 0), and finds the periods eval hit, held
// to the longest gap the spec allows (0: forever). A history that could not be read is the not_checked section.
func (r *refrigRun) hvacPeriods(spec *pyjson.Object, req, gates []string, gap time.Duration, eval hvac.Eval) ([]hvac.Period, []*refrigSeries, *pyjson.Object, error) {
	var given []string
	for _, k := range gates {
		if pyStr(lookup(spec, k)) != "" {
			given = append(given, k)
		}
	}
	ss, nc, err := r.need(spec, append(append([]string{}, req...), given...)...)
	if nc != nil || err != nil {
		return nil, nil, nc, err
	}
	inputs := hvacInputs(ss, gap)
	in, gs := inputs[:len(req)], inputs[len(req):]
	return hvac.Find(in, gs, hvac.Options{End: r.end}, eval), ss[:len(req)], nil, nil
}

// hvacInputs are the series as inputs of hvac.Find, each held at most gap (0: until the next sample).
func hvacInputs(ss []*refrigSeries, gap time.Duration) []hvac.Input {
	out := make([]hvac.Input, len(ss))
	for i, s := range ss {
		out[i] = hvac.Input{S: s.samples, MaxGap: gap}
	}
	return out
}

// periodItems are the periods lasting at least min as findings: fact, the period and the mean of each
// input (named by means, in the order of the rule's inputs).
func periodItems(fact string, ps []hvac.Period, min time.Duration, means ...string) []any {
	var items []any
	for _, p := range hvac.AtLeast(ps, min) {
		item := obj("fact", fact, "period", span(p.Interval()))
		for i, m := range means {
			item.Set("mean_"+m, roundTo(p.Mean[i], 3))
		}
		items = append(items, item)
	}
	return items
}
