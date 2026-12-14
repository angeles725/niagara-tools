package readtools

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_users_audit permissions_on (#1273): per user, the permissions on a given component beside those on the user's
// own object, a reading of BUser.getPermissionsFor from reads the audit already makes (the user's roles, each role's
// permissions map) and the applied category masks. It is not a login and not a test write.

const (
	permLetters   = "rwiRWI" // operator read, write, invoke; admin read, write, invoke
	userServiceAt = "/Services/UserService"
	permBasis     = "A reading of the algorithm of BUser.getPermissionsFor from the roles of each user, their permissions maps and " +
		"the category masks the station answered, not a login and not a test write."
)

// permNotApplied are the rules of getPermissionsFor this reading leaves out.
var permNotApplied = []any{
	"app-provided permission maps, used when a user is not a super user inside an app",
	"a forced credential reset (the user would get only operator read on the space and none elsewhere)",
	"operator read from a descendant: a component with no operator read but a descendant with any permission gets operator read",
	"write bits removed on a super user's own account for a user who is not a super user",
	"whether the account is enabled, locked out or expired: the bits are those of its roles",
}

// permView is the permissions_on option of one call: the target and its mask, and the walker of masks.
type permView struct {
	w          *maskWalker
	target     string
	targetMask appliedMask
	userMask   appliedMask // what a user object with no mask of its own takes: the UserService's
	notes      []any
	badRoles   map[string]bool
}

// permissionsOrd is the permissions_on option of args, "" when the call did not ask, checked before any read.
func permissionsOrd(args *pyjson.Object) (string, error) {
	text := strArg(args, "permissions_on", "")
	if _, err := bql.BaseSlot(text); text != "" && err != nil {
		return "", toolError("permissions_on must be a station slot ORD such as station:|slot:/Drivers/Plant: %s", err.Error())
	}
	return text, nil
}

// newPermView is the view of the permissions_on ORD text, nil when there is none; nodes is the UserService load.
func (t *Tools) newPermView(text string, nodes *pyjson.Object) (*permView, error) {
	if text == "" {
		return nil, nil
	}
	return t.buildPermView(text, nodes)
}

func (t *Tools) buildPermView(text string, nodes *pyjson.Object) (*permView, error) {
	path, _ := bql.BaseSlot(text)
	p := &permView{w: newMaskWalker(t), target: text, badRoles: map[string]bool{}}
	p.w.own[userServiceAt] = maskOfNode(box.Node(nodes, "")) // the UserService load already holds its slots and its users' slots
	var err error
	if p.targetMask, err = p.w.appliedAt(path); err != nil {
		return nil, err
	}
	if p.userMask, err = p.w.appliedAt(userServiceAt); err != nil {
		return nil, err
	}
	for _, m := range []appliedMask{p.targetMask, p.userMask} {
		if m.cats == nil {
			p.notes = append(p.notes, "permissions are null where no category mask is known: "+m.why)
		}
	}
	return p, nil
}

// apply adds the three permission fields to a user's entry; node is the user's load node.
func (p *permView) apply(entry *pyjson.Object, name string, node *pyjson.Object, roles roleView) {
	own, user := maskOfNode(node), p.userMask
	if own.why != "" {
		user = appliedMask{why: fmt.Sprintf("the category mask of %s/%s %s", userServiceAt, name, own.why)}
		p.notes = append(p.notes, "permissions on the user object of "+name+" are null: "+user.why)
	} else if len(own.cats) > 0 {
		user = appliedMask{cats: own.cats, from: userServiceAt + "/" + name}
	}
	names := rolesOf(entry)
	onTarget, ok1 := p.bits(roles, names, p.targetMask)
	onUser, ok2 := p.bits(roles, names, user)
	entry.Set("permissions_on_target", nilUnless(onTarget, ok1))
	entry.Set("permissions_on_user_object", nilUnless(onUser, ok2))
	entry.Set("differs", nilUnless(onTarget != onUser, ok1 && ok2))
}

func nilUnless(v any, ok bool) any {
	if !ok {
		return nil
	}
	return v
}

// rolesOf are the role names of a user entry built by auditUser.
func rolesOf(entry *pyjson.Object) []string {
	var out []string
	if list, ok := get(entry, "roles").([]any); ok {
		for _, r := range list {
			out = append(out, pyjson.Str(r))
		}
	}
	return out
}

// bits are the letters the roles grant on a component of mask, in station order; false when they cannot be told.
func (p *permView) bits(roles roleView, names []string, mask appliedMask) (string, bool) {
	if !roles.read || mask.cats == nil {
		return "", false
	}
	have := map[rune]bool{}
	for _, name := range names {
		r, resolves := roles.maps[name]
		switch {
		case !resolves || !r.enabled && !roles.admin[name]:
			continue // an unknown or disabled role grants nothing
		case roles.admin[name]:
			return permLetters, true
		case r.bad:
			p.badRoles[name] = true
			return "", false
		}
		for _, cat := range mask.cats {
			for _, l := range r.byCategory[cat] {
				have[l] = true
			}
		}
	}
	var out strings.Builder
	for _, l := range permLetters {
		if have[l] {
			out.WriteRune(l)
		}
	}
	return out.String(), true
}

// addTo puts the permissions_on object in the reply and the view's notes in the reply's notes.
func (p *permView) addTo(reply *pyjson.Object, notes []any) {
	for name := range p.badRoles {
		notes = append(notes, "the permissions map of role "+name+" could not be read: permissions of the users holding it are null")
	}
	reply.Set("notes", append(notes, p.notes...))
	reply.Set("permissions_on", obj("ord", p.target, "applied_category_mask", maskOut(p.targetMask), "mask_from", fromOut(p.targetMask),
		"user_objects", obj("category_mask", maskOut(p.userMask), "mask_from", fromOut(p.userMask)),
		"basis", permBasis, "not_applied", permNotApplied))
}

func maskOut(m appliedMask) any {
	if m.cats == nil {
		return nil
	}
	out := make([]any, len(m.cats))
	for i, c := range m.cats {
		out[i] = c
	}
	return out
}

func fromOut(m appliedMask) any {
	if m.cats == nil {
		return nil
	}
	return m.from
}
