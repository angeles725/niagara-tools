package readtools

import (
	"fmt"
	"sort"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The totals and the safe-state lists of n4_restart_readiness.

// verdictKey is the key a point counts under: its verdict, not_covered or no_verdict.
func (p *rdyPoint) verdictKey() string {
	switch {
	case p.verdict != "":
		return p.verdict
	case p.note == rdyNotCovered:
		return rdyKeyNotCovered
	}
	return rdyKeyNoVerdict
}

// totals counts the points per network and per verdict.
func (r *rdyRun) totals() *pyjson.Object {
	by, nets, order := map[string]int{}, map[string]map[string]int{}, []string{}
	for _, p := range r.points {
		by[p.verdictKey()]++
		key := "station:|" + p.network
		if p.network == "" {
			key = "unknown"
		}
		if nets[key] == nil {
			nets[key], order = map[string]int{}, append(order, key)
		}
		nets[key]["total"]++
		nets[key][p.verdictKey()]++
	}
	sort.Strings(order)
	byNet := pyjson.NewObject()
	for _, key := range order {
		verdicts := pyjson.NewObject()
		for _, v := range sortedKeys(nets[key]) {
			if v != "total" {
				verdicts.Set(v, nets[key][v])
			}
		}
		byNet.Set(key, obj("total", nets[key]["total"], "verdicts", verdicts))
	}
	verdicts := pyjson.NewObject()
	for _, v := range sortedKeys(by) {
		verdicts.Set(v, by[v])
	}
	return obj("points", len(r.points), "by_verdict", verdicts, "by_network", byNet)
}

func sortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// safeState is the three lists beside the verdicts, each {count, items, more}, or not_checked when a table they
// need was not read.
func (r *rdyRun) safeState() *pyjson.Object {
	var nullFallback, commLoss, noStart []*pyjson.Object
	for _, p := range r.points {
		if p.fallbackNull {
			nullFallback = append(nullFallback, obj("ord", "station:|"+p.path, "driver", nilIfEmpty(p.driver),
				"fact", "the Fallback is null: with no input giving a value the output is null"))
		}
	}
	for _, m := range r.modules {
		if v := boolCell(cellText(m, "commLoss")); v == false {
			commLoss = append(commLoss, obj("ord", "station:|"+cellText(m, "path"),
				"fact", "Enable Comm Loss Defaults is false: the outputs go OFF and 0 V 8 s after the controller is lost only when it is set (NdioBoardIOproperties.txt:20)"))
		}
	}
	keys := make([]string, 0, len(r.policies))
	for k := range r.policies {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if p := r.policies[k]; p.onNrio && p.start == false {
			noStart = append(noStart, obj("ord", "station:|"+p.path, "fact", "Write On Start is false on an NRIO network: nothing is written at the start"))
		}
	}
	return obj("null_fallback", r.listOr(nullFallback, rdyPointsT), "nrio_comm_loss_defaults_off", r.moduleList(commLoss),
		"nrio_write_on_start_false", r.listOr(noStart, rdyPolicies, rdyNetworks))
}

// listOr is the list of items, or not_checked when one of the tables it rests on was not read.
func (r *rdyRun) listOr(items []*pyjson.Object, tables ...string) *pyjson.Object {
	for _, table := range tables {
		if why := r.reasons[table]; why != "" {
			return obj("status", notChecked, "reason", fmt.Sprintf("the %s table was not read (%s)", table, why), "count", nil)
		}
	}
	return itemGroup(items, r.limit, false)
}

// moduleList is the NRIO module list: count 0 with a note when no NRIO driver was seen.
func (r *rdyRun) moduleList(items []*pyjson.Object) *pyjson.Object {
	if why := r.reasons[rdyModules]; why != "" {
		return r.listOr(nil, rdyModules)
	}
	out := itemGroup(items, r.limit, false)
	if r.modules == nil {
		out.Set("note", "no NRIO network or point was found, so the NRIO modules were not asked for")
	}
	return out
}
