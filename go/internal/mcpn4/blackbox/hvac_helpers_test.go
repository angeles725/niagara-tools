package blackbox

// Helpers of the n4_hvac_faults tests: fixture histories on the fake station, one route per history.

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	hvStart = "2026-11-16T10:00:00.000-06:00"
	hvEnd   = "2026-11-16T11:00:00.000-06:00"
)

// hvHist is a summary-query answer (newest first, as the station orders it) from "minute:value" pairs
// on 2026-11-16 from 10:00 at -06:00; a minute past 59 rolls into the next hour.
func hvHist(pairs ...string) []byte {
	var b strings.Builder
	b.WriteString("\xef\xbb\xbfTimestamp,Value,Status\n")
	for i := len(pairs) - 1; i >= 0; i-- {
		m, v, _ := strings.Cut(pairs[i], ":")
		min := 0
		for _, c := range m {
			min = min*10 + int(c-'0')
		}
		b.WriteString("2026-11-16T" + two(10+min/60) + ":" + two(min%60) + ":00.000-06:00," + v + ",{ok}\n")
	}
	return []byte(b.String())
}

func two(n int) string { return string(rune('0'+n/10)) + string(rune('0'+n%10)) }

// hvRig is a connected rig whose station answers each history of names (name -> pairs), and 404s the rest.
func hvRig(t *testing.T, hist map[string][]string) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := servletRig(t, nil)
	var routes []boxstation.OrdRoute
	for name, pairs := range hist {
		routes = append(routes, boxstation.OrdRoute{Needle: "/FakeStation/" + name + "?", Body: hvHist(pairs...)})
	}
	routeOrds(sv, routes...)
	return r, sv
}

// hvCall runs n4_hvac_faults over the fixed window with one rule.
func hvCall(r *Rig, rule string, spec Args) map[string]any {
	return r.Srv.OK("n4_hvac_faults", Args{"rules": Args{rule: spec}, "start": hvStart, "end": hvEnd})
}

func hvJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// hvSection is the rule's section of a reply.
func hvSection(t *testing.T, out map[string]any, rule string) map[string]any {
	t.Helper()
	s, ok := out[rule].(map[string]any)
	if !ok {
		t.Fatalf("no section %s in %v", rule, out)
	}
	return s
}

func hvSummary(out map[string]any, rule string) string {
	s, _ := out["summary"].(map[string]any)
	line, _ := s[rule].(string)
	return line
}
