package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// flatten is _flatten: a nested snapshot body as its own slots and one spec per descendant
// component, parents first (breadth-first), with paths relative to the top, never handles.
func flatten(top int, body any, oracle *plan.RegistryOracle) (*pyjson.Object, []any, error) {
	var specs []any
	type item struct {
		path string
		node any
	}
	queue := []item{{"", body}}
	for len(queue) > 0 {
		it := queue[0]
		queue = queue[1:]
		node, err := dict(it.node, "get")
		if err != nil {
			return nil, nil, err
		}
		kids, err := items(sOf(node))
		if err != nil {
			return nil, nil, err
		}
		for _, k := range kids {
			kid, err := dict(k, "get")
			if err != nil {
				return nil, nil, err
			}
			if !plan.ClassifyComponent(oracle, get(kid, "t")) {
				continue
			}
			name, err := plan.Name("component name", get(kid, "n"))
			if err != nil {
				return nil, nil, err
			}
			own, err := ownSlots(kid, oracle)
			if err != nil {
				return nil, nil, err
			}
			specs = append(specs, obj("top", top, "parent_path", it.path, "n", name, "b", own))
			path := name
			if it.path != "" {
				path = it.path + "/" + name
			}
			queue = append(queue, item{path, kid})
		}
	}
	b, err := dict(body, "items")
	if err != nil {
		return nil, nil, err
	}
	own, err := ownSlots(b, oracle)
	return own, specs, err
}

// ownSlots is _own_slots: a body without its component children (plain slots, wsAnnotation).
func ownSlots(body *pyjson.Object, oracle *plan.RegistryOracle) (*pyjson.Object, error) {
	out := obj()
	for _, k := range body.Keys() {
		if k != "s" && k != "n" {
			out.Set(k, get(body, k))
		}
	}
	kids, err := items(sOf(body))
	if err != nil {
		return nil, err
	}
	var kept []any
	for _, k := range kids {
		c, err := dict(k, "get")
		if err != nil {
			return nil, err
		}
		if !plan.ClassifyComponent(oracle, get(c, "t")) {
			kept = append(kept, c)
		}
	}
	if len(kept) > 0 {
		out.Set("s", kept)
	}
	return out, nil
}
