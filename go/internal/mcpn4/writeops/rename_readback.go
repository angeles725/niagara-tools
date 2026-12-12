package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// renameReadback loads each parent again: verified only when every new name is present and every
// old name is gone; observed lists, per item, the names the parent holds.
func renameReadback(c plan.Client, _ *pyjson.Object, p *plan.Planned, replies, _ []any) (any, any, any, string, error) {
	data := p.Data.(renameData)
	items, frozen := data.items, data.frozen
	verdict, requested, observed := "verified", []any{}, []any{}
	for _, it := range items {
		_, nodes, err := plan.Handle(c, it.parentOrd, 1)
		if err != nil {
			return fail(err)
		}
		held := childNames(nodes)
		requested = append(requested, obj("parent_ord", it.parentOrd, "name", it.newName))
		observed = append(observed, obj("parent_ord", it.parentOrd, "new_name_present", held[it.newName],
			"old_name_present", held[it.oldName], "old_name", it.oldName))
		if !held[it.newName] || held[it.oldName] {
			verdict = "mismatch"
		}
	}
	frozenReq, frozenObs, verdict, err := freezeReadback(c, frozen, verdict)
	if err != nil {
		return fail(err)
	}
	requested, observed = append(requested, frozenReq...), append(observed, frozenObs...)
	updReq, updObs, verdict, err := updateReadback(c, data.update, verdict)
	if err != nil {
		return fail(err)
	}
	requested, observed = append(requested, updReq...), append(observed, updObs...)
	return requested, replies, observed, verdict, nil
}

// renamedBack is the rollback read-back of a RenameOp: the name it restores ("n") is on the
// parent again and the name it undoes ("o") is gone.
func renamedBack(nodes, op *pyjson.Object) (bool, error) {
	back, err := contains(nodes, get(op, "n"))
	if err != nil {
		return false, err
	}
	still, err := contains(nodes, get(op, "o"))
	return back && !still, err
}
