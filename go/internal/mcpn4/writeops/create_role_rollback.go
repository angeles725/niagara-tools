package writeops

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// roleRollbackGuard refuses the rollback of an n4_create_role batch (its view, its single remove
// op and its recorded targets) when removing the role would change what other accounts hold: a
// user lists it in roles, or it is the only role that grants super. Later batches on the role are
// refused by laterWork. Any other batch passes. What the station holds now decides, not the journal.
func roleRollbackGuard(c plan.Client, view *pyjson.Object, ops []any, targets *pyjson.Object) error {
	if get(view, "tool") != createRoleTool || len(ops) != 1 {
		return nil
	}
	remove := ops[0].(*pyjson.Object)
	name, _ := get(remove, "n").(string)
	if get(remove, "nm") != "v" || name == "" || ordOf(targets, get(remove, "h")) != roleServiceOrd {
		return nil
	}
	roles, _, err := readRoles(c)
	if err != nil {
		return plan.ToolError(fmt.Sprintf(msgRoleUnread, pyjson.StrRepr(name), roleServiceOrd, err.Error()))
	}
	grants, there := roles[name]
	if !there {
		return nil // already gone: the remove reports it
	}
	users, err := readUserRoles(c)
	if err != nil {
		return plan.ToolError(fmt.Sprintf(msgRoleUnread, pyjson.StrRepr(name), userServiceOrd, err.Error()))
	}
	if holders := roleHolders(users, name); len(holders) > 0 {
		return plan.ToolError(fmt.Sprintf(msgRoleHeld, pyjson.StrRepr(name), strings.Join(holders, ", ")))
	}
	if grants {
		for other, g := range roles {
			if g && other != name {
				return nil
			}
		}
		return plan.ToolError(fmt.Sprintf(msgRoleLastSuper, pyjson.StrRepr(name)))
	}
	return nil
}
