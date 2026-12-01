package writeops

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/ord"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/safety"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// CreateRole is n4_create_role: one add of a baja:Role under Services/RoleService with its enabled
// and permissions slots; the inverse removes the role under the name the station assigned. Its
// rollback is guarded in rollback_role.go.
var CreateRole = plan.Impl{ScopeCheck: roleScope, PlanWith: rolePlan, Inverse: roleInverse,
	Readback: roleReadback, Unapplied: roleUnapplied}

// createRoleTool is the tool whose rollback removes the role it created.
const createRoleTool = "n4_create_role"

// roleType is the type of the component the tool adds.
const roleType = "baja:Role"

type roleData struct {
	parentH     any
	children    map[string]bool // the RoleService's children when planned (roleUnapplied)
	enabled     bool
	permissions string // normalized
}

// roleScope admits the tool only when one --write-scope entry is exactly the RoleService: a broad
// scope (the whole station, Services) is not a decision to let roles be made.
func roleScope(s *ord.Scope, _ *pyjson.Object) error {
	if err := s.RequireAny(); err != nil {
		return err
	}
	if !s.HasExact(roleServiceOrd) {
		return &safety.Error{Msg: msgRoleScope}
	}
	return nil
}

func rolePlan(c plan.Client, args *pyjson.Object, _ *plan.State, sess *session.Session) (*plan.Planned, error) {
	nameArg, _ := args.Get("name")
	name, err := plan.Name("name", nameArg)
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(name, "admin") {
		return nil, plan.ToolError(fmt.Sprintf(msgRoleAdmin, pyjson.StrRepr(name)))
	}
	permissions, err := parsePermissions(str(args, "permissions"))
	if err != nil {
		return nil, err
	}
	enabled := true
	if v, given := args.Get("enabled"); given {
		enabled = pyjson.Truthy(v)
	}
	if permissions == superPermissions {
		if ok, why := sessionIsSuperuser(c, sess); !ok {
			return nil, plan.ToolError(fmt.Sprintf(msgPermsSuper, why))
		}
	}
	h, nodes, err := plan.Handle(c, roleServiceOrd, 1)
	if err != nil {
		return nil, err
	}
	if kind := pyjson.Str(get(box.Node(nodes, ""), "t")); kind != "" && !strings.HasSuffix(kind, "RoleService") {
		return nil, plan.ToolError(fmt.Sprintf(msgRoleService, kind))
	}
	data := roleData{parentH: h, children: childNames(nodes), enabled: enabled, permissions: permissions}
	if data.children[name] {
		return nil, plan.ToolError(fmt.Sprintf(msgRoleExists, pyjson.StrRepr(name)))
	}
	slots := []any{
		obj("nm", "p", "n", "enabled", "t", "baja:Boolean", "v", map[bool]string{true: "true", false: "false"}[enabled]),
		obj("nm", "p", "n", "permissions", "t", "baja:PermissionsMap", "v", permissions),
	}
	var notes []any
	switch given := strings.TrimSpace(str(args, "permissions")); {
	case permissions == superPermissions:
		notes = append(notes, noteRoleSuper)
	case permissions == "":
		notes = append(notes, noteRoleEmpty)
	case given != permissions:
		notes = append(notes, fmt.Sprintf(noteRoleNormalized, pyjson.StrRepr(permissions)))
	}
	targets := pyjson.NewObject()
	targets.Set(roleServiceOrd, h)
	return &plan.Planned{
		Ops:     []any{obj("nm", "a", "h", h, "n", name, "b", obj("nm", "p", "t", roleType, "s", slots))},
		Inverse: []any{obj("nm", "v", "h", h, "n", name)},
		Notes:   notes, Targets: targets, Data: data}, nil
}

// roleInverse removes the name the station answered, else the requested one.
func roleInverse(p *plan.Planned, replies []any) ([]any, error) {
	return removeAssigned(p.Data.(roleData).parentH, p, replies), nil
}

// roleReadback reloads the RoleService and compares the role's type, enabled and permissions, as
// strings, with what was asked.
func roleReadback(c plan.Client, _ *pyjson.Object, p *plan.Planned, replies, inverse []any) (any, any, any, string, error) {
	nn := get(inverse[0].(*pyjson.Object), "n")
	d := p.Data.(roleData)
	requested := obj("name", nn, "type", roleType, "enabled", d.enabled, "permissions", d.permissions)
	nodes, err := c.LoadTree(roleServiceOrd, 2, box.LoadOptions{})
	if err != nil {
		return nil, nil, nil, "", err
	}
	var observed any
	if name, ok := nn.(string); ok {
		if typ, enabled, permissions, found := roleSettings(nodes, name); found {
			observed = obj("name", nn, "type", typ, "enabled", enabled, "permissions", permissions)
		}
	}
	accepted, err := first(replies[0])
	if err != nil {
		return nil, nil, nil, "", err
	}
	return requested, accepted, observed, verdict(observed, requested), nil
}

// roleUnapplied is the read-back after the station refused the add: true when the RoleService has
// no child it did not have when planned.
func roleUnapplied(c plan.Client, _ *pyjson.Object, p *plan.Planned) (bool, error) {
	_, nodes, err := plan.Handle(c, roleServiceOrd, 1)
	if err != nil {
		return false, err
	}
	before := p.Data.(roleData).children
	for name := range childNames(nodes) {
		if !before[name] {
			return false, nil
		}
	}
	return true, nil
}
