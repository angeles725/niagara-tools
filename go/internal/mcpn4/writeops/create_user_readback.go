package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// userView is the slots the read-back compares, as an object. The roles are sorted; the password is
// never part of it: a BOX read of a baja:Password is its default instance, so no compare is meaningful.
func userView(name any, u userSlots) *pyjson.Object {
	roles := make([]any, len(u.roles))
	for i, r := range u.roles {
		roles[i] = r
	}
	return obj("name", name, "type", u.typ, "fullName", u.fullName, "enabled", u.enabled, "roles", roles,
		"authenticationSchemeName", u.scheme)
}

// userReadback reloads the UserService (never the authenticator) and compares the user's type,
// fullName, enabled, roles and authenticationSchemeName with what was asked. The reply says the
// password was not read back, names whether the roles resolve and grant super, and, when asked and
// verified, makes the one login check.
func userReadback(c plan.Client, _ *pyjson.Object, p *plan.Planned, replies, inverse []any) (any, any, any, string, error) {
	nn := get(inverse[0].(*pyjson.Object), "n")
	d := p.Data.(userData)
	requested := userView(nn, d.want)
	nodes, err := c.LoadTree(userServiceOrd, 2, box.LoadOptions{})
	if err != nil {
		return nil, nil, nil, "", err
	}
	var observed any
	if name, ok := nn.(string); ok {
		if u, found := userSettings(nodes, name); found {
			observed = userView(nn, u)
		}
	}
	accepted, err := first(replies[0])
	if err != nil {
		return nil, nil, nil, "", err
	}
	verdicted := verdict(observed, requested)
	if o, ok := observed.(*pyjson.Object); ok {
		o.Set("password", "not read back")
		o.Set("admin_role", d.admin)
		if d.login != nil {
			result := "not_run"
			if verdicted == "verified" {
				result = d.login(pyjson.Str(nn))
			}
			o.Set("login_check", result)
		}
	}
	return requested, accepted, observed, verdicted, nil
}

// userUnapplied is the read-back after the station refused the add: true when the UserService has
// no child it did not have when planned.
func userUnapplied(c plan.Client, _ *pyjson.Object, p *plan.Planned) (bool, error) {
	_, nodes, err := plan.Handle(c, userServiceOrd, 1)
	if err != nil {
		return false, err
	}
	before := p.Data.(userData).children
	for name := range childNames(nodes) {
		if !before[name] {
			return false, nil
		}
	}
	return true, nil
}
