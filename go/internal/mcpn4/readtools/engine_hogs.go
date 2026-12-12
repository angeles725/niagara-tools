package readtools

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/spy"
)

// The hogs item of the engine section: the first top rows of the Engine Hogs table, in the order
// the station gives them (most total time first).

var (
	hogTime = regexp.MustCompile(`^(\d+)ms\b`)
	hogAvg  = regexp.MustCompile(`^(\d+) us$`)
)

func isInt(s string) bool { _, err := strconv.Atoi(s); return err == nil }

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

// engineHogs reads the hogs page: the item, or nil and the note saying why.
func (t *Tools) engineHogs(top, timeout int) (any, string, error) {
	page, note, err := t.platformPage(engineHogs, timeout)
	if page == nil {
		return nil, note, err
	}
	for _, tb := range page.Tables {
		cols := map[string]int{}
		for _, name := range []string{engHogsRank, engHogsComp, engHogsType, engHogsTotal, engHogsCount, engHogsAvg} {
			cols[name] = slices.Index(tb.Header, name)
		}
		if slices.Contains(mapValues(cols), -1) {
			continue
		}
		return hogsItem(tb, cols, top, page), "", nil
	}
	return nil, fmt.Sprintf(engNoHogsTable, engineHogsSrc), nil
}

func mapValues(m map[string]int) []int {
	out := make([]int, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func hogsItem(tb spy.Table, cols map[string]int, top int, page *spy.Page) *pyjson.Object {
	items, listed := []any{}, 0
	var unread []string
	for _, row := range tb.Rows {
		if len(row) != len(tb.Header) {
			continue
		}
		listed++
		if len(items) >= top {
			continue
		}
		cell := func(name string) string { return strings.TrimSpace(row[cols[name]]) }
		item := obj("rank", nil, "component", cell(engHogsComp), "type", cell(engHogsType), "total_time_ms", nil,
			"total_count", nil, "average_us", nil)
		if isInt(cell(engHogsRank)) {
			item.Set("rank", atoi(cell(engHogsRank)))
		} else {
			unread = append(unread, engHogsRank)
		}
		if m := hogTime.FindStringSubmatch(cell(engHogsTotal)); m != nil {
			item.Set("total_time_ms", atoi(m[1]))
		} else {
			unread = append(unread, engHogsTotal)
		}
		if isInt(cell(engHogsCount)) {
			item.Set("total_count", atoi(cell(engHogsCount)))
		} else {
			unread = append(unread, engHogsCount)
		}
		if m := hogAvg.FindStringSubmatch(cell(engHogsAvg)); m != nil {
			item.Set("average_us", atoi(m[1]))
		} else {
			unread = append(unread, engHogsAvg)
		}
		items = append(items, item)
	}
	out := obj("top", top, "listed", listed, "truncated", listed > top, "items", items)
	notes := []string{engHogsNoteText}
	if len(unread) > 0 {
		notes = append(notes, fmt.Sprintf(engUnreadCells, strings.Join(unread, ", ")))
	}
	if cut := pageRowsCut(page); cut != "" {
		notes = append(notes, fmt.Sprintf(engHogsCut, cut))
	}
	out.Set("note", strings.Join(notes, "; "))
	out.Set("source", engineHogsSrc)
	return out
}
