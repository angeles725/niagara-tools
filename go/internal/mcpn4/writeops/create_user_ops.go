package writeops

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// userOps are the batch's ops and its inverse. Op 1 adds the user with a FLAT body (a nested
// authenticator is refused by the station) and disabled; op 2 sets authenticator/password to a
// baja:Password, whose cleartext value is in the plan only as a placeholder naming its source (the
// engine sends the real one through userWire); op 3 enables the user, unless it was asked disabled.
func userOps(h any, a userArgs, roleSlots []string) (ops, inverse []any) {
	slots := []any{
		obj("nm", "p", "n", "fullName", "t", "baja:String", "v", a.fullName),
		obj("nm", "p", "n", "enabled", "t", "baja:Boolean", "v", "false"),
		obj("nm", "p", "n", "roles", "t", "baja:String", "v", strings.Join(roleSlots, ",")),
		obj("nm", "p", "n", "authenticationSchemeName", "t", "baja:String", "v", a.scheme)}
	ops = []any{
		obj("nm", "a", "h", h, "n", a.name, "b", obj("nm", "p", "t", userType, "s", slots)),
		obj("nm", "s", "h", h, "n", a.name+"/authenticator/password",
			"b", obj("nm", "p", "t", passwordType, "v", "<password from "+a.source.label()+">"))}
	if a.enabled {
		ops = append(ops, obj("nm", "s", "h", h, "n", a.name+"/enabled", "b", plan.ToBSON("baja:Boolean", true)))
	}
	return ops, []any{obj("nm", "v", "h", h, "n", a.name)}
}

// userInverse removes the name the station answered, else the requested one.
func userInverse(p *plan.Planned, replies []any) ([]any, error) {
	return removeAssigned(p.Data.(userData).parentH, p, replies), nil
}

// userWire is the op the wire carries: the password op with the plan's secret as the value of its
// baja:Password, every other op as planned. The planned op, which the plan, the journal and the
// replies show, keeps its placeholder.
func userWire(p *plan.Planned, _ int, op any) any {
	o, _ := op.(*pyjson.Object)
	body, _ := get(o, "b").(*pyjson.Object)
	if len(p.Secret) == 0 || get(body, "t") != passwordType {
		return op
	}
	return obj("nm", get(o, "nm"), "h", get(o, "h"), "n", get(o, "n"),
		"b", obj("nm", "p", "t", passwordType, "v", string(p.Secret)))
}

// userHalt stops the batch after op 1 when the station added the user under another name than the
// one asked: ops 2 and 3 are addressed to the requested name, which is another user's. The text says
// which user was added, disabled and without a password, and how to remove it.
func userHalt(p *plan.Planned, replies []any) string {
	if len(replies) != 1 {
		return ""
	}
	asked, _ := get(p.Ops[0].(*pyjson.Object), "n").(string)
	assigned, _ := get(removeAssigned(nil, p, replies)[0].(*pyjson.Object), "n").(string)
	if assigned == "" || assigned == asked {
		return ""
	}
	return fmt.Sprintf(msgUserRenamed, pyjson.StrRepr(assigned), pyjson.StrRepr(asked), assigned)
}

// userPartial says what the station holds when only `sent` ops were accepted: the user was added
// (op 1) disabled, so it cannot log in whatever its password holds. A refusal of the password op
// that names an insecure environment is the station's own rule about this connection.
func userPartial(p *plan.Planned, sent int, why error) string {
	name, _ := get(p.Ops[0].(*pyjson.Object), "n").(string)
	switch sent {
	case 0:
		return fmt.Sprintf(msgUserPartialZero, pyjson.StrRepr(name), name)
	case 1:
		if why != nil && strings.Contains(plan.PyStr(why), insecureEnvironment) {
			return fmt.Sprintf(msgUserInsecureEnv, pyjson.StrRepr(name), name)
		}
		return fmt.Sprintf(msgUserPartialOne, pyjson.StrRepr(name), name)
	}
	return fmt.Sprintf(msgUserPartialTwo, pyjson.StrRepr(name), name)
}
