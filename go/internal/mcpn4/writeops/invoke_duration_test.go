package writeops_test

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

const stationRoot = "station:|slot:/"

// withStation adds a station root with no sysInfo facets to the served nodes: no limit applies.
func withStation(nodes *pyjson.Object) *pyjson.Object {
	nodes.Set(stationRoot, obj("", obj("h", "1", "t", "baja:Station")))
	return nodes
}

// durationClient serves a BooleanWritable (its own facets) and the station root (its sysInfo facets).
// station false leaves the station root unreadable; sysInfo "" gives the station no sysInfo node.
func durationClient(pointFacets string, station bool, sysInfo string) *loads {
	root := obj("h", "5", "t", "control:BooleanWritable")
	point := obj("", root)
	if pointFacets != "" {
		point.Set("facets", obj("t", "baja:Facets", "v", pointFacets))
	}
	nodes := obj(boolWritable, point)
	if station {
		st := obj("", obj("h", "1", "t", "baja:Station"))
		if sysInfo != "" {
			st.Set("sysInfo", obj("t", "baja:Facets", "v", sysInfo))
		}
		nodes.Set(stationRoot, st)
	}
	return &loads{nodes: nodes}
}

// #1186: the dry run of active/inactive states the duration the station will apply: the limit is the
// point's maxOverrideDuration, else the station's sysInfo one (WritableSupport.getMaxOverrideDuration,
// :294-326); a request of 0 or above the limit becomes the limit (:225-233).
func TestTheOverrideDryRunStatesTheEffectiveDuration(t *testing.T) {
	for _, tc := range []struct {
		name, point, sysInfo string
		station              bool
		extra                []any
		want                 []string
		not                  []string
	}{
		{"facet 60 s, request 0", "maxOverrideDuration=r:60000", "", true, nil,
			[]string{"requested 0 ms", "maxOverrideDuration 60000 ms", "effective 60000 ms"}, []string{"no expiry", "clamped"}},
		{"request above the facet", "maxOverrideDuration=r:60000", "", true, []any{"duration_ms", pyjson.IntLiteral("120000")},
			[]string{"requested 120000 ms", "maxOverrideDuration 60000 ms", "effective 60000 ms", "clamped"}, nil},
		{"request within the facet", "maxOverrideDuration=r:60000", "", true, []any{"duration_ms", pyjson.IntLiteral("30000")},
			[]string{"requested 30000 ms", "effective 30000 ms"}, []string{"clamped"}},
		{"no facet on the point, one on sysInfo", "", "maxOverrideDuration=r:90000", true, nil,
			[]string{"maxOverrideDuration 90000 ms", "sysInfo", "effective 90000 ms"}, []string{"no expiry"}},
		{"the point's facet wins over sysInfo", "maxOverrideDuration=r:60000", "maxOverrideDuration=r:90000", true, nil,
			[]string{"effective 60000 ms"}, []string{"90000"}},
		{"no facet anywhere, request 0", "", "", true, nil, []string{"no expiry"}, nil},
		{"no sysInfo facets at all, request 5 s", "", "trueText=s:On", true, []any{"duration_ms", pyjson.IntLiteral("5000")},
			[]string{"effective 5000 ms"}, []string{"clamped"}},
		{"facet 0 on the point, sysInfo not consulted", "maxOverrideDuration=r:0", "maxOverrideDuration=r:90000", true, nil,
			[]string{"no expiry"}, []string{"90000"}},
		{"facet unreadable: station not served", "", "", false, nil,
			[]string{"could not be read", "effective duration is unknown"}, []string{"no expiry", "effective 0"}},
		{"facet unreadable: not a duration", "maxOverrideDuration=r:soon", "", true, nil,
			[]string{"could not be read"}, []string{"no expiry"}},
	} {
		for _, action := range []string{"active", "inactive"} {
			args := obj("ord", boolWritable, "action", action)
			for i := 0; i < len(tc.extra); i += 2 {
				args.Set(tc.extra[i].(string), tc.extra[i+1])
			}
			p, err := writeops.InvokeAction.Plan(durationClient(tc.point, tc.station, tc.sysInfo), args)
			if err != nil {
				t.Fatalf("%s/%s: the dry run refused: %v", tc.name, action, err)
			}
			notes := js(t, p.Notes)
			for _, w := range tc.want {
				if !strings.Contains(notes, w) {
					t.Errorf("%s/%s: notes lack %q: %s", tc.name, action, w, notes)
				}
			}
			for _, w := range tc.not {
				if strings.Contains(notes, w) {
					t.Errorf("%s/%s: notes hold %q: %s", tc.name, action, w, notes)
				}
			}
		}
	}
}

// The override action shares WritableSupport.override and its clamp.
func TestTheNumericOverrideDryRunStatesTheEffectiveDuration(t *testing.T) {
	c := durationClient("maxOverrideDuration=r:60000", true, "")
	c.nodes.Set(boolWritable, obj("", obj("h", "5", "t", "control:NumericWritable"), "facets",
		obj("t", "baja:Facets", "v", "maxOverrideDuration=r:60000")))
	p, err := writeops.InvokeAction.Plan(c, obj("ord", boolWritable, "action", "override", "arg", pyjson.FloatNumber(3.0)))
	if err != nil {
		t.Fatal(err)
	}
	if notes := js(t, p.Notes); !strings.Contains(notes, "effective 60000 ms") {
		t.Errorf("notes: %s", notes)
	}
}
