package readtoolstest

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/jsonrpc"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/registry"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// Server is a jsonrpc server with the read tools wired to a Station, a fixed clock (Now) and an
// environment map (Env) in place of the process ones.
type Server struct {
	*jsonrpc.Server
	Ctx     *session.Context
	Station *Station
	Env     map[string]string
	Now     float64
}

// NewServer serves st under cfg; empty fields take server.py's defaults and one station,
// FakeStation, is configured unless cfg names its own.
func NewServer(st *Station, cfg session.Config) *Server {
	if cfg.Stations == nil {
		cfg.Stations = map[string]string{"FakeStation": "http://fake.invalid/"}
	}
	if cfg.CredentialEnv == "" {
		cfg.CredentialEnv = "MCP_N4"
	}
	if cfg.AuthCooldown == 0 {
		cfg.AuthCooldown = session.AuthCooldownMin
	}
	cfg.AllowHTTP = true
	s := &Server{Station: st, Now: 1000,
		Env: map[string]string{"MCP_N4_USER": "admin", "MCP_N4_PASSWORD": Password}}
	s.Ctx = session.New(cfg)
	s.Ctx.Getenv = func(k string) string { return s.Env[k] }
	s.Ctx.Clock = func() float64 { return s.Now }
	s.Server = jsonrpc.New(registry.Default())
	readtools.Register(s.Server, &readtools.Tools{Ctx: s.Ctx, NewClient: st.Factory, ServerVersion: "test"})
	return s
}

// Call is one tools/call with arguments as key, value pairs: the text content, whether the
// result is an error, and its structuredContent (nil for an error).
func (s *Server) Call(t testing.TB, name string, kv ...any) (string, bool, *pyjson.Object) {
	t.Helper()
	args := pyjson.NewObject()
	for i := 0; i < len(kv); i += 2 {
		args.Set(kv[i].(string), kv[i+1])
	}
	params, msg := pyjson.NewObject(), pyjson.NewObject()
	params.Set("name", name)
	params.Set("arguments", args)
	msg.Set("id", 1)
	msg.Set("method", "tools/call")
	msg.Set("params", params)
	reply := s.Dispatch(msg)
	res, ok := reply.Get("result")
	if !ok {
		t.Fatalf("%s: no result: %s", name, pyjson.Repr(reply))
	}
	r := res.(*pyjson.Object)
	content, _ := r.Get("content")
	text, _ := content.([]any)[0].(*pyjson.Object).Get("text")
	isErr, _ := r.Get("isError")
	sc, _ := r.Get("structuredContent")
	out, _ := sc.(*pyjson.Object)
	return text.(string), isErr == true, out
}

// Connect calls n4_connect on FakeStation and fails t unless it succeeds.
func (s *Server) Connect(t testing.TB, kv ...any) *pyjson.Object {
	t.Helper()
	text, isErr, out := s.Call(t, "n4_connect", append([]any{"station", "FakeStation"}, kv...)...)
	if isErr {
		t.Fatalf("n4_connect: %s", text)
	}
	return out
}
