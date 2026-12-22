package writeops

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// RenameComponent is n4_rename_component: up to renameMax dynamic slots renamed in one batch, each
// sent as the station's RenameOp (javax.baja.sync.RenameOp, id 'r': the parent's handle, the old
// and the new name). Links stored by handle survive a rename; the inverse renames back in reverse
// order; the read-back loads each parent and checks the new name is there and the old one gone.
var RenameComponent = plan.Impl{ScopeOrds: renameScope, Plan: renamePlan, Readback: renameReadback, Partial: updatePartial}

// renameMax caps one batch, like the other batch tools.
const renameMax = 50

// msgRenameLinks is the plan note on what a rename keeps and what it can break.
const msgRenameLinks = "Only dynamic slots can be renamed (the station refuses a frozen one). Links and " +
	"history extensions stay with the component; a history id built from %parent.name% or %name% " +
	"takes the new name the next time it is resolved, and any ORD that names the old path breaks."

type renameItem struct{ parentOrd, oldName, newName string }

type renameData struct {
	items  []renameItem
	frozen []frozenName
	update updateData
}

// renameItems reads the items argument; it does not touch the station.
func renameItems(args *pyjson.Object) ([]renameItem, error) {
	v, _ := args.Get("items")
	list, _ := v.([]any)
	if len(list) < 1 || len(list) > renameMax {
		return nil, plan.ToolError(fmt.Sprintf("items needs 1 to %d renames, got %d", renameMax, len(list)))
	}
	out := make([]renameItem, 0, len(list))
	for _, e := range list {
		o, ok := e.(*pyjson.Object)
		if !ok {
			return nil, plan.ToolError("each item needs parent_ord, name and new_name")
		}
		oldName, err := plan.ExistingName("name", get(o, "name"))
		if err != nil {
			return nil, err
		}
		newName, err := plan.Name("new_name", get(o, "new_name"))
		if err != nil {
			return nil, err
		}
		if oldName == newName {
			return nil, plan.ToolError("component already named " + pyjson.StrRepr(newName))
		}
		out = append(out, renameItem{str(o, "parent_ord"), oldName, newName})
	}
	return out, nil
}

