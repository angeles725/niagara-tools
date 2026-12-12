package plan

import "github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"

// registryEntries is the reader of the station's type registry one declared-slot lookup uses: the
// entry of a type spec (read once per call, from tl), found or not.
func registryEntries(tl TypeLoader) func(spec string) (*pyjson.Object, bool, error) {
	var types *pyjson.Object
	return func(spec string) (*pyjson.Object, bool, error) {
		if e, ok := lookup(types, spec); ok {
			return e, true, nil
		}
		reply, err := tl.LoadTypes([]string{spec})
		if err != nil {
			return nil, false, err
		}
		types, _ = reply.(*pyjson.Object)
		e, ok := lookup(types, spec)
		return e, ok, nil
	}
}

// DeclaredSlot is the property slot name as the station's type registry gives it ({st, n, f?, x?,
// v}: flags, facets and default), declared by typeSpec or the nearest supertype that declares it;
// nil when none does (a dynamic slot, an action, a misspelled name) or the station's answer is
// not of the documented shape.
func DeclaredSlot(tl TypeLoader, typeSpec, name string) (*pyjson.Object, error) {
	return walkDeclared(registryEntries(tl), typeSpec, func(slot *pyjson.Object) bool {
		return field(slot, "n") == name
	})
}
