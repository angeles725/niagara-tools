package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// restoreOps turns the recorded ops, in place, into the ones sent: each add cut down to its top
// component. It returns the nested components, added one by one later, and own, the inverse of
// the adds.
func restoreOps(c plan.Client, ops []any, oracle *plan.RegistryOracle) (components, own []any, err error) {
	for i, op := range ops { // one add per component: nested bodies are rejected live
		o := op.(*pyjson.Object)
		if get(o, "nm") != "a" {
			continue
		}
		b, err := need(o, "b")
		if err != nil {
			return nil, nil, err
		}
		top, specs, err := flatten(i, b, oracle)
		if err != nil {
			return nil, nil, err
		}
		o.Set("b", top) // the view is this plan's own copy of the journal line
		ops[i], components = o, append(components, specs...)
	}
	for _, op := range ops {
		if o := op.(*pyjson.Object); get(o, "nm") == "a" {
			h, err := need(o, "h")
			if err != nil {
				return nil, nil, err
			}
			n, err := need(o, "n")
			if err != nil {
				return nil, nil, err
			}
			own = append(own, obj("nm", "v", "h", h, "n", n))
		}
	}
	planFrozenConfig(c, ops, components) // no budget check: a rollback is outside --max-writes (plan.spendsBudget)
	return components, own, nil
}
