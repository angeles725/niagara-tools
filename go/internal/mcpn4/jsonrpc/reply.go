package jsonrpc

import "github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"

// LargeReplyBytes is the longest serialized tool reply sent twice. A longer one goes only in
// content, the field every protocol version has and requires: structuredContent is optional for
// a tool without an outputSchema, and no tool here declares one (#1784).
const LargeReplyBytes = 64 << 10

// toolResult is a successful tool call: the reply as JSON text and, unless it is large, as
// structuredContent too.
func toolResult(out *pyjson.Object) *pyjson.Object {
	text := string(encode(out))
	result := obj("content", []any{obj("type", "text", "text", text)})
	if len(text) <= LargeReplyBytes {
		result.Set("structuredContent", out)
	}
	return result
}
