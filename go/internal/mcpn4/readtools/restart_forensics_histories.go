package readtools

import (
	"sort"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// rfGap is a history whose last record before the boot is older than its interval.
type rfGap struct {
	id, ext       string
	last          time.Time
	gap, interval time.Duration
	threshold     time.Duration
}

// rfGaps is the histories section: the busiest histories read and the gaps found.
type rfGaps struct {
	section *pyjson.Object
	found   []rfGap
	checked int
}

// rfHistories reads the history extensions once and, for the top busiest regular ones (shortest interval),
// the last record before the boot; a gap is a last record older than the interval, plus rfSlack, before it.
func (t *Tools) rfHistories(run *haRun, boot time.Time, top int) (*rfGaps, error) {
	if boot.IsZero() {
		return &rfGaps{section: notCheckedSection("the boot time is not known")}, nil
	}
	_, _, rows, cut, query, err := run.extSelect()
	if err != nil {
		section, err := t.failed(err)
		return &rfGaps{section: section}, err
	}
	type cand struct {
		id, ext  string
		interval time.Duration
		last     string
	}
	var cands []cand
	for _, row := range rows {
		irregular, every, ok := bql.ParseCollectionInterval(cellText(row, "interval"))
		if id := strings.TrimSpace(cellText(row, "id")); ok && !irregular && id != "" && enabledCell(cellText(row, "enabled")) == true {
			cands = append(cands, cand{id, cellText(row, "path"), every, strings.TrimSpace(cellText(row, "last"))})
		}
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].interval < cands[j].interval })
	g := &rfGaps{}
	reads := 0
	for _, c := range cands[:min(top, len(cands))] {
		last, ok := bql.ParseAbsTime(c.last)
		if !ok || last.After(boot) {
			if last, ok, err = t.rfRecordBefore(c.id, boot, run.timeout); err != nil {
				section, err := t.failed(err)
				return &rfGaps{section: section}, err
			}
			reads++
		}
		if !ok {
			continue // no record before the boot: a history younger than the boot
		}
		g.checked++
		if gap := boot.Sub(last); gap > c.interval+rfSlack {
			g.found = append(g.found, rfGap{c.id, c.ext, last, gap, c.interval, c.interval + rfSlack})
		}
	}
	gaps := []any{}
	for _, x := range g.found {
		gaps = append(gaps, obj("history_id", x.id, "ext", x.ext, "interval", spanText(x.interval), "last_before_boot", rfAt(x.last),
			"gap", spanText(x.gap), "threshold", spanText(x.threshold)))
	}
	g.section = obj("status", spyOK, "considered", len(cands), "checked", g.checked, "top", top, "gaps", gaps, "record_reads", reads,
		"extensions_truncated", cut, "query", query)
	return g, nil
}
