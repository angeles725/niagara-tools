package token

import "github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"

// valueArgs are the arguments that carry what a write puts on the station.
var valueArgs = map[string]bool{"value": true, "arg": true, "settings": true, "configs": true}

// HideValues is args with every value a write carries replaced by Redacted: for the audit line of
// a call whose slot was never read from the station, so it cannot be told from a secret.
func HideValues(args *pyjson.Object) *pyjson.Object {
	var walk func(v any) any
	walk = func(v any) any {
		switch x := v.(type) {
		case []any:
			out := make([]any, len(x))
			for i, item := range x {
				out[i] = walk(item)
			}
			return out
		case *pyjson.Object:
			out := pyjson.NewObject()
			for _, k := range x.Keys() {
				item, _ := x.Get(k)
				if valueArgs[k] {
					out.Set(k, Redacted)
				} else {
					out.Set(k, walk(item))
				}
			}
			return out
		}
		return v
	}
	out, _ := walk(args).(*pyjson.Object)
	return out
}
