package readtools_test

// After a rejected login the client is paused (#1780); n4_connect with the corrected password
// works at once, and the same password only once the pause ends.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/jsonrpc"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/registry"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

func TestACorrectedPasswordConnectsAfterARejectedLogin(t *testing.T) {
	st := boxstation.New("admin", "first", "FakeStation").Start(t)
	s := readtoolstest.NewServer(readtoolstest.NewStation(), session.Config{Stations: map[string]string{"FakeStation": st.URL}})
	// the real client on the fake station over HTTP, in place of the in-memory one NewServer wired
	s.Server = jsonrpc.New(registry.Default())
	readtools.Register(s.Server, &readtools.Tools{Ctx: s.Ctx, NewClient: readtools.BoxFactory, ServerVersion: "test"})
	s.Env["MCP_N4_PASSWORD"] = "first"
	s.Connect(t)

	st.Do(func(st *boxstation.Station) { st.Password = "second" })
	call := func(tool string, kv ...any) (string, bool) {
		text, isErr, _ := s.Call(t, tool, kv...)
		return text, isErr
	}
	if text, isErr := call("n4_navigate", "ord", "station:|slot:/"); !isErr || !strings.Contains(text, "HTTP 401") {
		t.Fatalf("navigate = %s", text)
	}
	attempts := st.Attempts("admin")
	if text, isErr := call("n4_connect", "station", "FakeStation"); !isErr || !strings.Contains(text, "paused") {
		t.Fatalf("the rejected password again = %s", text)
	}
	if n := st.Attempts("admin") - attempts; n != 0 {
		t.Errorf("%d logins sent with the rejected password during the pause", n)
	}
	s.Env["MCP_N4_PASSWORD"] = "second"
	s.Connect(t)
	s.Now += session.AuthCooldownMin + 1
	if text, isErr := call("n4_navigate", "ord", "station:|slot:/"); isErr {
		t.Errorf("navigate after the pause = %s", text)
	}
}
