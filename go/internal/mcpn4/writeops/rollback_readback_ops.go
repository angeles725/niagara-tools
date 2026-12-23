package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// opsHeld reads back the effect of every sent op. It also returns the relink report, when an add
// had links to restore, and the inputs of each added component whose link was not recorded.
func opsHeld(c plan.Client, d *rollbackData, ops, inverse []any) (ok bool, relinks *pyjson.Object, inputs []any, err error) {
	ok, inputs = true, []any{}
	for i, e := range ops {
		op := e.(*pyjson.Object)
		where, nodes, err := writtenNodes(c, d, op)
		if err != nil {
			return false, nil, nil, err
		}
		var good bool
		switch get(op, "nm") {
		case "v":
			in, err := contains(nodes, get(op, "n"))
			if err != nil {
				return false, nil, nil, err
			}
			good = !in
		case "a":
			nn := get(op, "n")
			if len(inverse) == len(ops) {
				nn = get(inverse[i].(*pyjson.Object), "n")
			}
			if good, err = typed(nodes, nn, get(op, "b").(*pyjson.Object)); err != nil {
				return false, nil, nil, err
			}
			if good, err = andOutputsHeld(c, good, where, nn, get(op, "b").(*pyjson.Object)); err != nil {
				return false, nil, nil, err
			}
			if len(d.relinks) > 0 { // the runs always report; an ambiguous relink is also skipped
				relinks = d.report
				good = good && get(relinks, "skipped") == 0
			}
			lost, err := unrecordedInputs(d.unlinked, where, nn)
			if err != nil {
				return false, nil, nil, err
			}
			inputs = append(inputs, lost...)
		case "f":
			if good, err = flagsRestored(c, where, nodes, op); err != nil {
				return false, nil, nil, err
			}
		default:
			if good, err = restoredOrDefault(c, nodes, op); err != nil {
				return false, nil, nil, err
			}
		}
		ok = ok && good
	}
	return ok, relinks, inputs, nil
}

// writtenNodes loads the component op wrote, as deep as its effect is.
func writtenNodes(c plan.Client, d *rollbackData, op *pyjson.Object) (string, *pyjson.Object, error) {
	k, _ := pyjson.DictKey(get(op, "h")) // a recorded target's handle: hashable
	where, depth := d.ordOf[k], 2
	if get(op, "nm") == "s" {
		slot, isStr := get(op, "n").(string)
		if !isStr {
			return "", nil, &plan.PyError{Type: "AttributeError", Msg: "'" + plan.TypeName(get(op, "n")) + "' object has no attribute 'split'"}
		}
		depth = opDepth(op, slot)
	}
	nodes, err := c.LoadTree(where, depth, box.LoadOptions{})
	return where, nodes, err
}

// unrecordedInputs are the inputs of the component added as nn under where whose link source
// was outside the removed subtree.
func unrecordedInputs(unlinked []any, where string, nn any) ([]any, error) {
	comp, err := childOrd(where, nn)
	if err != nil {
		return nil, err
	}
	out := []any{}
	for _, s := range unlinked {
		entry, err := inputEntry(comp, s.(*pyjson.Object), "link source outside the removed subtree")
		if err != nil {
			return nil, err
		}
		out = append(out, entry)
	}
	return out, nil
}

// recreatedHeld checks that every nested component is really there, with the recorded type and
// annotation. The two lists are paired by position, so a length difference is itself a mismatch.
// ok is the result so far: outputs are read only while it holds.
func recreatedHeld(c plan.Client, d *rollbackData, ok bool) (bool, error) {
	created := d.created
	ok = ok && len(d.components) == len(created)
	for i, s := range d.components {
		if i >= len(created) || created[i] == nil { // a frozen child that already existed
			continue
		}
		head, leaf := rpartition(created[i].(string))
		nodes, err := c.LoadTree(head, 2, box.LoadOptions{})
		if err != nil {
			return false, err
		}
		body := get(s.(*pyjson.Object), "b").(*pyjson.Object)
		n := box.Node(nodes, leaf)
		ok = ok && n != nil && box.PyEqual(get(n, "t"), get(body, "t")) &&
			box.PyEqual(get(box.Node(nodes, leaf+"/wsAnnotation"), "v"), annotation(body))
		if ok, err = andOutputsHeld(c, ok, head, leaf, body); err != nil {
			return false, err
		}
	}
	return ok, nil
}

// frozenGaps is the frozen configuration that did not come back; unread says that a frozen
// child could not be loaded.
func frozenGaps(c plan.Client, d *rollbackData) (frozen []any, unread bool, err error) {
	for _, check := range d.frozenChecks {
		gap, err := frozenCheck(c, check.(*pyjson.Object), d.frozenRefused[pyjson.Str(get(check.(*pyjson.Object), "path"))])
		if err != nil {
			return nil, false, err
		}
		if gap != nil {
			frozen = append(frozen, gap)
			_, e := gap.Get("readback_error")
			unread = unread || e
		}
	}
	return frozen, unread, nil
}
