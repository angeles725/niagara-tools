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

// The services n4_create_role reads and writes (BRoleService and BUserService live under Services).
const (
	roleServiceOrd = "station:|slot:/Services/RoleService"
	userServiceOrd = "station:|slot:/Services/UserService"
)

// roleView is the roles of the RoleService: each role's name and whether it grants every permission
// (baja:AdminRole, or an enabled role whose permissions map is "super": the rule n4_users_audit
// applies to a user's roles).
type roleView map[string]bool

// readRoles loads the RoleService two levels deep and returns its roles and its own type.
func readRoles(c plan.Client) (roleView, string, error) {
	nodes, err := c.LoadTree(roleServiceOrd, 2, box.LoadOptions{})
	if err != nil {
		return nil, "", err
	}
	view := roleView{}
	for _, name := range box.Children(nodes, "").Keys() {
		node := box.Node(nodes, name)
		kind := pyjson.Str(get(node, "t"))
		if strings.HasSuffix(kind, "Role") {
			view[name] = grantsSuper(kind, box.Children(nodes, name))
		}
	}
	return view, pyjson.Str(get(box.Node(nodes, ""), "t")), nil
}

// grantsSuper is whether a role gives every permission: baja:AdminRole, or a role not disabled
// whose permissions map is "super".
func grantsSuper(kind string, kids *pyjson.Object) bool {
	return kind == "baja:AdminRole" || !strings.EqualFold(pyjson.Str(box.ChildValue(kids, "enabled", "true")), "false") &&
		pyjson.Str(box.ChildValue(kids, "permissions", "")) == superPermissions
}

// readUserRoles loads the UserService two levels deep (a user's own slots, never its
// authenticator) and returns, per component that has a roles slot, the role names it lists
// (comma-separated, SlotPath-escaped). Only the roles slot is read.
func readUserRoles(c plan.Client) (map[string][]string, error) {
	nodes, err := c.LoadTree(userServiceOrd, 2, box.LoadOptions{})
	if err != nil {
		return nil, err
	}
	users := map[string][]string{}
	for _, name := range box.Children(nodes, "").Keys() {
		kids := box.Children(nodes, name)
		if box.Node(kids, "roles") == nil {
			users[name] = nil
			continue
		}
		var roles []string
		for _, r := range strings.Split(pyjson.Str(box.ChildValue(kids, "roles", "")), ",") {
			if r = strings.TrimSpace(r); r != "" {
				roles = append(roles, unescapeSlot(r))
			}
		}
		users[name] = roles
	}
	return users, nil
}

// roleHolders are the users (sorted) that list role in their roles.
func roleHolders(users map[string][]string, role string) []string {
	var out []string
	for name, roles := range users {
		for _, r := range roles {
			if r == role {
				out = append(out, name)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}

// sessionRoles is the roles the session's user holds now (as ids, unescaped), from the user
// service; why says what could not be read when it is not "".
func sessionRoles(c plan.Client, sess *session.Session) (roles []string, why string) {
	if sess.User == "" {
		return nil, "the session's user name is not known, so its roles cannot be read"
	}
	users, err := readUserRoles(c)
	if err != nil {
		return nil, "the user service could not be read (" + err.Error() + ")"
	}
	roles, ok := users[sess.User]
	if !ok {
		for name, r := range users { // a login name is not case sensitive on every station
			if strings.EqualFold(name, sess.User) {
				roles, ok = r, true
			}
		}
	}
	if !ok {
		return nil, "the session's user was not found under the user service"
	}
	return roles, ""
}

// sessionIsSuperuser is whether the session's user holds a role that grants super, from what the
// station says now; the second result says why not when it is false and could not be shown.
func sessionIsSuperuser(c plan.Client, sess *session.Session) (bool, string) {
	roles, why := sessionRoles(c, sess)
	if why != "" {
		return false, why
	}
	view, _, err := readRoles(c)
	if err != nil {
		return false, "the role service could not be read (" + err.Error() + ")"
	}
	for _, r := range roles {
		if view[r] {
			return true, ""
		}
	}
	return false, "the session user holds no role that grants super"
}

// roleSettings are the enabled and permissions slots of the role named name as the station
// holds them, a slot the load omits at its default (enabled true, permissions empty); false when
// the role is not there.
func roleSettings(nodes *pyjson.Object, name string) (typ string, enabled bool, permissions string, found bool) {
	node := box.Node(nodes, name)
	if node == nil {
		return "", false, "", false
	}
	kids := box.Children(nodes, name)
	enabled = !strings.EqualFold(fmt.Sprint(box.ChildValue(kids, "enabled", "true")), "false")
	return pyjson.Str(get(node, "t")), enabled, pyjson.Str(box.ChildValue(kids, "permissions", "")), true
}
