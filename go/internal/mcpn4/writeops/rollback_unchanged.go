package writeops

import (
	"errors"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// ordOf is _ord_of: the first recorded ORD whose handle == h ("" when none is).
func ordOf(targets *pyjson.Object, h any) string {
	for _, o := range targets.Keys() {
		if box.PyEqual(get(targets, o), h) {
			return o
		}
	}
	return ""
}

// unchangedSince is _unchanged_since: refuse to restore a slot that no longer holds what the
// batch wrote (audit F6); a later change is the operator's to undo, by hand.
func unchangedSince(c plan.Client, view *pyjson.Object, ops []any, targets *pyjson.Object) error {
	wrote, err := writtenValues(view)
	if err != nil {
		return err
	}
	for _, e := range ops {
		op := e.(*pyjson.Object)
		if get(op, "nm") != "s" {
			continue
		}
		h, err := need(op, "h")
		if err != nil {
			return err
		}
		n, err := need(op, "n")
		if err != nil {
			return err
		}
		k, err := pair(h, n)
		if err != nil {
			return err
		}
		w, ok := wrote[k]
		if !ok {
			continue
		}
		where := ordOf(targets, h)
		slot, ok := n.(string)
		if !ok {
			return &plan.PyError{Type: "AttributeError", Msg: "'" + plan.TypeName(n) + "' object has no attribute 'split'"}
		}
		nodes, err := loadNameOnlyResolved(c, where, opDepth(op, slot), slot)
		if err != nil {
			return err
		}
		now, err := observeOp(nodes, op, slot)
		if err != nil {
			return err
		}
		seen := now
		if o, ok := now.(*pyjson.Object); ok && !w.whole {
			seen = get(o, "value")
		}
		if !box.PyEqual(seen, w.value) {
			return changedSince(view, box.Node(nodes, slot), slot, where, w.value, seen)
		}
	}
	return nil
}

// observeOp is `_observe(nodes, op["n"], op["b"]["t"])` where a KeyError or ValueError (the slot
// is gone, or no longer a Status) means it changed: nil.
func observeOp(nodes, op *pyjson.Object, slot string) (any, error) {
	b, err := need(op, "b")
	if err != nil {
		return nil, nil
	}
	body, ok := b.(*pyjson.Object)
	if !ok {
		return nil, notSubscriptable(b)
	}
	tv, err := need(body, "t")
	if err != nil {
		return nil, nil
	}
	t, ok := tv.(string)
	if !ok {
		return nil, noStartswith(tv)
	}
	if own, ok := observeOwn(nodes, slot, t); ok {
		return own, nil
	}
	now, err := plan.Observe(nodes, slot, t)
	var pe *plan.PyError
	var ve *pyjson.ValueError
	if errors.As(err, &ve) || errors.As(err, &pe) && pe.Type == "KeyError" {
		return nil, nil
	}
	return now, err
}
