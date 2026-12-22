package plan

import (
	"crypto/sha256"
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/jsonrpc"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// Identities is, for each op of ops (entries without "nm" are skipped), what it would delete or
// rename if they ran in order on the station as it stands: a component by its handle, a slot that
// has none (a link, a tag, a relation) by a digest of what it holds; nil for any other op and for a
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
				out[n] = fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(canonical(holding(node)))))
			}
		}
		return out, nil
	}
	return nil, ToolError("no recorded ORD for handle " + pyjson.Str(h))
}

// holding is what a slot without a handle holds: type, value and children; for a link only its
// source and slots.
func holding(node *pyjson.Object) *pyjson.Object {
	t, held := get(node, "t"), []any{}
	link := t == "baja:Link" || t == "baja:ConversionLink"
	kids, _ := get(node, "s").([]any)
	for _, k := range kids {
		kid, ok := k.(*pyjson.Object)
		if !ok {
			continue
		}
		if n := get(kid, "n"); !link || n == "sourceOrd" || n == "sourceSlotName" || n == "targetSlotName" {
			held = append(held, obj("n", n, "s", holding(kid)))
		}
	}
	return obj("t", t, "v", get(node, "v"), "s", held)
}

// recordable is the identities journaled beside an inverse; nil when the station cannot say or
// there is nothing to identify (the rollback then says identity was not recorded).
func recordable(c Client, targets *pyjson.Object, inverse []any) []any {
	ids, err := jsonrpc.Recover(func() ([]any, error) { return Identities(c, targets, inverse) })
	if err != nil {
		return nil
	}
	for _, id := range ids {
		if id != nil {
			return ids
		}
	}
	return nil
}
