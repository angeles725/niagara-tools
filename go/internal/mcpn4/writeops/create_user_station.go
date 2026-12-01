package writeops

import (
	"fmt"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// schemesOrd holds the authentication schemes a user may name in authenticationSchemeName.
const schemesOrd = "station:|slot:/Services/AuthenticationService/authenticationSchemes"

// defaultScheme is BUser's authenticationSchemeName default (a station's stock digest scheme).
const defaultScheme = "DigestScheme"

// resolveRoles checks the role ids a user is to hold and returns them as the station stores them
// (the slot names the roles slot lists, comma-separated) and whether one of them grants super:
// each id is an enabled role under the role service, and unless the session user is a superuser it
// is a role the session user holds (the station's own rule, BUser.checkRoleChange).
func resolveRoles(c plan.Client, sess *session.Session, ids []string) (slots []string, super bool, err error) {
	if len(ids) == 0 {
		return nil, false, nil
	}
	view, _, err := readRoles(c)
	if err != nil {
		return nil, false, plan.ToolError("Services/RoleService could not be read (" + err.Error() + "), so the roles are unknown")
	}
	enabled, err := readRoleEnabled(c)
	if err != nil {
		return nil, false, plan.ToolError("Services/RoleService could not be read (" + err.Error() + "), so the roles are unknown")
	}
	byID := map[string]string{} // role id -> the slot name the station stores it under
	var known []string
	for slot := range view {
		byID[unescapeSlot(slot)] = slot
		known = append(known, unescapeSlot(slot))
	}
	sort.Strings(known)
	for _, id := range ids {
		slot, ok := byID[id]
		switch {
		case !ok:
			return nil, false, plan.ToolError(fmt.Sprintf(msgUserNoRole, pyjson.StrRepr(id), strings.Join(known, ", ")))
		case !enabled[slot]:
			return nil, false, plan.ToolError(fmt.Sprintf(msgUserRoleOff, pyjson.StrRepr(id)))
		}
		slots, super = append(slots, slot), super || view[slot]
	}
	if ok, _ := sessionIsSuperuser(c, sess); ok {
		return slots, super, nil
	}
	held, why := sessionRoles(c, sess)
	if why != "" {
		return nil, false, plan.ToolError(fmt.Sprintf(msgUserHeldWhy, strings.Join(quoted(ids), ", "), why))
	}
	mine := map[string]bool{}
	for _, r := range held {
		mine[r] = true
	}
	var missing []string
	for _, id := range ids {
		if !mine[id] {
			missing = append(missing, pyjson.StrRepr(id))
		}
	}
	if len(missing) > 0 {
		return nil, false, plan.ToolError(fmt.Sprintf(msgUserNotHeld, strings.Join(missing, ", ")))
	}
	return slots, super, nil
}

func quoted(ids []string) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = pyjson.StrRepr(id)
	}
	return out
}

// readRoleEnabled is whether each role of the role service is enabled (a role the load omits
// enabled at its default, true).
func readRoleEnabled(c plan.Client) (map[string]bool, error) {
	nodes, err := c.LoadTree(roleServiceOrd, 2, box.LoadOptions{})
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, name := range box.Children(nodes, "").Keys() {
		if _, enabled, _, found := roleSettings(nodes, name); found {
			out[name] = enabled
		}
	}
	return out, nil
}

// readScheme checks that name is a password scheme under the authentication service and returns
// its type and the password strength rule it holds (its slots the load omits are at their
// defaults). A scheme without globalPasswordConfiguration is not a password scheme.
func readScheme(c plan.Client, name string) (kind string, rule strengthRule, err error) {
	nodes, err := c.LoadTree(schemesOrd, 4, box.LoadOptions{})
	if err != nil {
		return "", rule, plan.ToolError(fmt.Sprintf(msgUserSchemeRead, err.Error()))
	}
	names := box.Children(nodes, "").Keys()
	node := box.Node(nodes, name)
	if node == nil {
		sort.Strings(names)
		return "", rule, plan.ToolError(fmt.Sprintf(msgUserSchemes, pyjson.StrRepr(name), strings.Join(names, ", ")))
	}
	kind = pyjson.Str(get(node, "t"))
	if box.Node(nodes, name+"/globalPasswordConfiguration") == nil {
		return kind, rule, plan.ToolError(fmt.Sprintf(msgUserNotPwScheme, pyjson.StrRepr(name), pyjson.StrRepr(kind)))
	}
	rule, err = parseStrength(box.Children(nodes, name+"/globalPasswordConfiguration/passwordStrength"))
	if err != nil {
		return kind, rule, plan.ToolError(fmt.Sprintf(msgUserRuleRead, pyjson.StrRepr(name), err.Error()))
	}
	return kind, rule, nil
}

// userSlots are the slots of a user the read-back and the rollback compare, as the station holds
// them (a slot the load omits is at its default: enabled true, scheme DigestScheme, no roles).
type userSlots struct {
	typ, fullName, scheme string
	enabled               bool
	roles                 []string // the role ids, sorted
}

// userSettings is the user name's slots in nodes (UserService loaded two deep); false when it is
// not there. The authenticator is only named: its slots are never read.
func userSettings(nodes *pyjson.Object, name string) (userSlots, bool) {
	node := box.Node(nodes, name)
	if node == nil {
		return userSlots{}, false
	}
	kids := box.Children(nodes, name)
	u := userSlots{typ: pyjson.Str(get(node, "t")),
		fullName: pyjson.Str(box.ChildValue(kids, "fullName", "")),
		scheme:   pyjson.Str(box.ChildValue(kids, "authenticationSchemeName", defaultScheme)),
		enabled:  !strings.EqualFold(fmt.Sprint(box.ChildValue(kids, "enabled", "true")), "false")}
	u.roles = splitRoleSlots(pyjson.Str(box.ChildValue(kids, "roles", "")))
	return u, true
}

// splitRoleSlots is the role ids of a roles slot text (comma-separated, SlotPath-escaped), sorted.
func splitRoleSlots(text string) []string {
	roles := []string{}
	for _, r := range strings.Split(text, ",") {
		if r = strings.TrimSpace(r); r != "" {
			roles = append(roles, unescapeSlot(r))
		}
	}
	sort.Strings(roles)
	return roles
}
