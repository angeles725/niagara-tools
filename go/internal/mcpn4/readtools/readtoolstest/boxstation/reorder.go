package boxstation

import (
	"fmt"
	"slices"
	"strings"
)

// reorder applies a ReorderOp as the station does (baja ReorderOp.commit, then ComponentSlotMap.reorder,
// 4.14 decompiled): every name is looked up as a property; the names must be exactly the dynamic
// properties (a count that differs is an ArrayIndexOutOfBoundsException); a name that is frozen is a
// FrozenSlotException; the children then hold the frozen slots first and the dynamic ones in that order.
// A child is frozen when the type contract the fake serves (SetRegistry) declares it a property.
func (st *Station) reorder(parent *Node, list any) error {
	names := strings.Split(fmt.Sprint(valueOr(list)), ";")
	frozen := st.frozenChildren(parent)
	var dynamic int
	for _, c := range parent.Children {
		if !slices.Contains(frozen, c) {
			dynamic++
		}
	}
	kids := make([]*Node, 0, len(names))
	for _, n := range names {
		c := parent.Child(n)
		if c == nil || slices.Contains(kids, c) {
			return fmt.Errorf("KeyError: '%s'", n)
		}
		kids = append(kids, c)
	}
	if len(names) != dynamic {
		return fmt.Errorf("ArrayIndexOutOfBoundsException: actual count %d != param count %d", dynamic, len(names))
	}
	for _, c := range kids {
		if slices.Contains(frozen, c) {
			return fmt.Errorf("FrozenSlotException: %s", c.Name)
		}
	}
	parent.Children = append(frozen, kids...)
	return nil
}

// frozenChildren is the children of parent, in their order, that its type or a supertype declares as a
// property in the registry the fake serves; none when the registry does not describe the type.
func (st *Station) frozenChildren(parent *Node) []*Node {
	declared := map[string]bool{}
	spec := parent.Type
	for i := 0; i < 8 && spec != ""; i++ {
		entry, _ := st.registry[spec].(map[string]any)
		slots, _ := entry["c"].([]any)
		for _, s := range slots {
			if slot, ok := s.(map[string]any); ok && slot["st"] == "p" {
				declared[fmt.Sprint(slot["n"])] = true
			}
		}
		super, _ := entry["p"].(string)
		if super == "" {
			super = st.supertypes[spec]
		}
		spec = super
	}
	var out []*Node
	for _, c := range parent.Children {
		if declared[c.Name] {
			out = append(out, c)
		}
	}
	return out
}
