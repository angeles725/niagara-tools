package readtools_test

// n4_neql_cost_probe (#1315): one NEQL select timed on a bounded subtree, from a fake station with a fake
// clock (each NEQL request advances it by the next figure of the series). Read-only: a count of the
// components, the select itself and one load of the TagDictionaryService.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

const probeService = "station:|slot:/Services/TagDictionaryService"

// tickClient advances the server's fake clock by the next of ms on each NEQL request.
type tickClient struct {
	readtools.Client
	s    *readtoolstest.Server
	ms   []float64
	next *int
}

func (c tickClient) GetOrd(ord string, timeout float64, maxBytes int) (string, bool, error) {
	if strings.Contains(ord, "|neql:") {
		c.s.Now += c.ms[*c.next] / 1000
		*c.next++
	}
	return c.Client.GetOrd(ord, timeout, maxBytes)
}

// probeRig connects a station of components components whose NEQL answers take ms milliseconds each.
func probeRig(t *testing.T, components string, ms ...float64) (*readtoolstest.Server, *readtoolstest.Station) {
	t.Helper()
	st := readtoolstest.NewStation()
	st.NoAbout = true
	st.OrdRoutes = []readtoolstest.OrdRoute{
		{Needle: "select count(*)", Body: "count(toString)\n" + components + "\n"},
		{Needle: "|neql:", Body: neqlBody}}
	st.Trees = map[string]*pyjson.Object{probeService: nodes([]any{"", "h", "h-tds"},
		[]any{"indexedTags", "t", "baja:String", "v", "n:type,hs:equip"}, []any{"impliedIndex", "t", "baja:Boolean", "v", "true"},
		[]any{"hs", "t", "tagdictionary:TagDictionary", "h", "h-hs"})}
	s := readtoolstest.NewServer(st, session.Config{})
	n := 0
	readtools.Register(s.Server, &readtools.Tools{Ctx: s.Ctx, ServerVersion: "test",
		NewClient: func(cfg box.Config, hook func(*box.Error)) (readtools.Client, error) {
			c, err := st.Factory(cfg, hook)
			return tickClient{Client: c, s: s, ms: ms, next: &n}, err
		}})
	s.Connect(t)
	return s, st
}

func probeArgs(extra ...any) []any {
	return append([]any{"neql", `n:type = "control:NumericPoint"`, "base_ord", "station:|slot:/Drivers"}, extra...)
}

func TestNeqlCostProbeTimesEachRunAndGivesMsPerThousandComponents(t *testing.T) {
	s, st := probeRig(t, "2000", 400, 200, 300)
	out := callOK(t, s, "n4_neql_cost_probe", probeArgs("repeat", pyjson.IntLiteral("3"))...)
	for k, want := range map[string]string{"components": "2000", "repeat": "3", "elapsed_ms": "[400, 200, 300]", "matches": "2",
		"ms_per_1000": "150.0", "base_ord": `"station:|slot:/Drivers"`} {
		if got := marshal(t, get(out, k)); got != want {
			t.Errorf("%s = %s, want %s", k, got, want)
		}
	}
	if got := marshal(t, get(out, "index_settings")); got != `{"indexedTags": "n:type,hs:equip", "impliedIndex": "true"}` {
		t.Errorf("index_settings = %s", got) // the dictionaries below the service are not settings
	}
	if note, _ := get(out, "timing_note").(string); !strings.Contains(note, "tool's side") || !strings.Contains(note, "BOX round trip") {
		t.Errorf("timing_note %q", note)
	}
	if note, _ := get(out, "load_note").(string); !strings.Contains(note, "engine") {
		t.Errorf("load_note %q", note)
	}
	var neql int
	for _, r := range st.OrdRequests {
		if strings.Contains(r.Ord, `|neql:n:type = "control:NumericPoint"|view:file:ITableToCsv`) &&
			strings.HasPrefix(r.Ord, "station:|slot:/Drivers|") {
			neql++
		}
	}
	if neql != 3 || len(st.OrdRequests) != 4 {
		t.Errorf("neql requests %d of %d: %v", neql, len(st.OrdRequests), st.OrdRequests)
	}
}

func TestNeqlCostProbeRefusesABaseAboveTheCapWithTheNumberOfComponentsFound(t *testing.T) {
	s, st := probeRig(t, "10001")
	text := callFail(t, s, "n4_neql_cost_probe", probeArgs()...)
	if !strings.Contains(text, "10001") || !strings.Contains(text, "10000") || !strings.Contains(text, "station:|slot:/Drivers") {
		t.Errorf("refusal %q", text)
	}
	if len(st.OrdRequests) != 1 || strings.Contains(st.OrdRequests[0].Ord, "|neql:") { // only the count was sent
		t.Errorf("requests %v", st.OrdRequests)
	}
}

func TestNeqlCostProbeRefusesAQueryThatIsNotARead(t *testing.T) {
	s, st := probeRig(t, "10")
	text := callFail(t, s, "n4_neql_cost_probe", "neql", "n:type|bql:select name", "base_ord", "station:|slot:/Drivers")
	if !strings.Contains(text, "'|'") || len(st.OrdRequests) != 0 {
		t.Errorf("refusal %q, requests %v", text, st.OrdRequests)
	}
}

func TestNeqlCostProbeRefusesRepeatsAboveTheCapAndNeedsABase(t *testing.T) {
	for _, repeat := range []string{"0", "6"} {
		s, st := probeRig(t, "10")
		reply := rpcError(t, s, "n4_neql_cost_probe", probeArgs("repeat", pyjson.IntLiteral(repeat))...)
		if !strings.Contains(reply, "repeat") || len(st.OrdRequests) != 0 {
			t.Errorf("repeat %s: %s, requests %v", repeat, reply, st.OrdRequests)
		}
	}
	s, _ := probeRig(t, "10")
	rpcError(t, s, "n4_neql_cost_probe", "neql", "n:type")
}

func TestNeqlCostProbeLeavesTheIndexSettingsNullWithANoteWhenTheServiceIsUnread(t *testing.T) {
	s, st := probeRig(t, "2000", 100)
	st.Trees[probeService] = nil
	out := callOK(t, s, "n4_neql_cost_probe", probeArgs("repeat", pyjson.IntLiteral("1"))...)
	if get(out, "index_settings") != nil || marshal(t, get(out, "ms_per_1000")) != "50.0" {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
	if note, _ := get(out, "index_settings_note").(string); !strings.Contains(note, "TagDictionaryService") {
		t.Errorf("index_settings_note %q", note)
	}
}
