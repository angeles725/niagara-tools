package readtools

import (
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/spy"
)

// The pages n4_poll_diagnostics reads and how their rows are taken: by name or by header, never by position.

// pdBaseTitles are the tables of a component's base page (row 20 of the spy pages by question): their name/value
// rows are slots, never counters.
var pdBaseTitles = map[string]bool{"properties": true, "actions": true, "topics": true, "knobs": true, "relationknobs": true,
	"subscribers": true, "spacenode": true, "tags implied": true, "tags direct": true, "relations implied": true, "debug": true, "license limits": true}

// pdCounterWords mark a row of a network page as a message counter.
var pdCounterWords = []string{"message", "crc", "lrc", "transaction", "partial", "timeout"}

// pdCounters is what one read of a basic or Modbus network page held: the counter rows (nil when it printed none)
// and the device transaction table (found false when the page has none).
type pdCounters struct {
	counters *pyjson.Object
	devices  []pdDevice
	found    bool
}

// pdDevice is one row of the device transaction table: the device and its cells by header.
type pdDevice struct {
	name  string
	cells *pyjson.Object
}

// pdFetch reads the page at tail below network n; a page that was not read is why.
func (r *pdRun) pdFetch(n pdNetwork, tail string) (*spy.Page, string, error) {
	names := []string{}
	for _, seg := range strings.Split(strings.Trim(n.path, "/"), "/") {
		names = append(names, bql.UnescapeSlot(seg))
	}
	if tail != "" {
		names = append(names, tail)
	}
	route, _, err := spy.ComponentRoute("/" + strings.Join(names, "/"))
	if err != nil {
		return nil, "", toolError("%s", err.Error())
	}
	r.requests++
	reply, page, err := r.t.spyFetch(route, spy.Limits{MaxRows: 2000}, box.MaxSpyBytes, r.timeout)
	if err != nil {
		return nil, "", err
	}
	if page == nil {
		return nil, pdWhy(reply, route), nil
	}
	return page, "", nil
}

// pdNumber is a printed number: an int, a float, null for NaN and Infinity, else the text as printed.
func pdNumber(text string) any {
	text = strings.TrimSpace(text)
	switch strings.ToLower(strings.TrimLeft(text, "+-")) {
	case "nan", "infinity", "inf":
		return nil
	}
	if i, err := strconv.ParseInt(text, 10, 64); err == nil {
		return int(i)
	}
	if f, err := strconv.ParseFloat(text, 64); err == nil {
		return f
	}
	return text
}

// pairs are the name/value rows of the tables of page that are not a base-page table.
func pdPairs(page *spy.Page) [][2]string {
	var out [][2]string
	for _, tb := range page.Tables {
		if pdBaseTitles[strings.ToLower(strings.TrimSpace(tb.Title))] || tb.Header != nil {
			continue
		}
		for _, row := range tb.Rows {
			if len(row) >= 2 {
				out = append(out, [2]string{strings.TrimSpace(row[0]), strings.TrimSpace(strings.Join(row[1:], " "))})
			}
		}
	}
	return out
}

// scan is the four numbers of the tuning-policy page, as printed.
func (r *pdRun) scan(n pdNetwork, notChecked *pyjson.Object) (any, error) {
	page, why, err := r.pdFetch(n, "tuningPolicies")
	if err != nil || page == nil {
		notChecked.Set("scan", why)
		return nil, err
	}
	have := map[string]string{}
	for _, p := range pdPairs(page) {
		have[p[0]] = p[1]
	}
	get := func(name string, number bool) any {
		v, ok := have[name]
		switch {
		case !ok || v == "null":
			return nil
		case number:
			return pdNumber(v)
		}
		return v
	}
	if len(have) == 0 || have["scanFrequency"] == "" && have["scanCount"] == "" {
		notChecked.Set("scan", "the tuningPolicies page prints none of scanFrequency, scanCount, lastScanDuration and proxyPointCount: nothing is guessed")
		return nil, nil
	}
	return obj("scan_frequency", get("scanFrequency", false), "scan_count", get("scanCount", true),
		"last_scan_duration", get("lastScanDuration", false), "proxy_point_count", get("proxyPointCount", true)), nil
}

// failing is the pingables currently failing, from the table of the monitor page; a page without the table lists none.
func (r *pdRun) failing(n pdNetwork, notChecked *pyjson.Object, notes *[]any) (any, error) {
	page, why, err := r.pdFetch(n, "monitor")
	if err != nil || page == nil {
		notChecked.Set("failing_pingables", why)
		return nil, err
	}
	items := []any{}
	found := false
	for _, tb := range page.Tables {
		if !strings.Contains(strings.ToLower(tb.Title), "pingables currently failing") {
			continue
		}
		found = true
		for _, row := range tb.Rows {
			if len(row) >= 3 {
				items = append(items, obj("pingable", row[0], "consecutive_ping_fails", pdNumber(row[1]), "status", row[2]))
			}
		}
	}
	if !found {
		*notes = append(*notes, "the monitor page printed no failing-pingables table: none failing at the read (a pingable is listed once a ping has failed: every pingFrequency, 5 minutes by default, so a device saved down can be missing for the first minutes after a start)")
	}
	return items[:min(len(items), r.limit)], nil
}
