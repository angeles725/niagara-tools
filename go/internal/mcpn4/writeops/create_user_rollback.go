package writeops

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// userRollbackGuard refuses the rollback of an n4_create_user batch (its view, its single remove op
// and its recorded targets) when the user no longer reads as the batch made it, or when removing it
// would remove the last user that holds a role that grants super (the station refuses that too).
// Later batches on the user are refused by laterWork. Any other batch passes. What the station
// holds now decides, not the journal.
func userRollbackGuard(c plan.Client, view *pyjson.Object, ops []any, targets *pyjson.Object) error {
	if get(view, "tool") != createUserTool || len(ops) != 1 {
		return nil
	}
	remove := ops[0].(*pyjson.Object)
	name, _ := get(remove, "n").(string)
	if get(remove, "nm") != "v" || name == "" || ordOf(targets, get(remove, "h")) != userServiceOrd {
		return nil
	}
	shown := pyjson.StrRepr(name)
	nodes, err := c.LoadTree(userServiceOrd, 2, box.LoadOptions{})
	if err != nil {
		return plan.ToolError(fmt.Sprintf(msgUserUnread, shown, userServiceOrd, err.Error()))
	}
	now, there := userSettings(nodes, name)
	if !there {
		return nil // already gone: the remove reports it
	}
	if changed := userChanged(view, now); len(changed) > 0 {
		return plan.ToolError(fmt.Sprintf(msgUserChanged, shown, pyjson.Str(get(view, "batch_id")), strings.Join(changed, ", ")))
	}
	roles, _, err := readRoles(c)
	if err != nil {
		return plan.ToolError(fmt.Sprintf(msgUserUnread, shown, roleServiceOrd, err.Error()))
	}
	users, err := readUserRoles(c)
	if err != nil {
		return plan.ToolError(fmt.Sprintf(msgUserUnread, shown, userServiceOrd, err.Error()))
	}
	if !holdsSuper(users[name], roles) {
		return nil
	}
	for other, held := range users {
		if other != name && holdsSuper(held, roles) {
			return nil
		}
	}
	return plan.ToolError(fmt.Sprintf(msgUserLastSuper, shown))
}

// holdsSuper is whether one of the role ids grants super.
func holdsSuper(held []string, roles roleView) bool {
	for _, r := range held {
		if roles[r] {
			return true
		}
	}
	return false
}

// userChanged are the slots of the user that no longer hold what the batch wrote (its add op's body
// and its enable op), by name. A batch that did not complete may have left the user disabled.
func userChanged(view *pyjson.Object, now userSlots) []string {
	ops, _ := get(view, "ops").([]any)
	if len(ops) == 0 {
		return nil
	}
	add, _ := ops[0].(*pyjson.Object)
	body, _ := get(add, "b").(*pyjson.Object)
	slots, _ := get(body, "s").([]any)
	wrote := map[string]string{}
	for _, s := range slots {
		if slot, ok := s.(*pyjson.Object); ok {
			wrote[pyjson.Str(get(slot, "n"))] = pyjson.Str(get(slot, "v"))
		}
	}
	var changed []string
	if v, ok := wrote["fullName"]; ok && v != now.fullName {
		changed = append(changed, "fullName")
	}
	if v, ok := wrote["authenticationSchemeName"]; ok && v != now.scheme {
		changed = append(changed, "authenticationSchemeName")
	}
	if v, ok := wrote["roles"]; ok && !reflect.DeepEqual(splitRoleSlots(v), now.roles) {
		changed = append(changed, "roles")
	}
	enabled := false // the add op left it disabled; the enable op is the last op, when there is one
	if last, _ := ops[len(ops)-1].(*pyjson.Object); len(ops) > 1 && strings.HasSuffix(pyjson.Str(get(last, "n")), "/enabled") {
		enabled = true
	}
	if completed := get(view, "state") == "completed"; now.enabled != enabled && (completed || now.enabled) {
		changed = append(changed, "enabled")
	}
	return changed
}
