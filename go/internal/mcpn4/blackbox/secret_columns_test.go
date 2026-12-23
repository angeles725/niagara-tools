package blackbox

// A query that names a secret slot is refused; "select *" masks the column whose header names one.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

func TestAQueryThatNamesASecretSlotIsRefused(t *testing.T) {
	t.Parallel()
	r, sv := servletRig(t, nil)
	routeOrds(sv, boxstation.OrdRoute{Needle: "", Body: []byte("Name,Acceso\nA,FAKE-col\n")})
	for _, c := range []struct {
		tool, slot string
		args       Args
	}{
		{"n4_bql_query", "password", Args{"query": "select substr(name, 0, 3), password from x:Y"}},
		{"n4_bql_query", "password", Args{"query": "select name, password.toString as 'x' from x:Y"}},
		{"n4_bql_query", "authPass", Args{"query": "select name from x:Y where authPass like 'a*'"}},
		{"n4_bql_query", "clientSecret", Args{"query": "select name from x:Y order by clientSecret"}},
		{"n4_bql_query", "api$20key", Args{"query": "select api$20key from x:Y"}},
		{"n4_bql_query", "password", Args{"query": "select pass$77ord from x:Y"}},
		{"n4_bql_query", "password", Args{"query": `select name, "password" from x:Y`}}, // a quoted slot name
		{"n4_bql_query", "password", Args{"query": `select name as "a'", password, name as "'b" from x:Y`}},
		{"n4_poll", "password", Args{"query": "select password from x:Y", "samples": 1}},
		{"n4_neql_query", "password", Args{"neql": `n:password like "a.*"`}},
		{"n4_neql_query", "devicePassword", Args{"neql": "n:point", "bql": "select name, devicePassword"}},
	} {
		text := r.Srv.Err(c.tool, c.args)
		if !strings.Contains(text, `"`+c.slot+`"`) || !strings.Contains(text, "secret") {
			t.Errorf("%s %v: %s", c.tool, c.args, text)
		}
	}
	for _, args := range []Args{
		{"query": "select name from x:Y where name = 'password' or name = 'it''s a secret'"},
		{"query": "select name, lastPasswordChange from x:Y", "base": "station:|slot:/password"},
		{"query": "select name from baja:UserPasswordConfiguration"},
	} {
		if res := r.Srv.Call("n4_bql_query", args); res.IsError {
			t.Errorf("%v is refused: %s", args, res.Text)
		}
	}
	if res := r.Srv.Call("n4_neql_query", Args{"neql": `n:name = "password"`}); res.IsError {
		t.Errorf("a NEQL string literal is refused: %s", res.Text)
	}
}

func TestSelectStarMasksTheColumnWhoseHeaderNamesASecret(t *testing.T) {
	t.Parallel()
	r, sv := servletRig(t, nil)
	routeOrds(sv, boxstation.OrdRoute{Needle: "", Body: []byte("Name,Device Password,Password History Length\nA,FAKE-star,5\n")})
	for _, got := range []map[string]any{
		r.Srv.OK("n4_bql_query", Args{"query": "select * from obix:ObixClient"}),
		r.Srv.OK("n4_neql_query", Args{"neql": "n:point", "bql": "select *"}),
		r.Srv.OK("n4_poll", Args{"query": "select * from obix:ObixClient", "samples": 1}),
	} {
		text := jsonText(got)
		if strings.Contains(text, "FAKE-") || !strings.Contains(text, `"Password History Length":"5"`) {
			t.Errorf("columns: %s", text)
		}
	}
}
