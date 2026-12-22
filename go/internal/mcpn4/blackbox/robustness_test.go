package blackbox

// Byte-level replies (port of test_server.TestRobustness; the id-null, no-id and nesting tests
// are pinned in-process by jsonrpc.TestIdNullIsARequestAndGetsAReply,
// jsonrpc.TestMessageWithoutIdIsStillANotification, jsonrpc.TestNestingUpToTheLimitIsAnswered and
// jsonrpc.TestDeeperNestingIsAParseErrorAndTheServerKeepsServing).

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// TestRepliesAreTheBytesThePythonServerWrites compares tools/list (every schema), errors and odd
// ids, byte for byte, with what the Python server wrote; testdata/protocol.json is the frozen
// recording (recorded before S17 removed that server; it cannot be re-recorded; its former kit
// copy, tests/fixtures/oracles/protocol.json, was deleted in T9). Its tools/list reply holds
// toolsMarker: assembleTools fills in the per-tool descriptors (toolsgolden_test.go).
const (
	pythonCapabilities = `"capabilities": {"tools": {"listChanged": false}}`
	goCapabilities     = `"capabilities": {"tools": {"listChanged": false}, "prompts": {"listChanged": false}, "resources": {"listChanged": false}}`
)

func TestRepliesAreTheBytesThePythonServerWrites(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("testdata/protocol.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Calls map[string][][2]string `json:"calls"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	calls := doc.Calls["TestRobustness.test_replies_are_the_bytes_the_python_server_writes"]
	if len(calls) != 9 {
		t.Fatalf("%d recorded calls, want 9", len(calls))
	}
	s := Start(t, Options{})
	for _, c := range calls {
		want := c[1]
		if strings.Contains(want, toolsMarker) {
			want = assembleTools(t, want, readTools)
		}
		// The Go server also serves the runbooks as prompts and resources (opportunity O8),
		// which the recorded Python server never offered: its initialize bytes gain them.
		want = strings.Replace(want, pythonCapabilities, goCapabilities, 1)
		if got := s.Line(c[0]); got != want {
			t.Errorf("%q:\n got %.200s\nwant %.200s", c[0], got, want)
		}
	}
}

func TestWhitespaceAroundALineIsPythonStrStrip(t *testing.T) {
	t.Parallel()
	s := Start(t, Options{})
	if got := s.Line("\u3000\x1c\x0c"); got != "" {
		t.Errorf("whitespace-only line answered %s", got)
	}
	if got := s.decode(s.Line("\u2028{\"id\":1,\"method\":\"ping\"}\u0085")); !isEmptyObject(got["result"]) {
		t.Errorf("reply %v", got)
	}
}
