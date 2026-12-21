package journal

import "github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"

// clone is a deep copy of a decoded JSON value: the objects and lists a caller may change.
func clone(v any) any {
	switch x := v.(type) {
	case *pyjson.Object:
		if x == nil {
			return x
		}
		out := pyjson.NewObject()
		for _, k := range x.Keys() {
			out.Set(k, clone(get(x, k)))
		}
		return out
	case []any:
		if x == nil {
			return x
		}
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = clone(e)
		}
		return out
	}
	return v
}
