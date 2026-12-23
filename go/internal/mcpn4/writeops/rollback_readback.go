package writeops

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// rollbackInverse is _rollback_inverse: remove every component the batch's adds created (by the
// name the station assigned); none unless every op was an add.
func rollbackInverse(p *plan.Planned, replies []any) ([]any, error) {
	out := []any{}
	for i, op := range p.Ops {
		if o := op.(*pyjson.Object); i < len(replies) && get(o, "nm") == "a" {
			out = append(out, obj("nm", "v", "h", get(o, "h"), "n", assignedName(o, replies[i])))
		}
	}
	if len(out) != len(p.Ops) {
		return []any{}, nil
	}
	return out, nil
}

// rollbackReadback is _rollback_readback: each op's effect, every nested component with its
// type and annotation, and the configuration the rollback could not bring back (frozen
// children, inputs whose link was not restored), which caps the verdict at partial.
func rollbackReadback(c plan.Client, _ *pyjson.Object, p *plan.Planned, replies, inverse []any) (any, any, any, string, error) {
	d := p.Data.(*rollbackData)
	ok, relinks, inputs, err := opsHeld(c, d, p.Ops, inverse)
	if err != nil {
		return fail(err)
	}
	if ok, err = recreatedHeld(c, d, ok); err != nil {
		return fail(err)
	}
	frozen, unread, err := frozenGaps(c, d)
	if err != nil {
		return fail(err)
	}
	inputs = append(append([]any{}, d.skipped...), inputs...)
	observed := obj("restored", ok)
	if relinks != nil {
		observed.Set("relinks", relinks)
	}
	if len(frozen) > 0 {
		observed.Set("frozen_config_not_restored", frozen)
	}
	if len(inputs) > 0 {
		observed.Set("link_inputs_not_restored", inputs)
	}
	lost, err := flagsLost(c, p, d, replies)
	if err != nil {
		return fail(err)
	}
	if len(lost) > 0 {
		observed.Set("flags_not_restored", lost)
	}
	verdict := rollbackVerdict(ok, unread, d.unrecorded || len(lost) > 0, frozen, inputs)
	return obj("rolled_back", d.rollbackOf), replies, observed, verdict, nil
}

// rollbackVerdict is the verdict of a rollback's read-back, the first rule that holds:
//   - mismatch: something reads back wrong (not ok);
//   - unverified: a frozen child could not be read, so it is unobserved, not lost;
//   - partial: configuration did not come back (frozen children, link inputs, slot flags, or
//     what the batch never recorded);
//   - verified.
func rollbackVerdict(ok, unread, unrecorded bool, frozen, inputs []any) string {
	switch {
	case !ok:
		return "mismatch"
	case unread:
		return "unverified"
	case len(frozen) > 0 || len(inputs) > 0 || unrecorded:
		return "partial"
	}
	return "verified"
}

func fail(err error) (any, any, any, string, error) { return nil, nil, nil, "", err }

// contains is `name in nodes`: a node path is a string, an unhashable name is TypeError.
func contains(nodes *pyjson.Object, name any) (bool, error) {
	if _, err := pyjson.DictKey(name); err != nil {
		return false, unhashable(name)
	}
	s, ok := name.(string)
	return ok && box.Node(nodes, s) != nil, nil
}

// typed is `nn in nodes and nodes[nn].get("t") == body["t"]`.
func typed(nodes *pyjson.Object, nn any, body *pyjson.Object) (bool, error) {
	in, err := contains(nodes, nn)
	if err != nil || !in {
		return false, err
	}
	t, err := need(body, "t")
	return err == nil && box.PyEqual(get(box.Node(nodes, nn.(string)), "t"), t), err
}

// restored is `op["n"] in nodes and _observe(nodes, op["n"], op["b"]["t"]) == _bson_value(op["b"])`.
func restored(nodes, op *pyjson.Object) (bool, error) {
	n, err := need(op, "n")
	if err != nil {
		return false, err
	}
	if in, err := contains(nodes, n); err != nil || !in {
		return false, err
	}
	b, err := need(op, "b")
	if err != nil {
		return false, err
	}
	body, isDict := b.(*pyjson.Object)
	if !isDict {
		return false, notSubscriptable(b)
	}
	tv, err := need(body, "t")
	if err != nil {
		return false, err
	}
	t, isStr := tv.(string)
	if !isStr {
		return false, &plan.PyError{Type: "AttributeError", Msg: "'" + plan.TypeName(tv) + "' object has no attribute 'startswith'"}
	}
	now, err := observeValue(nodes, n.(string), t)
	if err != nil {
		return false, err
	}
	want, err := bsonValue(body)
	return err == nil && box.PyEqual(now, want), err
}

// annotation is _annotation: the wsAnnotation value of a component body, or None.
func annotation(body *pyjson.Object) any {
	kids, _ := get(body, "s").([]any) // _own_slots kept a list of dicts
	for _, k := range kids {
		if c := k.(*pyjson.Object); get(c, "n") == "wsAnnotation" {
			return get(c, "v")
		}
	}
	return nil
}

func rpartition(path string) (string, string) {
	i := strings.LastIndex(path, "/")
	if i < 0 {
		return "", path
	}
	return path[:i], path[i+1:]
}
