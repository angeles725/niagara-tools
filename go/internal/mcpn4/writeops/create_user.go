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

// CreateUser is n4_create_user: a baja:User under Services/UserService added disabled with a flat
// body, its password set from an operator-approved source, then enabled; the inverse removes the
// user. The password is never an argument and is never shown, journaled or audited: the plan carries
// a placeholder and the batch sends the value in its place (plan.Impl.Wire). Its rollback is guarded
// in create_user_rollback.go.
var CreateUser = plan.Impl{ScopeCheck: userScope, PlanWith: userPlan, Inverse: userInverse, Readback: userReadback,
	Unapplied: userUnapplied, Wire: userWire, Halt: userHalt, Partial: userPartial}

// createUserTool is the tool whose rollback removes the user it created.
const createUserTool = "n4_create_user"

// The types the tool adds and sets.
const (
	userType     = "baja:User"
	passwordType = "baja:Password"
)

type userData struct {
	parentH  any
	children map[string]bool // the UserService's children when planned (userUnapplied)
	want     userSlots       // what the read-back expects, enabled as the batch ends
	admin    bool            // a role of the user grants super
	login    func(user string) string
}

// userScope admits the tool only when one --write-scope entry is exactly the UserService: a broad
// scope (the whole station, Services) is not a decision to let accounts be made.
func userScope(s *ord.Scope, _ *pyjson.Object) error {
	if err := s.RequireAny(); err != nil {
		return err
	}
	if !s.HasExact(userServiceOrd) {
		return &safety.Error{Msg: msgUserScope}
	}
	return nil
}

// userPlan is the reads of the plan, in the order of the issue: the password source is configured,
// the transport is https and the certificate is verified (or the operator allowed otherwise), the name is free, the roles resolve and may be granted, the scheme is a
// password scheme, then the password is read and tested against the scheme's strength rule. Only
// then are ops built; the password goes into the plan as its fingerprint (the hash) and the
// engine's Secret, never as text.
func userPlan(c plan.Client, args *pyjson.Object, w *plan.State, sess *session.Session) (*plan.Planned, error) {
	if !w.Secrets.Configured() {
		return nil, plan.ToolError(msgUserNoSource)
	}
	a, err := parseUserArgs(args)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(sess.BaseURL, "https://") {
		return nil, plan.ToolError(msgUserHTTP)
	}
	if w.Secrets.RefuseInsecureTLS != nil && w.Secrets.RefuseInsecureTLS(sess.BaseURL) {
		return nil, plan.ToolError(msgUserInsecureTLS)
	}
	h, nodes, err := plan.Handle(c, userServiceOrd, 1)
	if err != nil {
		return nil, err
	}
	if kind := pyjson.Str(get(box.Node(nodes, ""), "t")); kind != "" && !strings.HasSuffix(kind, "UserService") {
		return nil, plan.ToolError(fmt.Sprintf(msgUserService, kind))
	}
	data := userData{parentH: h, children: childNames(nodes)}
	if data.children[a.name] {
		return nil, plan.ToolError(fmt.Sprintf(msgUserExists, pyjson.StrRepr(a.name)))
	}
	roleSlots, super, err := resolveRoles(c, sess, a.roles)
	if err != nil {
		return nil, err
	}
	scheme, rule, err := readScheme(c, a.scheme)
	if err != nil {
		return nil, err
	}
	if a.login && !strings.Contains(scheme, "HTTPBasic") {
		return nil, plan.ToolError(fmt.Sprintf(msgUserLoginScheme, pyjson.StrRepr(a.scheme), pyjson.StrRepr(scheme)))
	}
	password, err := readPassword(w.Secrets, a.source)
	if err != nil {
		return nil, err
	}
	if err := rule.check(password); err != nil {
		wipe(password)
		return nil, err
	}
	data.admin = super
	data.want = userSlots{typ: userType, fullName: a.fullName, scheme: a.scheme, enabled: a.enabled,
		roles: sortedCopy(a.roles)}
	if a.login {
		data.login = loginCheck(w, a, sess.BaseURL, password)
	}
	targets := pyjson.NewObject()
	targets.Set(userServiceOrd, h)
	ops, inverse := userOps(h, a, roleSlots)
	return &plan.Planned{Ops: ops, Inverse: inverse, Notes: userNotes(a, super), Targets: targets, Data: data,
		HashExtra: w.Tokens.Fingerprint(password), Secret: password,
		Preview: obj("password", obj("source", a.source.kind, "checked", true), "strength_rule", rule.object(),
			"require_https_for_passwords", requireHTTPSForPasswords(c))}, nil
}

func userNotes(a userArgs, super bool) []any {
	notes := []any{noteUserCreated, fmt.Sprintf(noteUserPassword, a.source.kind, pyjson.StrRepr(a.source.name))}
	if !a.enabled {
		notes = append(notes, noteUserDisabled)
	}
	if super {
		notes = append(notes, noteUserSuper)
	}
	if a.login {
		notes = append(notes, noteUserLogin)
	}
	return notes
}
