package schedule

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// ReadOutputs decodes only the slots a schedule's output depends on (out, next time and value,
// the output source, last modified; a load to depth 2 reaches them) from a component loaded as
// {path: node}: the cheap read a poll after a write needs.
func ReadOutputs(nodes *pyjson.Object, def Defaults) (*pyjson.Object, error) {
	t := &tree{nodes: nodes, def: def}
	k := KindOf(t.typeOf(""))
	if k == nil {
		return nil, fmt.Errorf("%s is not a schedule kind; n4_list_schedule_kinds lists them", t.typeOf(""))
	}
	out := pyjson.NewObject()
	return out, t.outputs(k, out)
}

// Reading is the five values of a decoded schedule that say what it outputs: last_modified, out,
// out_source, next_time and next_value, each null when the kind has none of it.
func Reading(model *pyjson.Object) *pyjson.Object {
	out := pyjson.NewObject()
	for _, k := range []string{"last_modified", "out", "out_source", "next_time", "next_value"} {
		out.Set(k, field(model, k))
	}
	return out
}
