package jsonrpc

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/registry"
)

// newHelpServer is a read-only server that serves n4_help (readtools.Register does it in a
// real one).
func newHelpServer() *Server {
	s := New(registry.Default())
	s.Handlers["n4_help"] = s.Help
	return s
}

func callTool(t *testing.T, s *Server, name, args string) *pyjson.Object {
	t.Helper()
	line := `{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": "` + name + `", "arguments": ` + args + `}}`
	v, err := pyjson.Unmarshal([]byte(handle(t, s, line)))
	if err != nil {
		t.Fatal(err)
	}
	reply := v.(*pyjson.Object)
	if e, ok := reply.Get("error"); ok {
		t.Fatalf("protocol error: %v", e)
	}
	res, _ := reply.Get("result")
	return res.(*pyjson.Object)
}

func registryTool(t *testing.T, name string) registry.Tool {
	t.Helper()
	r := registry.Default()
	for _, tl := range append(append([]registry.Tool{}, r.Read...), r.Write...) {
		if tl.Name == name {
			return tl
		}
	}
	t.Fatalf("no tool %s", name)
	return registry.Tool{}
}

func TestToolsListSendsShortDescriptionsAndNHelpIsListed(t *testing.T) {
	t.Parallel()
	s := newHelpServer()
	res := callList(t, s)
	seenHelp := false
	for _, item := range res {
		d := item.(*pyjson.Object)
		name, _ := d.Get("name")
		desc, _ := d.Get("description")
		if n := utf8.RuneCountInString(desc.(string)); n > 200 {
			t.Errorf("%s: listed description is %d characters", name, n)
		}
		seenHelp = seenHelp || name == "n4_help"
	}
	if !seenHelp {
		t.Errorf("n4_help is not listed")
	}
}

func callList(t *testing.T, s *Server) []any {
	t.Helper()
	v, err := pyjson.Unmarshal([]byte(handle(t, s, `{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}`)))
	if err != nil {
		t.Fatal(err)
	}
	res, _ := v.(*pyjson.Object).Get("result")
	tools, _ := res.(*pyjson.Object).Get("tools")
	return tools.([]any)
}

func TestNHelpReturnsTheFullDescriptionAndSchemaUnchanged(t *testing.T) {
	t.Parallel()
	s := newHelpServer()
	for _, name := range []string{"n4_station_health", "n4_navigate", "n4_set_slot"} {
		res := callTool(t, s, "n4_help", `{"tool": "`+name+`"}`)
		if _, isErr := res.Get("isError"); isErr {
			t.Fatalf("%s: %v", name, res)
		}
		sc, _ := res.Get("structuredContent")
		out := sc.(*pyjson.Object)
		want := registryTool(t, name)
		wantDesc, _ := want.Descriptor.Get("description")
		if got, _ := out.Get("description"); got != wantDesc {
			t.Errorf("%s: description is not the full text", name)
		}
		wantSchema, _ := want.Descriptor.Get("inputSchema")
		if got, _ := out.Get("inputSchema"); string(encode(got)) != string(encode(wantSchema)) {
			t.Errorf("%s: inputSchema is not the full schema", name)
		}
		if got, _ := out.Get("tool"); got != name {
			t.Errorf("%s: tool = %v", name, got)
		}
		if got, _ := out.Get("listed"); name != "n4_set_slot" && got != true {
			t.Errorf("%s: listed = %v", name, got)
		}
	}
}

func TestNHelpOnAWriteToolWithoutAllowWritesSaysItIsNotListed(t *testing.T) {
	t.Parallel()
	res := callTool(t, newHelpServer(), "n4_help", `{"tool": "n4_set_slot"}`)
	sc, _ := res.Get("structuredContent")
	if got, _ := sc.(*pyjson.Object).Get("listed"); got != false {
		t.Errorf("listed = %v, want false for a write tool on a read-only server", got)
	}
	s := newHelpServer()
	s.EnableWrites()
	res = callTool(t, s, "n4_help", `{"tool": "n4_set_slot"}`)
	sc, _ = res.Get("structuredContent")
	if got, _ := sc.(*pyjson.Object).Get("listed"); got != true {
		t.Errorf("listed = %v, want true with --allow-writes", got)
	}
}

func TestNHelpUnknownToolIsAnErrorThatListsCloseNames(t *testing.T) {
	t.Parallel()
	res := callTool(t, newHelpServer(), "n4_help", `{"tool": "n4_station_helth"}`)
	if e, _ := res.Get("isError"); e != true {
		t.Fatalf("not an error: %v", res)
	}
	content, _ := res.Get("content")
	text, _ := content.([]any)[0].(*pyjson.Object).Get("text")
	for _, want := range []string{"unknown tool: n4_station_helth", "n4_station_health"} {
		if !strings.Contains(text.(string), want) {
			t.Errorf("error text %q lacks %q", text, want)
		}
	}
	res = callTool(t, newHelpServer(), "n4_help", `{"tool": "zzzz_nothing"}`)
	content, _ = res.Get("content")
	text, _ = content.([]any)[0].(*pyjson.Object).Get("text")
	if !strings.Contains(text.(string), "unknown tool: zzzz_nothing") || strings.Contains(text.(string), "n4_station_health") {
		t.Errorf("a name close to nothing: %q", text)
	}
}
