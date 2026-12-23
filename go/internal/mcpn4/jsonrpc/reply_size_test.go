package jsonrpc

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// A reply over LargeReplyBytes is sent once: in content, the field every protocol version has.
// Up to the limit it keeps both copies (#1784).
func TestAReplyOverTheLimitCarriesOnlyContent(t *testing.T) {
	t.Parallel()
	const frame = len(`{"s": ""}`)
	for _, c := range []struct {
		size       int // of the serialized reply object
		structured bool
	}{{LargeReplyBytes, true}, {LargeReplyBytes + 1, false}, {1 << 20, false}} {
		value := strings.Repeat("a", c.size-frame)
		s := echoServer(func(*pyjson.Object) (*pyjson.Object, error) { return obj("s", value), nil })
		got := handle(t, s, callEcho)
		want := `{"jsonrpc": "2.0", "id": 1, "result": {"content": [{"type": "text", "text": "{\"s\": \"` + value + `\"}"}]`
		if c.structured {
			want += `, "structuredContent": {"s": "` + value + `"}`
		}
		if want += "}}"; got != want {
			t.Errorf("size %d: %d reply bytes, want %d (structuredContent: %v)", c.size, len(got), len(want), c.structured)
		}
	}
}
