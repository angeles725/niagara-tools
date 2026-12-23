package writeops

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// simpleWireType is the type a baja:Simple value is sent as: simple_type when given, else the
// slot's own type. A struct (a slot with child slots, such as a Modbus FlexAddress) and a Status
// type are refused: their children are written one by one, a Status whole by its own value type.
func simpleWireType(nodes *pyjson.Object, slot, slotType, simpleType string) (string, error) {
	for _, k := range nodes.Keys() {
		if strings.HasPrefix(k, slot+"/") {
			return "", plan.ToolError("slot " + pyjson.StrRepr(slot) + " is a struct (" + slotType +
				"); set its child slots, e.g. " + k)
		}
	}
	wire := slotType
	if simpleType != "" {
		wire = simpleType
	}
	if plan.IsStatusType(wire) || plan.IsStatusType(slotType) {
		return "", plan.ToolError("baja:Simple does not write Status types; use baja:StatusNumeric or baja:StatusBoolean")
	}
	return wire, nil
}

// simpleBSON is the BOX body of an encoded simple of type t.
func simpleBSON(t string, encoded any) *pyjson.Object {
	o := pyjson.NewObject()
	o.Set("nm", "p")
	o.Set("t", t)
	o.Set("v", encoded)
	return o
}

// octetStringType is a BACnet octet string: BBacnetOctetString.encodeToString writes it as
// lowercase hex octets separated by spaces, so "0C" is stored as "0c".
const octetStringType = "bacnet:BacnetOctetString"

// sameOctets is true when two octet-string texts hold the same octets: hex case and the spaces
// between octets do not count.
func sameOctets(a, b any) bool {
	x, ok1 := a.(string)
	y, ok2 := b.(string)
	norm := func(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), "")) }
	return ok1 && ok2 && norm(x) == norm(y)
}

// frozenTypes are the type a slot loaded with no type has, its declared one, and the type to write:
// simpleType, or the same.
func frozenTypes(c plan.Client, nodes *pyjson.Object, slot, simpleType string) (has, write string, err error) {
	if tl, ok := c.(plan.TypeLoader); ok {
		owner, name := "", slot
		if i := strings.LastIndex(slot, "/"); i >= 0 {
			owner, name = slot[:i], slot[i+1:]
		}
		if holder := box.Node(nodes, owner); holder != nil {
			has, _ = declaredType(plan.NewContracts(tl), get(holder, "t"), name).(string)
		}
	}
	if has == "" {
		return "", "", plan.ToolError("slot " + pyjson.StrRepr(slot) + " was loaded with no type and its declared type cannot be " +
			"read, so a rollback could not restore it: set it in Workbench")
	}
	if simpleType != "" {
		return has, simpleType, nil
	}
	return has, has, nil
}
