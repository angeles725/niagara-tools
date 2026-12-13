package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// invokeReadback is n4_invoke_action's read-back: the fallback for set, a typed check for the
// Spyder actions, out and its active level for a state change.
func invokeReadback(c plan.Client, args *pyjson.Object, p *plan.Planned, replies, _ []any) (any, any, any, string, error) {
	action := str(args, "action")
	if action != "set" {
		requested := pyjson.NewObject()
		requested.Set("action", action)
		switch action {
		case modelChange:
			return modelChangeReadback(c, str(args, "ord"), p, replies[0])
		case spyderDownload, spyderCompile, spyderValidate:
			return spyderDownloadReadback(c, p, replies[0])
		}
		if action == "ping" {
			return pingReadback(c, args, p, replies[0])
		}
		if action == writeDeviceInstance {
			ordText := str(args, "ord")
			h, _ := p.Targets.Get(ordText)
			return writeInstanceReadback(c, ordText, h, requested, replies[0])
		}
		if d, ok := p.Data.(stateExpect); ok {
			return stateReadback(c, args, d, replies[0])
		}
		return requested, replies[0], nil, "unverified", nil
	}
	_, nodes, err := plan.Handle(c, str(args, "ord"), 2)
	if err != nil {
		return nil, nil, nil, "", err
	}
	d := p.Data.(invokeData)
	o, err := plan.Observe(nodes, "fallback", d.fbType)
	if err != nil {
		return nil, nil, nil, "", err
	}
	got, _ := o.(*pyjson.Object).Get("value")
	observed, requested := pyjson.NewObject(), pyjson.NewObject()
	observed.Set("fallback", got)
	requested.Set("fallback", d.value)
	return requested, replies[0], observed, fallbackVerdict(got, d.value, observed, requested), nil
}

// fallbackVerdict compares the fallback read back with the value set: numbers within numberTolerance, anything else exactly.
func fallbackVerdict(got, want any, observed, requested *pyjson.Object) string {
	if g, ok := got.(float64); ok {
		if w, ok := want.(float64); ok {
			if closeNumbers(g, w) {
				return "verified"
			}
			return "mismatch"
		}
	}
	return verdict(observed, requested)
}
