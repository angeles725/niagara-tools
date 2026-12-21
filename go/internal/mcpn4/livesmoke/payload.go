package livesmoke

import "github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"

// payload is the data of a successful tools/call result: structuredContent, or the JSON of the
// text content of a large reply, which has none (jsonrpc.LargeReplyBytes).
func payload(res any) (any, error) {
	if o, ok := res.(*pyjson.Object); ok {
		if sc, ok := o.Get("structuredContent"); ok {
			return sc, nil
		}
	}
	text, err := errorText(res)
	if err != nil {
		return nil, err
	}
	return pyjson.Loads([]byte(pyjson.Str(text)))
}
