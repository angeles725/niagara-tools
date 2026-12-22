package plan

import (
	"slices"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/jsonrpc"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// Identities is, for each op of ops (entries without "nm" are skipped), what it would delete or
// rename if they ran in order on the station as it stands: a component by its handle, a slot that
// has none (a link, a tag, a relation) by identityOf; nil for any other op and for a
// name that is not there. A handle belongs to the component and survives a rename: baja
// javax/baja/sys/BComponent.java:241 (getHandle reads the slot map) and :1022 (rename). It is not
// unique for ever: a mount rebuilds the next handle from the highest one present
// (javax/baja/space/BComponentSpace.java:1375, :1598), so a restart can give it out again.
func Identities(c Client, targets *pyjson.Object, ops []any) ([]any, error) {
	out, under := []any{}, map[any]map[string]any{} // parent handle -> slot name -> identity
	for _, e := range ops {
		op, ok := e.(*pyjson.Object)
		if !ok {
			continue
		}
		nm, has := op.Get("nm")
		if !has {
			continue
		}
		var id any
		if nm == "v" || nm == "r" {
			h := pyjson.Str(get(op, "h"))
			slots := under[h]
			if slots == nil {
				var err error
				if slots, err = slotIdentities(c, targets, get(op, "h")); err != nil {
					return nil, err
				}
				under[h] = slots
			}
			name := pyjson.Str(get(op, "n"))
			if nm == "r" {
				name = pyjson.Str(get(op, "o"))
			}
			id = slots[name]
			delete(slots, name)
			if nm == "r" {
				slots[pyjson.Str(get(op, "n"))] = id
			}
		}
		out = append(out, id)
	}
	return out, nil
}

// slotIdentities is the identity of every slot of the target with handle h.
func slotIdentities(c Client, targets *pyjson.Object, h any) (map[string]any, error) {
	for _, o := range targets.Keys() {
		if !box.PyEqual(get(targets, o), h) {
			continue
		}
		nodes, err := c.LoadTree(o, 2, box.LoadOptions{Handle: h}) // by handle: its ORD may be renamed
		if err != nil {
			return nil, err
		}
		out := map[string]any{}
		kids := box.Children(nodes, "")
		for _, n := range kids.Keys() {
			node := box.Node(kids, n)
			if own := get(node, "h"); pyjson.Truthy(own) {
				out[n] = "h:" + pyjson.Str(own)
			} else {
				out[n] = identityOf(node)
			}
		}
		return out, nil
	}
	return map[string]any{}, nil // no ORD recorded for h, as in a rollback's own inverse
}

// identityOf is what a slot without a handle is: its type, and for a link or a relation also what it
// joins. Not what it holds: an edit does not make it another thing, and no value reaches the journal.
func identityOf(node *pyjson.Object) string {
	id := "t:" + pyjson.Str(get(node, "t"))
	kids, _ := get(node, "s").([]any)
	for _, k := range kids {
		if kid, ok := k.(*pyjson.Object); ok {
			switch n := pyjson.Str(get(kid, "n")); n {
			case "sourceOrd", "sourceSlotName", "targetSlotName", "relationId":
				id += " " + n + "=" + pyjson.Str(get(kid, "v"))
			}
		}
	}
	return id
}

// recordable is the identities journaled beside an inverse, nil when there is nothing to identify (the
// rollback then says identity was not recorded); the error is a station that could not be read.
func recordable(c Client, targets *pyjson.Object, inverse []any) ([]any, error) {
	ids, err := jsonrpc.Recover(func() ([]any, error) { return Identities(c, targets, inverse) })
	if err != nil || !slices.ContainsFunc(ids, func(id any) bool { return id != nil }) {
		return nil, err
	}
	return ids, nil
}
