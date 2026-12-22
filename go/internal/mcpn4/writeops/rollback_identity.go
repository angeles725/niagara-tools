package writeops

import (
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// sameThings refuses a rollback whose removes or renames would act on anything but what the batch
// made (issue #1818): made is the recorded identity per op. It returns the names of the ops whose
// identity was not recorded, which run by name as before.
func sameThings(c plan.Client, targets *pyjson.Object, ops, made []any) (unrecorded []any, err error) {
	var now []any
	if slices.ContainsFunc(made, func(id any) bool { return id != nil }) { // else an old line: nothing to load
		if now, err = plan.Identities(c, targets, ops); err != nil {
			return nil, err
		}
	}
	for i, e := range ops {
		op := e.(*pyjson.Object)
		name := get(op, "n")
		switch get(op, "nm") {
		case "v":
		case "r":
			name = get(op, "o")
		default:
			continue
		}
		path := strings.TrimSuffix(ordOf(targets, get(op, "h")), "/") + "/" + pyjson.Str(name)
		why := ""
		switch {
		case i >= len(made) || made[i] == nil:
			unrecorded = append(unrecorded, path)
		case now[i] == nil:
			why = " is gone"
		case !box.PyEqual(now[i], made[i]):
			tool := "n4_remove_component (n4_set_tags for a tag)"
			if get(op, "nm") == "r" {
				tool = "n4_rename_component"
			}
			why = " is not what the batch made: another component or slot has that name now (if this is the one " +
				"you mean, use " + tool + ")"
		}
		if why != "" {
			return nil, plan.ToolError(path + why + "; refusing the whole rollback, nothing was changed")
		}
	}
	return unrecorded, nil
}

// identitiesOf is the identity the batch recorded for each of removes, found in its inverse by
// parent handle and name.
func identitiesOf(view *pyjson.Object, removes []any) []any {
	ids, _ := get(view, "identities").([]any)
	inverse, _ := get(view, "inverse").([]any)
	out := make([]any, len(removes))
	for i, r := range removes {
		for j, e := range inverse {
			op, ok := e.(*pyjson.Object)
			if ok && j < len(ids) && box.PyEqual(get(op, "h"), get(asObj(r), "h")) && box.PyEqual(get(op, "n"), get(asObj(r), "n")) {
				out[i] = ids[j]
			}
		}
	}
	return out
}

// sayUnidentified names in the dry run and in the reply what a rollback cannot check, outside the
// hashed plan.
func sayUnidentified(p *plan.Planned, unrecorded []any) {
	if len(unrecorded) == 0 {
		return
	}
	p.ReplyKeys = obj("identity_not_recorded", unrecorded)
	p.Preview = p.ReplyKeys
}
