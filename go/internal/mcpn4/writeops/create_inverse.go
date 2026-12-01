package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// createInverse is _create_component_inverse: remove the name the station answered ("nn"),
// else the requested one.
func createInverse(p *plan.Planned, replies []any) ([]any, error) {
	return removeAssigned(p.Data.(createData).parentH, p, replies), nil
}

// removeAssigned is the one-op inverse of a one-add plan: remove the name the station answered
// ("nn") under parentH, else the requested one (n4_create_component, n4_create_role).
func removeAssigned(parentH any, p *plan.Planned, replies []any) []any {
	nn := get(p.Ops[0].(*pyjson.Object), "n")
	if first, ok := replies[0].([]any); ok && len(first) > 0 {
		if reply, ok := first[0].(*pyjson.Object); ok {
			if v, ok := reply.Get("nn"); ok {
				nn = v
			}
		}
	}
	return []any{obj("nm", "v", "h", parentH, "n", nn)}
}
