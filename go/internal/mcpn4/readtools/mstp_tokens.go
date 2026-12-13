package readtools

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The counters option of n4_mstp_report: the Tokens child of each port. Slot reads only: it never sets
// parseAllMetrics, never invokes getStatistics or resetCounters. With parseAllMetrics false the reply
// has the two real slots and the text "enable Parse All Metrics to see the rest (a write)", and the
// class is not_measured.

// readTokenSlots is the numeric slots of the Tokens node at path under nodes, by name, for the
// counters this tool knows (the groups, the snapshots and the t_usage_ distribution).
func readTokenSlots(kids *pyjson.Object) map[string]float64 {
	out := map[string]float64{}
	known := map[string]bool{}
	for _, g := range tokenGroups {
		for _, n := range g.counters {
			known[n] = true
		}
	}
	for _, n := range tokenSnapshots {
		known[n] = true
	}
	for _, name := range kids.Keys() {
		if !known[name] && !strings.HasPrefix(name, tokensUsage) {
			continue
		}
		if f, err := strconv.ParseFloat(strings.TrimSpace(pyjson.Str(box.ChildValue(kids, name, ""))), 64); err == nil {
			out[name] = f
		}
	}
	return out
}

// tokensChild is the name of the port's Tokens child ("" when it has none).
func (p *mstpPort) tokensChild() string {
	for _, name := range box.Children(p.nodes, p.path).Keys() {
		if typ, _ := lookup(box.Node(p.nodes, p.path+"/"+name), "t").(string); strings.HasSuffix(typ, "Tokens") {
			return name
		}
	}
	return ""
}

// addTokens sets the port's tokens entry (and its findings) when counters=true.
func (t *Tools) addTokens(p *mstpPort, window int) error {
	child := p.tokensChild()
	if child == "" {
		p.entry.Set("tokens", nil)
		p.entry.Set("tokens_advice", tokensAddAdvice)
		return nil
	}
	path := p.path + "/" + child
	kids := box.Children(p.nodes, path)
	parse := strings.EqualFold(pyjson.Str(box.ChildValue(kids, tokensParseSlot, "false")), "true")
	tok := obj("child", child, "received_tokens", numberOrNull(box.ChildValue(kids, tokensRecv, nil)),
		"generated_tokens", numberOrNull(box.ChildValue(kids, tokensGen, nil)), "parse_all_metrics", parse,
		"lag_note", tokensLagNote)
	p.entry.Set("tokens", tok)
	if !parse {
		tok.Set("classification", classNotMeas)
		tok.Set("classification_label", tokensLabel)
		tok.Set("note", tokensEnableNote)
		return nil
	}
	first, second := readTokenSlots(kids), map[string]float64(nil)
	if window > 0 {
		t.sleep(float64(window))
		nodes, _, err := t.timedLoad(p.network+mstpPortsRoot+"/"+path, 1)
		if err != nil {
			section, err := t.sectionError(err)
			if err != nil {
				return err
			}
			tok.Set("window_note", fmt.Sprintf("the second reading failed (%s): no rate", cellText(section, "error")))
			window = 0
		} else {
			second = readTokenSlots(box.Children(nodes, ""))
		}
	}
	if window == 0 {
		second = first
	}
	c := classifyTokens(first, second, window > 0)
	tok.Set("counters", counterObject(first))
	if window > 0 {
		tok.Set("window_s", window)
		tok.Set("rates", ratesObject(first, second, window))
	}
	tok.Set("classification", c.class)
	tok.Set("classification_label", tokensLabel)
	tok.Set("classification_counters", usedObject(c.used))
	tok.Set("also", strs(c.also))
	if c.reason != "" {
		tok.Set("classification_note", c.reason)
	}
	p.compareWithCoprocessor(tok, first)
	return nil
}

func numberOrNull(v any) any {
	if v == nil {
		return nil
	}
	if f, err := strconv.ParseFloat(strings.TrimSpace(pyjson.Str(v)), 64); err == nil {
		return f
	}
	return nil
}

func counterObject(m map[string]float64) *pyjson.Object {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	o := pyjson.NewObject()
	for _, n := range names {
		o.Set(n, m[n])
	}
	return o
}

// ratesObject is the change per second of each counter read twice that moved.
func ratesObject(first, second map[string]float64, window int) *pyjson.Object {
	o := pyjson.NewObject()
	for _, n := range counterObject(first).Keys() {
		if d, ok := second[n]; ok && d != first[n] {
			o.Set(n, obj("change", d-first[n], "per_s", (d-first[n])/float64(window)))
		}
	}
	return o
}

func usedObject(used map[string][2]float64) *pyjson.Object {
	names := make([]string, 0, len(used))
	for n := range used {
		names = append(names, n)
	}
	sort.Strings(names)
	o := pyjson.NewObject()
	for _, n := range names {
		o.Set(n, obj("first", used[n][0], "second", used[n][1]))
	}
	return o
}
