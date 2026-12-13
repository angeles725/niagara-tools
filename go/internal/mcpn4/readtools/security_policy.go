package readtools

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/ord"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// SecurityPolicy is n4_security_policy: the UserService lock-out and default auto-logoff slots
// and each authentication scheme's globalPasswordConfiguration, every value beside its type
// default, read-only. A slot the load omitted is at its type default, as everywhere else; a
// value that is not a plain scalar of the expected kind is null with a note, never guessed.
func (t *Tools) SecurityPolicy(args *pyjson.Object) (*pyjson.Object, error) {
	out, rows, err := t.securityPolicyRead()
	if err != nil {
		return nil, err
	}
	t.recordRead("n4_security_policy", "", args, rows)
	return out, nil
}

// securityPolicyRead is the read of n4_security_policy and the schemes it listed; it records nothing,
// so that n4_commissioning_report runs it inside its own read.
func (t *Tools) securityPolicyRead() (*pyjson.Object, int, error) {
	start := t.Ctx.Clock()
	notes := []any{}
	var service any
	if nodes, err := t.loadPolicy(userServiceOrd, 1); err != nil {
		if isAuthErr(err) {
			return nil, 0, err
		}
		notes = append(notes, fmt.Sprintf(policyBasisNoRead, userServiceOrd, err.Error()))
	} else {
		settings, n := policySettings(nodes, userServiceSlots, userServiceOrd)
		service, notes = obj("ord", userServiceOrd, "settings", settings), append(notes, n...)
	}
	schemes, n, err := t.policySchemes()
	if err != nil {
		return nil, 0, err
	}
	return obj("user_service", service, "authentication_schemes", schemes, "notes", append(notes, n...),
		"elapsed_ms", int(math.RoundToEven((t.Ctx.Clock()-start)*1000))), len(schemes), nil
}

// policySchemes lists every scheme under authenticationSchemes with its password configuration,
// or with a note when it has none or it could not be read.
func (t *Tools) policySchemes() ([]any, []any, error) {
	schemes, notes := []any{}, []any{}
	nodes, err := t.loadPolicy(authSchemesOrd, 2)
	if err != nil {
		if isAuthErr(err) {
			return nil, nil, err
		}
		return schemes, append(notes, fmt.Sprintf(policyBasisNoRead, authSchemesOrd, err.Error())), nil
	}
	for _, name := range box.Children(nodes, "").Keys() {
		entry := obj("scheme", name, "type", get(box.Node(nodes, name), "t"), "password_configuration", nil, "note", nil)
		if box.Node(nodes, name+"/"+schemeConfigSlot) == nil {
			entry.Set("note", name+" "+policyNoSchemeConf)
			schemes = append(schemes, entry)
			continue
		}
		scheme, _ := ord.ChildOrd(authSchemesOrd, name)
		configOrd, _ := ord.ChildOrd(scheme, schemeConfigSlot)
		conf, err := t.loadPolicy(configOrd, 2)
		switch {
		case err == nil:
			settings, n := policySettings(conf, passwordConfigSlots, name)
			entry.Set("password_configuration", obj("ord", configOrd, "settings", settings))
			notes = append(notes, n...)
		case isAuthErr(err):
			return nil, nil, err
		default:
			entry.Set("note", fmt.Sprintf(policyBasisNoRead, configOrd, err.Error()))
		}
		schemes = append(schemes, entry)
	}
	return schemes, notes, nil
}

// loadPolicy is LoadTree of ord at depth.
func (t *Tools) loadPolicy(ord string, depth int) (*pyjson.Object, error) {
	return t.Ctx.Session.Client.(Client).LoadTree(ord, depth, box.LoadOptions{})
}

// policySettings is each of slots read from nodes, keyed by its path with "/" shown as ".", as
// {value, default, is_default} (and unit ms for a RelTime), and the notes of unusable values.
func policySettings(nodes *pyjson.Object, slots []policySlot, where string) (*pyjson.Object, []any) {
	out, notes := pyjson.NewObject(), []any{}
	for _, s := range slots {
		def, value, text := policyDefault(s), any(nil), ""
		node := box.Node(nodes, s.path)
		if node == nil {
			value = def
		} else if scalarValue(node) {
			v, ok := node.Get("v")
			if text = strings.TrimSpace(pyjson.Str(v)); !ok {
				value = def
			} else {
				value = policyValue(s, text)
			}
		}
		if value == nil {
			notes = append(notes, fmt.Sprintf(policyBadValue, s.path, where, pyjson.StrRepr(text), s.kind))
		}
		entry := obj("value", value, "default", def, "is_default", orNilBool(value, def))
		if s.kind == kindMs {
			entry.Set("unit", "ms")
		}
		out.Set(strings.ReplaceAll(s.path, "/", "."), entry)
	}
	return out, notes
}

// policyDefault is the type default of s as the value it is compared with.
func policyDefault(s policySlot) any {
	if s.kind == kindBool {
		return s.defBool
	}
	return s.def
}

// policyValue is text as the kind of s, nil when it is not one.
func policyValue(s policySlot, text string) any {
	if s.kind == kindBool {
		switch strings.ToLower(text) {
		case "true":
			return true
		case "false":
			return false
		}
		return nil
	}
	f, err := strconv.ParseFloat(text, 64)
	if err != nil || f != math.Trunc(f) {
		return nil
	}
	return int64(f)
}

// orNilBool is whether value is def, nil when value is unknown.
func orNilBool(value, def any) any {
	if value == nil {
		return nil
	}
	return value == def
}

// isAuthErr reports whether err is the station refusing the session's credentials: it fails the
// call (the session latches on it), unlike any other station answer.
func isAuthErr(err error) bool {
	var be *box.Error
	return errors.As(err, &be) && be.IsAuth()
}
