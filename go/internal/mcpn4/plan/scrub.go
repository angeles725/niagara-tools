package plan

import "github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"

// scrubbed is v with the session's scrub filter (Context.Scrub) applied to every string in it, keys
// included: what a station answered, as it may be kept. Other values are as they are.
func (e *Engine) scrubbed(v any) any {
	switch x := v.(type) {
	case string:
		return e.Ctx.Scrub(x)
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = e.scrubbed(item)
		}
		return out
	case *pyjson.Object:
		if x == nil {
			return x
		}
		out := pyjson.NewObject()
		for _, k := range x.Keys() {
			item, _ := x.Get(k)
			out.Set(e.Ctx.Scrub(k), e.scrubbed(item))
		}
		return out
	}
	return v
}
