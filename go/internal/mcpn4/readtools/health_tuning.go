package readtools

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// tuning=true extends the drivers section: each network entry gets its tuning policies, the
// proxy points on each and findings on them. One request (the policy select); the points per
// policy come from the points rows the call already holds. A value the station did not give is
// null, and no finding rests on it.

// healthQueriesFor is the status queries of the call: with tuning, the points query also reads
// the policy name of each proxy.
func healthQueriesFor(tuning bool) []healthQuery {
	queries := append([]healthQuery{}, healthQueries...)
	if tuning {
		for i := range queries {
			if queries[i].proxy {
				queries[i].query, queries[i].policy = tuningPointsQuery, true
			}
		}
	}
	return queries
}

// addTuning adds tuning (and tuning_note when null) to each network entry of drivers; points are
// the rows of the points section, with their Policy column. err is only an error that fails the
// whole call.
func (t *Tools) addTuning(drivers *pyjson.Object, points []*pyjson.Object, base string, maxRows, timeout int) error {
	networks, _ := lookup(drivers, "networks").([]any)
	nets := map[string]bool{}
	for _, n := range networks {
		nets[cellText(n.(*pyjson.Object), "network")] = true
	}
	columns, raw, _, _, err := t.query(base, tuningSelect, maxRows, timeout)
	var rows []*pyjson.Object
	if err == nil {
		rows, err = bql.ByPosition(columns, raw, tuningColumns)
	}
	if err != nil {
		section, err := t.sectionError(err)
		if err != nil {
			return err
		}
		for _, n := range networks {
			n.(*pyjson.Object).Set("tuning", nil)
			n.(*pyjson.Object).Set("tuning_note", fmt.Sprintf(tuningFailed, cellText(section, "error")))
		}
		return nil
	}
	policies := map[string][]*pyjson.Object{}
	for _, row := range rows {
		if owner := ownerOf(nets, cellText(row, "Slot Path")); owner != "" {
			policies[owner] = append(policies[owner], row)
		}
	}
	used := map[string]map[string]int{} // network -> policy name -> proxy points
	for _, row := range points {
		if owner := ownerOf(nets, cellText(row, "Slot Path")); owner != "" && isProxyPoint(row) {
			if used[owner] == nil {
				used[owner] = map[string]int{}
			}
			used[owner][strings.TrimSpace(cellText(row, policyColumn))]++
		}
	}
	for _, n := range networks {
		entry := n.(*pyjson.Object)
		path := cellText(entry, "network")
		if len(policies[path]) == 0 {
			entry.Set("tuning", nil)
			entry.Set("tuning_note", tuningNone)
			continue
		}
		entry.Set("tuning", tuningEntry(policies[path], used[path]))
	}
	return nil
}

// tuningEntry is one network's policies, its unmatched points and its findings.
func tuningEntry(rows []*pyjson.Object, used map[string]int) *pyjson.Object {
	list, matched := make([]any, 0, len(rows)), map[string]bool{}
	allStaleZero, allWriteOnStart, onlyDefaults := true, true, len(rows) == 1
	for _, row := range rows {
		path := cellText(row, "Slot Path")
		name := path[strings.LastIndex(path, "/")+1:]
		matched[name] = true
		stale, minWrite := durationFigure(cellText(row, "Stale")), durationFigure(cellText(row, "MinWrite"))
		start, up, enabled := boolCell(cellText(row, "OnStart")), boolCell(cellText(row, "OnUp")), boolCell(cellText(row, "OnEnabled"))
		list = append(list, obj("policy", path, "name", name, "stale_time", textOrNull(cellText(row, "Stale")),
			"min_write_time", textOrNull(cellText(row, "MinWrite")), "max_write_time", textOrNull(cellText(row, "MaxWrite")),
			"write_on_start", start, "write_on_up", up, "write_on_enabled", enabled, "points", used[name]))
		allStaleZero = allStaleZero && stale == 0
		allWriteOnStart = allWriteOnStart && start == true
		onlyDefaults = onlyDefaults && stale == 0 && minWrite == 0 && start == true && up == true && enabled == true
	}
	unmatched := 0
	for name, n := range used {
		if !matched[name] {
			unmatched += n
		}
	}
	findings := []any{}
	for _, f := range []struct {
		on   bool
		text string
	}{{onlyDefaults, findingOnlyDefault}, {allStaleZero, findingStaleZero}, {allWriteOnStart, findingWriteStart}} {
		if f.on {
			findings = append(findings, f.text)
		}
	}
	return obj("policies", list, "points_unmatched", unmatched, "findings", findings)
}

// durationFigure is a duration cell in milliseconds, or -1 when the station did not give one.
func durationFigure(cell string) float64 {
	if ms, ok := durationMs(cell); ok {
		return ms
	}
	return -1
}

// boolCell is a boolean cell, nil when the station answered neither true nor false.
func boolCell(cell string) any {
	switch strings.ToLower(strings.TrimSpace(cell)) {
	case "true":
		return true
	case "false":
		return false
	}
	return nil
}
