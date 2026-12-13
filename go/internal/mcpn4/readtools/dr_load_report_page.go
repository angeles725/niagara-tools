package readtools

import (
	"sort"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/spy"
)

// The page of n4_dr_load_report. The layout of the rows was not read on a controller: the events are the
// rows of the table that has a path column (a header holding "path"), with an optional source column
// (a header holding "source", else "component") and bytes column (a header holding "bytes" or "size");
// the alarm events are the table titled "Alarm Events Recently Recorded". A page without such a
// table is unrecognized, never an empty load.

// drEvent is one recorded event: its source, the slot path it names and its size when the row gave one.
type drEvent struct {
	source, slot string
	size         int64
	sized        bool
}

// drGroup is the events of one source and slot.
type drGroup struct {
	source, slot string
	events       int
	size         int64
	sized        bool
}

func (g drGroup) bytes() any {
	if g.sized {
		return g.size
	}
	return nil
}

func drColumn(header []string, words ...string) int {
	for i, h := range header {
		for _, w := range words {
			if strings.Contains(strings.ToLower(h), w) {
				return i
			}
		}
	}
	return -1
}

// drParse reads the events and the alarm table; found is false when no table has a path column.
func drParse(page *spy.Page) (events []drEvent, found bool, alarm *spy.Table) {
	for i := range page.Tables {
		tb := &page.Tables[i]
		if strings.Contains(strings.ToLower(tb.Title), "alarm events recently recorded") {
			alarm = tb
			continue
		}
		path := drColumn(tb.Header, "path")
		if path < 0 || found {
			continue
		}
		found = true
		src, size := drColumn(tb.Header, "source"), drColumn(tb.Header, "bytes", "size")
		for _, row := range tb.Rows {
			if len(row) != len(tb.Header) {
				continue
			}
			e := drEvent{source: "component", slot: strings.TrimSpace(row[path])}
			if src >= 0 {
				e.source = strings.TrimSpace(row[src])
			}
			if size >= 0 {
				e.size, e.sized = drNumber(row[size])
			}
			events = append(events, e)
		}
	}
	return events, found, alarm
}

func drNumber(cell string) (int64, bool) {
	n, err := strconv.ParseInt(strings.TrimSpace(strings.NewReplacer(",", "", ".", "").Replace(cell)), 10, 64)
	return n, err == nil
}

// drRank groups the events by source and slot, most events first, then most bytes, then by path.
func drRank(events []drEvent) []drGroup {
	index, out := map[[2]string]int{}, []drGroup{}
	for _, e := range events {
		k := [2]string{e.source, e.slot}
		i, ok := index[k]
		if !ok {
			i = len(out)
			index[k] = i
			out = append(out, drGroup{source: e.source, slot: e.slot})
		}
		out[i].events++
		if e.sized {
			out[i].size, out[i].sized = out[i].size+e.size, true
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.events != b.events {
			return a.events > b.events
		}
		if a.size != b.size {
			return a.size > b.size
		}
		return a.slot < b.slot
	})
	return out
}

// drAlarm is the alarm events item: the rows of the table as found, or null with a note.
func drAlarm(tb *spy.Table) any {
	if tb == nil {
		return obj("count", nil, "note", "the page holds no 'Alarm Events Recently Recorded' table")
	}
	rows := []any{}
	for _, r := range tb.Rows {
		rows = append(rows, strs(r))
	}
	return obj("count", len(tb.Rows), "header", strs(tb.Header), "rows", rows)
}

func drTitles(page *spy.Page) []string {
	var out []string
	for _, tb := range page.Tables {
		out = append(out, pyjson.StrRepr(tb.Title))
	}
	return out
}
