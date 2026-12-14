package readtools

import (
	"fmt"
	"math"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_users_audit (station-audits S14): the station's user accounts, their roles, last login and
// the accounts nobody uses, read-only and without a credential. One load of the UserService (its
// users and their slots, two levels: the authenticator's own slots are not loaded), one of the
// RoleService, one fixed query of the SecurityHistory login records and, per user, two loads for
// password aging and sessions (users_policy.go).

// The services the audit reads (BUserService and BRoleService live under Services).
const (
	userServiceOrd = "station:|slot:/Services/UserService"
	roleServiceOrd = "station:|slot:/Services/RoleService"
)

// Defaults and bounds of n4_users_audit.
const (
	usersDefaultUnusedDays = 90
	usersDefaultMax        = 500
	usersLoginRecords      = 10000 // newest login records read
	usersTimeout           = 60
)

// Notes of the reply, as data.
const (
	noteNoRoles   = "role_resolves and admin_role are null: the RoleService %s could not be read: %s"
	noteNoLogins  = "last login unavailable: the security history %s could not be read: %s"
	noteNoRecords = "last login unavailable: no login records in %s"
	notePartial   = "only the newest %d login records were read (back to %s): a user with no login among them " +
		"has last_login null and no_recorded_login means no login since then"
	noteTruncated = "only the first %d of %d users are audited (max_users)"
)

// UsersAudit is n4_users_audit.
func (t *Tools) UsersAudit(args *pyjson.Object) (*pyjson.Object, error) {
	out, rows, err := t.usersAuditRead(args)
	if err != nil {
		return nil, err
	}
	t.recordRead("n4_users_audit", "", args, rows)
	return out, nil
}

// usersAuditRead is the read of n4_users_audit and the users it audited; it records nothing, so that
// n4_commissioning_report runs it inside its own read.
func (t *Tools) usersAuditRead(args *pyjson.Object) (*pyjson.Object, int, error) {
	unusedDays, maxUsers := intArg(args, "unused_days", usersDefaultUnusedDays), intArg(args, "max_users", usersDefaultMax)
	permOrd, err := permissionsOrd(args)
	if err != nil {
		return nil, 0, err
	}
	start := t.Ctx.Clock()
	nodes, err := t.Ctx.Session.Client.(Client).LoadTree(userServiceOrd, 2, box.LoadOptions{})
	if err != nil {
		return nil, 0, err
	}
	names := []string{}
	for _, name := range box.Children(nodes, "").Keys() {
		if userTypes[pyjson.Str(get(box.Node(nodes, name), "t"))] {
			names = append(names, name)
		}
	}
	notes := []any{}
	if len(names) > maxUsers {
		notes = append(notes, fmt.Sprintf(noteTruncated, maxUsers, len(names)))
	}
	roles, note, err := t.usersRoles()
	if err != nil {
		return nil, 0, err
	}
	if note != "" {
		notes = append(notes, note)
	}
	logins, note, err := t.usersLogins()
	if err != nil {
		return nil, 0, err
	}
	if note != "" {
		notes = append(notes, note)
	}
	policies, pnotes, err := t.usersPolicies(nodes, names[:min(len(names), maxUsers)])
	if err != nil {
		return nil, 0, err
	}
	notes = append(notes, pnotes...)
	perms, err := t.newPermView(permOrd, nodes)
	if err != nil {
		return nil, 0, err
	}
	now := bql.Now()
	users, unused, read := []any{}, []any{}, []userSlots{}
	counts := map[string]int{}
	for i, name := range names {
		if i == maxUsers {
			break
		}
		slots := readUserSlots(box.Children(nodes, name))
		read = append(read, slots)
		entry, isUnused := auditUser(name, slots, roles, logins, now, unusedDays)
		applyPolicy(entry, policies[name])
		if perms != nil {
			perms.apply(entry, name, box.Node(nodes, name), roles)
		}
		users = append(users, entry)
		if isUnused {
			unused = append(unused, obj("user", name, "last_login", get(entry, "last_login")))
		}
		for _, f := range get(entry, "flags").([]any) {
			counts[f.(string)]++
		}
	}
	countObj := obj("users", len(users))
	for _, f := range []string{flagDisabled, flagExpired, flagLocked, flagNever, flagUnused, flagAdmin, flagUnknown, flagNeverExpires, flagLogoffOff} {
		countObj.Set(f, counts[f])
	}
	var since any
	if !logins.oldest.IsZero() {
		since = logins.since
	}
	reply := obj("users", users, "unused", unused, "unused_days", unusedDays, "logins_since", since, "counts", countObj,
		"masked_slots", maskedUnion(read), "notes", notes, "truncated", len(names) > maxUsers,
		"elapsed_ms", int(math.RoundToEven((t.Ctx.Clock()-start)*1000)))
	if perms != nil {
		perms.addTo(reply, notes)
	}
	return reply, len(users), nil
}

// usersRoles loads the RoleService one level of roles and their slots; a failed load is a note.
func (t *Tools) usersRoles() (roleView, string, error) {
	nodes, err := t.Ctx.Session.Client.(Client).LoadTree(roleServiceOrd, 2, box.LoadOptions{})
	if err != nil {
		if failsCall(err) {
			return roleView{}, "", err
		}
		return roleView{}, fmt.Sprintf(noteNoRoles, roleServiceOrd, err.Error()), nil
	}
	view := roleView{read: true, admin: map[string]bool{}, maps: map[string]roleMap{}}
	for _, name := range box.Children(nodes, "").Keys() {
		kind := pyjson.Str(get(box.Node(nodes, name), "t"))
		if !strings.HasSuffix(kind, "Role") {
			continue
		}
		kids := box.Children(nodes, name)
		view.admin[name] = kind == "baja:AdminRole" || box.ChildValue(kids, "enabled", "true") != "false" &&
			box.ChildValue(kids, "permissions", "") == "super"
		view.maps[name] = readRoleMap(kids)
	}
	return view, "", nil
}
