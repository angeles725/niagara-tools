package blackbox

// A BQL column whose name says secret is masked, by the select list or, for "*", by the header.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

func TestBqlPollAndNeqlMaskSecretColumns(t *testing.T) {
	t.Parallel()
	r, sv := servletRig(t, nil)
	routeOrds(sv,
		boxstation.OrdRoute{Needle: "neql:", Body: []byte("Name,Auth Pass\nA,FAKE-neql\n")},
		boxstation.OrdRoute{Needle: "select *", Body: []byte("Name,Device Password,Password History Length\nA,FAKE-star,5\n")},
		boxstation.OrdRoute{Needle: "select name", Body: []byte("Nombre,Clave,Comunidad,Estado\nA,FAKE-user,FAKE-snmp,ok\n")})
	named := "select name, authPass, readOnlyCommunity, statusName from obix:ObixClient"
	for _, got := range []map[string]any{
		r.Srv.OK("n4_bql_query", Args{"base": "/Folder", "query": named}),
		r.Srv.OK("n4_bql_query", Args{"base": "/Folder", "query": "select * from obix:ObixClient"}),
		r.Srv.OK("n4_neql_query", Args{"neql": "n:point", "bql": "select name, authPass"}),
		r.Srv.OK("n4_poll", Args{"base": "/Folder", "query": named, "samples": 2, "interval_s": 1}),
	} {
		if text := jsonText(got); strings.Contains(text, "FAKE-") || !strings.Contains(text, `"***"`) {
			t.Errorf("a secret column is not masked: %s", text)
		}
	}
	star := jsonText(r.Srv.OK("n4_bql_query", Args{"base": "/Folder", "query": "select * from obix:ObixClient"}))
	if !strings.Contains(star, `"Password History Length":"5"`) {
		t.Errorf("a setting column is masked: %s", star)
	}
}
