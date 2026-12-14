package readtools

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// poll=true extends the drivers section: each network entry gets the statistics of its poll
// scheduler. Two requests, one select per scheduler type, sent only when the option is on.
// A figure the station did not give (the "-" of a scheduler that has not polled) is null.

// pollResult is the rows of one select by network path, or the text of its failure.
type pollResult struct {
	rows   map[string][]*pyjson.Object
	failed string
}

// addPollStatistics adds poll (and poll_note when null) to each network entry of drivers; err
// is only an error that fails the whole call.
func (t *Tools) addPollStatistics(drivers *pyjson.Object, base string, maxRows, timeout int) error {
	networks, _ := lookup(drivers, "networks").([]any)
	nets := map[string]bool{}
	for _, n := range networks {
		nets[cellText(n.(*pyjson.Object), "network")] = true
	}
	results := make([]pollResult, 0, len(pollSources))
	for _, source := range pollSources {
		res, err := t.pollRows(source, base, maxRows, timeout, nets)
		if err != nil {
			return err
		}
		results = append(results, res)
	}
	for _, n := range networks {
		entry := n.(*pyjson.Object)
		path := cellText(entry, "network")
		list, failures := []any{}, []string{}
		for i, res := range results {
			for _, row := range res.rows[path] {
				list = append(list, pollEntry(pollSources[i], row))
			}
			if res.failed != "" {
				failures = append(failures, fmt.Sprintf(pollQueryFailed, pollSources[i], res.failed))
			}
		}
		switch {
		case len(list) > 0:
			entry.Set("poll", list)
		case len(failures) > 0:
			entry.Set("poll", nil)
			entry.Set("poll_note", strings.Join(failures, "; "))
		default:
			entry.Set("poll", nil)
			entry.Set("poll_note", pollNone)
		}
	}
	return nil
}

// pollRows runs the select of one source and files its rows under the network above each.
func (t *Tools) pollRows(source, base string, maxRows, timeout int, nets map[string]bool) (pollResult, error) {
	columns, raw, _, _, err := t.query(base, pollSelect+source, maxRows, timeout)
	var rows []*pyjson.Object
	if err == nil {
		rows, err = bql.ByPosition(columns, raw, pollColumns)
	}
	if err != nil {
		section, err := t.sectionError(err)
		return pollResult{failed: cellText(section, "error")}, err
	}
	out := pollResult{rows: map[string][]*pyjson.Object{}}
	for _, row := range rows {
		if owner := ownerOf(nets, cellText(row, "Slot Path")); owner != "" {
			out.rows[owner] = append(out.rows[owner], row)
		}
	}
	return out, nil
}

// pollEntry is one scheduler row as the reply says it.
func pollEntry(source string, row *pyjson.Object) *pyjson.Object {
	var warnings []any
	busy, busyOK := busyPercent(cellText(row, "Busy"))
	measured := busyOK
	cycles := pyjson.NewObject()
	for _, g := range pollGroups {
		cycle, cycleOK := cycleMs(cellText(row, g.cycle))
		rate, rateOK := durationMs(cellText(row, g.rate))
		entry := obj("cycle_ms", nil, "rate_ms", nil, "cycle", dashOrNull(cellText(row, g.cycle)),
			"rate", textOrNull(cellText(row, g.rate)), "current_count", nil)
		held, countOK := currentCount(cellText(row, g.count))
		if countOK {
			entry.Set("current_count", held)
		}
		if cycleOK {
			measured = true
			entry.Set("cycle_ms", numOut(cycle))
		}
		if rateOK {
			entry.Set("rate_ms", numOut(rate))
		}
		if cycleOK && rateOK && countOK && held > 0 && cycle > rate {
			warnings = append(warnings, fmt.Sprintf(pollCycleWarning, g.name, msText(cycle), msText(rate)))
		}
		cycles.Set(g.name, entry)
	}
	if busyOK && busy >= pollBusyLimit {
		warnings = append([]any{fmt.Sprintf(pollBusyWarning, busy)}, warnings...)
	}
	out := obj("scheduler", cellText(row, "Slot Path"), "source", source, "measured", measured, "busy_percent", nil,
		"busy", dashOrNull(cellText(row, "Busy")), "average_poll", dashOrNull(cellText(row, "Average")),
		"total_polls", dashOrNull(cellText(row, "Total")), "cycles", cycles,
		"statistics_start", textOrNull(cellText(row, "Start")), "warnings", append([]any{}, warnings...))
	if busyOK {
		out.Set("busy_percent", busy)
	}
	return out
}
