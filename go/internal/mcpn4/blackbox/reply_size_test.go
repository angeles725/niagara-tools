package blackbox

// A large text is sent once (#1784).

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestALargeFileIsSentOnce(t *testing.T) {
	t.Parallel()
	r, sv := fileRig(t, nil)
	text := "<px>" + strings.Repeat("a", 1<<20) + "</px>"
	serveFile(sv, "px/Big.px", []byte(text), "text/xml")
	line := r.Srv.Line(RPC("tools/call", Args{"name": "n4_read_file", "arguments": Args{"file_ord": "px/Big.px"}}, 1))
	var reply struct {
		Result map[string]any `json:"result"`
	}
	if err := json.Unmarshal([]byte(line), &reply); err != nil {
		t.Fatal(err)
	}
	if _, has := reply.Result["structuredContent"]; has || len(line) > len(text)+4096 {
		t.Errorf("the reply is %d bytes for a text of %d (structuredContent: %v)", len(line), len(text), has)
	}
	var out map[string]any
	content, _ := reply.Result["content"].([]any)
	first, _ := content[0].(map[string]any)
	if err := json.Unmarshal([]byte(first["text"].(string)), &out); err != nil || out["text"] != text {
		t.Errorf("content does not carry the file: %v", err)
	}
}
