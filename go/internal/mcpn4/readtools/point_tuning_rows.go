package readtools

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/spy"
)

// ptsRows are the name/value rows of the ProxyExt table of page, and of the table a BACnet proxy extension prints
// after the Properties table ("BacnetProxyExt": lastWriteLevel, lastReadError, subState, prioritizedPV; read on a
// 4.15.6.20 station, #1281); found is false when the page has no ProxyExt table.
func ptsRows(page *spy.Page) (map[string]string, bool) {
	rows, found := map[string]string{}, false
	for _, tb := range page.Tables {
		title := strings.TrimSpace(tb.Title)
		if !strings.EqualFold(title, ptsTable) && !strings.EqualFold(title, ptsBacnetTable) {
			continue
		}
		found = found || strings.EqualFold(title, ptsTable)
		for _, r := range tb.Rows {
			if len(r) >= 2 {
				rows[strings.TrimSpace(r[0])] = strings.TrimSpace(strings.Join(r[1:], " "))
			}
		}
	}
	return rows, found
}

var ageRe = regexp.MustCompile(`^(-?\d+(?:\.\d+)?)\s*(ms|sec|s)$`)

// ptsAge is a printed time since an event ("null", "<n>ms" or "<n>sec") in seconds; ok is false for any other text.
func ptsAge(text string) (any, bool) {
	if text == "null" {
		return nil, true
	}
	m := ageRe.FindStringSubmatch(text)
	if m == nil {
		return nil, false
	}
	n, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return nil, false
	}
	if m[2] == "ms" {
		n /= 1000
	}
	return roundTo(n, 6), true
}

func ptsBool(text string, present bool) any {
	switch text {
	case "true":
		return true
	case "false":
		return false
	}
	return nil
}

// ptsText is a printed value, null when the row is absent or prints null.
func ptsText(text string, present bool) any {
	if !present || text == "null" {
		return nil
	}
	return text
}

// ptsFill sets the reply's fields from the rows and returns the notes (a row read as null with its reason).
func ptsFill(out *pyjson.Object, rows map[string]string) []any {
	notes := []any{}
	get := func(name string) (string, bool) { v, ok := rows[name]; return v, ok }
	boolRow := func(key, name string) { v, ok := get(name); out.Set(key, ptsBool(v, ok)) }
	textRow := func(key, name string) { v, ok := get(name); out.Set(key, ptsText(v, ok)) }
	ageRow := func(key string, names ...string) {
		for _, name := range names {
			v, ok := get(name)
			if !ok {
				continue
			}
			age, good := ptsAge(v)
			if !good {
				notes = append(notes, name+" prints "+pyjson.StrRepr(v)+", not null, <n>ms or <n>sec: "+key+" is null")
			}
			out.Set(key, age)
			return
		}
		out.Set(key, nil)
	}
	boolRow("fatal_fault", "fatalFault")
	boolRow("stale", "stale")
	textRow("read_fault", "readFault")
	textRow("write_fault", "writeFault")
	ageRow("last_working_age_s", "lastWorking")
	boolRow("subscribed", "tuning.subscribed")
	ageRow("read_age_s", "tuning.readTicks")
	ageRow("write_age_s", "tuning.writeTicks")
	ageRow("write_desired_age_s", "tuning.wrieDesiredTicks", "tuning.writeDesiredTicks")
	boolRow("write_pending", "tuning.writePending")
	textRow("state", "tuning.state")
	if v, ok := get("tuning.processId"); ok {
		if n, err := strconv.Atoi(v); err == nil {
			out.Set("process_id", n)
		}
	}
	out.Set("bacnet", ptsBacnet(rows))
	return notes
}

// ptsBacnet is the rows only a BACnet proxy extension prints, as printed, null when the page has none of them.
func ptsBacnet(rows map[string]string) any {
	keys := [][2]string{{"last_write_level", "lastWriteLevel"}, {"last_read_error", "lastReadError"},
		{"sub_state", "subState"}, {"prioritized_pv", "prioritizedPV"}}
	out, has := pyjson.NewObject(), false
	for _, k := range keys {
		v, ok := rows[k[1]]
		has = has || ok
		out.Set(k[0], ptsText(v, ok))
	}
	if !has {
		return nil
	}
	return out
}
