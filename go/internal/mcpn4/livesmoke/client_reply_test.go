package livesmoke

import (
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// A large reply has no structuredContent: its data is the JSON of the text content (#1784).
func TestCallReadsTheContentOfAReplyWithNoStructuredContent(t *testing.T) {
	reply := `{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"{\"a\": \"b\"}"}]}}`
	c, err := StartClient([]string{"sh", "-c", `read line; printf '%s\n' "$1"`, "sh", reply}, "", nil, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	isErr, got, err := c.Call("n4_read_file", pyjson.NewObject())
	if err != nil || isErr {
		t.Fatalf("%v %v", isErr, err)
	}
	if o, ok := got.(*pyjson.Object); !ok || pyjson.Repr(o) != `{'a': 'b'}` {
		t.Errorf("payload = %v", got)
	}
}
