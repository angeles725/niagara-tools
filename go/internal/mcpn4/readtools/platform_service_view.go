package readtools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// serviceView is the SystemService as the one slot load of the system section gives it, plus the
// declared defaults of its type contract for the slots the load left out (a frozen property at its
// default is not loaded). A slot that is neither loaded nor declared is not a slot of this service.
type serviceView struct {
	nodes      *pyjson.Object
	declared   map[string]bool // declared by the contract and left out of the load
	contract   bool            // the contract was read and declares properties at their default
	registry   string          // why it was not read, "" when it was
	serviceTyp string
}

func (t *Tools) newServiceView(nodes *pyjson.Object) *serviceView {
	d := t.withDefaults(nodes, []string{""})
	v := &serviceView{nodes: d.nodes, declared: map[string]bool{}, serviceTyp: nodeType(nodes, "")}
	for _, name := range d.added[""] {
		v.declared[name] = true
	}
	switch {
	case len(d.notes) > 0:
		v.registry = strings.Join(d.notes, "; ")
	case len(d.added[""]) == 0:
		v.registry = "the contract declares no property at its default for this service"
	default:
		v.contract = true
	}
	return v
}

// has reports whether the service has the slot: in the load, or declared by its contract.
func (v *serviceView) has(name string) bool {
	return box.Node(v.nodes, name) != nil || v.declared[name]
}

// value is the slot's value as a boolean, a whole number or the text the station wrote, and the
// note saying why it is nil when it is.
func (v *serviceView) value(name string) (any, string) {
	node := box.Node(v.nodes, name)
	if node == nil {
		switch {
		case v.declared[name]:
			return nil, fmt.Sprintf(noDefaultSlot, name)
		case v.contract:
			return nil, fmt.Sprintf(notDeclaredNote, name)
		}
		return nil, fmt.Sprintf(notAtDefaultNote, name)
	}
	kind, _ := node.Get("t")
	raw, _ := node.Get("v")
	if raw == nil {
		raw, _ = node.Get("d")
	}
	text, isText := raw.(string)
	switch {
	case raw == nil:
		return nil, fmt.Sprintf(noValueNote, name)
	case kind == "baja:Boolean":
		if b, ok := raw.(bool); ok {
			return b, ""
		}
		if b, err := strconv.ParseBool(text); err == nil && isText {
			return b, ""
		}
		return nil, fmt.Sprintf(notBooleanNote, name, raw)
	case isNumberType(kind) && isText:
		if n, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64); err == nil {
			return n, ""
		}
		return nil, fmt.Sprintf(notNumberNote, name, text)
	case isText:
		return text, ""
	}
	return raw, ""
}

// number is value as a whole number: nil, with its note, for anything else.
func (v *serviceView) number(name string) (any, string) {
	val, note := v.value(name)
	if val == nil {
		return nil, note
	}
	if n, ok := val.(int64); ok {
		return n, ""
	}
	return nil, fmt.Sprintf(notNumberNote, name, val)
}

// isNumberType says whether a BOX type is written as a whole number (RelTime in milliseconds).
func isNumberType(kind any) bool {
	switch kind {
	case "baja:Integer", "baja:Long", "baja:Short", "baja:Byte", "baja:RelTime":
		return true
	}
	return false
}