// renameScope is every parent the items name, once each, in order.
func renameScope(args *pyjson.Object) []any {
	v, _ := args.Get("items")
	list, _ := v.([]any)
	out, seen := []any{}, map[string]bool{}
	for _, e := range list {
		if o, ok := e.(*pyjson.Object); ok {
			if p := str(o, "parent_ord"); !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out
}

func renamePlan(c plan.Client, args *pyjson.Object) (*plan.Planned, error) {
	items, err := renameItems(args)
	if err != nil {
		return nil, err
	}
	handles, names, requested := map[string]any{}, map[string]map[string]bool{}, map[string]bool{}
	loaded, targets := map[string]*pyjson.Object{}, pyjson.NewObject()
	var ops, inverse, notes []any
	for _, it := range items {
		if _, seen := handles[it.parentOrd]; !seen {
			h, nodes, err := plan.Handle(c, it.parentOrd, 1)
			if err != nil {
				return nil, err
			}
			handles[it.parentOrd], names[it.parentOrd], loaded[it.parentOrd] = h, childNames(nodes), nodes
			targets.Set(it.parentOrd, h)
		}
		if err := renameSecret(it, loaded[it.parentOrd]); err != nil {
			return nil, err
		}
		h, held := handles[it.parentOrd], names[it.parentOrd]
		claimed := it.parentOrd + "|" + it.newName
		if err := renameCheck(it, held, requested[claimed]); err != nil {
			return nil, err
		}
		requested[claimed] = true
		held[it.oldName], held[it.newName] = false, true // later items see this rename
		ops = append(ops, renameOp(h, it.oldName, it.newName))
		inverse = append([]any{renameOp(h, it.newName, it.oldName)}, inverse...)
		notes = append(notes, it.parentOrd+": "+it.oldName+" -> "+it.newName)
	}
	notes = append(notes, msgRenameLinks)
	hist, err := renameHistory(c, items, pyjson.Truthy(get(args, "freeze_history_names")))
	if err != nil {
		return nil, err
	}
	// the names are frozen before the renames and thawed after their inverse
	freeze, unfreeze := freezeOps(hist.frozen)
	for _, f := range hist.frozen {
		targets.Set("station:|slot:"+f.newPath, f.h) // rollback finds it where the renames leave it
	}
	notes = append(notes, hist.notes...)
	descNotes, descReport := renameDescriptors(c, hist.changing)
	notes = append(notes, descNotes...)
	data := renameData{items: items, frozen: hist.frozen}
	var undoes []int // per inverse entry, in the order of Inverse below
	for i := len(ops) - 1; i >= 0; i-- {
		undoes = append(undoes, len(freeze)+i)
	}
	data.update.start = len(freeze) + len(ops)
	preview := mergePreview(hist.preview, descReport)
	if pyjson.Truthy(get(args, "update_history_ids")) {
		var upOps, upInverse, upNotes []any
		var report *pyjson.Object
		data.update, upOps, upInverse, upNotes, report = renameUpdate(c, hist.changing)
		data.update.start = len(freeze) + len(ops)
		for _, e := range data.update.exts {
			targets.Set("station:|slot:"+e.newPath, e.h)
		}
		for i := range upInverse {
			undoes = append(undoes, data.update.start+i)
		}
		ops, inverse, notes = append(ops, upOps...), append(inverse, upInverse...), append(notes, upNotes...)
		preview = mergePreview(preview, report)
	}
	for i := range unfreeze {
		undoes = append(undoes, i)
	}
	return &plan.Planned{Ops: append(freeze, ops...), Inverse: append(inverse, unfreeze...), Undoes: undoes,
		Notes: notes, Targets: targets, Preview: preview, Data: data}, nil
}

// renameSecret refuses a rename that takes a text known as a secret by its name out of that rule.
func renameSecret(it renameItem, nodes *pyjson.Object) error {
	node := box.Node(nodes, it.oldName)
	if node == nil {
		return nil
	}
	if _, hidden := node.Get(box.HiddenKey); !hidden || box.SecretSlot(it.newName, get(node, "t")) {
		return nil
	}
	return plan.ToolError("slot " + pyjson.StrRepr(it.oldName) + " of " + it.parentOrd + " holds a secret and the name " +
		pyjson.StrRepr(it.newName) + " does not say so: every tool would then show its value; keep a name that says it, or " +
		"rename it in Workbench")
}

// mergePreview is base with the keys of every object of more set on it: the dry-run report of the
// rename (nil when nothing is to report).
func mergePreview(base *pyjson.Object, more ...*pyjson.Object) *pyjson.Object {
	out := pyjson.NewObject()
	for _, o := range append([]*pyjson.Object{base}, more...) {
		if o == nil {
			continue
		}
		for _, k := range o.Keys() {
			v, _ := o.Get(k)
			out.Set(k, v)
		}
	}
	if len(out.Keys()) == 0 {
		return nil
	}
	return out
}

// renameCheck refuses a rename whose source is missing (or already renamed by an earlier item)
// or whose target is taken (by the station, or by an earlier item: twice).
func renameCheck(it renameItem, held map[string]bool, twice bool) error {
	if !held[it.oldName] {
		if _, renamed := held[it.oldName]; renamed {
			return plan.ToolError(pyjson.StrRepr(it.oldName) + " is renamed twice under " + it.parentOrd)
		}
		return plan.ToolError("component " + pyjson.StrRepr(it.oldName) + " not found under " + it.parentOrd)
	}
	if twice {
		return plan.ToolError(pyjson.StrRepr(it.newName) + " is requested twice under " + it.parentOrd)
	}
	if held[it.newName] {
		return plan.ToolError(pyjson.StrRepr(it.newName) + " already exists under " + it.parentOrd)
	}
	return nil
}

// renameOp is the BOX body of a RenameOp.
func renameOp(h any, oldName, newName string) *pyjson.Object {
	return obj("nm", "r", "h", h, "o", oldName, "n", newName)
}
