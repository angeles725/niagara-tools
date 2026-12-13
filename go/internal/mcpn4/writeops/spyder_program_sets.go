package writeops

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// planSets validates object_names against the folder as the station holds it now and fills d.sets:
// each slot must exist and hold a baja:String objectName, a name must be a change and no two
// objects may end with the same objectName (a BACnet device keeps one object per name).
func (d *programData) planSets(c plan.Client, args *pyjson.Object) error {
	raw, _ := args.Get("object_names")
	if raw == nil {
		return nil
	}
	items, ok := raw.([]any)
	if !ok || len(items) == 0 || len(items) > programMax {
		return plan.ToolError("object_names must be a list of 1 to " + pyjson.Repr(programMax) + " {slot, name} items")
	}
	tree, err := c.LoadTree(d.folder, 2, box.LoadOptions{})
	if err != nil {
		return err
	}
	final := map[string]string{} // objectName by slot after the sets
	for _, slot := range box.Children(tree, "").Keys() {
		if v := box.ChildValue(box.Children(tree, slot), "objectName", nil); v != nil {
			final[slot] = pyjson.Str(v)
		}
	}
	seen := map[string]bool{}
	for _, item := range items {
		it, ok := item.(*pyjson.Object)
		if !ok {
			return plan.ToolError("object_names items must be {slot, name} objects, got " + pyjson.Repr(item))
		}
		for _, k := range it.Keys() {
			if k != "slot" && k != "name" {
				return plan.ToolError(msgNoRename)
			}
		}
		slot, name := str(it, "slot"), str(it, "name")
		node := box.Node(tree, slot)
		switch {
		case slot == "" || node == nil || box.Node(tree, slot+"/objectName") == nil:
			return plan.ToolError("object " + pyjson.StrRepr(slot) + " has no objectName under " + d.folder)
		case get(box.Node(tree, slot+"/objectName"), "t") != "baja:String":
			return plan.ToolError("the objectName of " + pyjson.StrRepr(slot) + " is a " + pyjson.Str(get(box.Node(tree, slot+"/objectName"), "t")) + ", not a baja:String; refusing")
		case seen[slot]:
			return plan.ToolError("object " + pyjson.StrRepr(slot) + " is listed twice in object_names")
		case strings.TrimSpace(name) == "" || strings.ContainsAny(name, "\r\n\t\x00"):
			return plan.ToolError("name of " + pyjson.StrRepr(slot) + " must be a non-empty text with no control characters")
		case name == final[slot]:
			return plan.ToolError("object " + pyjson.StrRepr(slot) + " already has the objectName " + pyjson.StrRepr(name))
		}
		seen[slot] = true
		d.sets = append(d.sets, objectSet{slot: slot, ord: d.folder + "/" + slot, from: final[slot], to: name, h: get(node, "h")})
		final[slot] = name
	}
	names := map[string]string{}
	for slot, n := range final {
		if other, dup := names[n]; dup {
			return plan.ToolError("objectName " + pyjson.StrRepr(n) + " would be held by both " + pyjson.StrRepr(other) + " and " + pyjson.StrRepr(slot))
		}
		names[n] = slot
	}
	return nil
}
