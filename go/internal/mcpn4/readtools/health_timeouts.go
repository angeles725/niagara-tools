package readtools

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// addTimeouts adds timeouts (a read, a computed and a basis) to each network entry of drivers, or null
// with timeouts_note when its slots cannot be read. At most one select per network type present
// (health_timeouts_data.go); err is only an error that fails the whole call.
func (t *Tools) addTimeouts(drivers *pyjson.Object, base string, maxRows, timeout int) error {
	networks, _ := lookup(drivers, "networks").([]any)
	rows, failed := map[string]map[string]*pyjson.Object{}, map[string]string{}
	for _, typ := range timeoutTypes {
		if !hasNetworkType(networks, typ) {
			continue
		}
		found, why, err := t.timeoutRows(typ, base, maxRows, timeout)
		if err != nil {
			return err
		}
		rows[typ], failed[typ] = found, why
	}
	for _, n := range networks {
		entry := n.(*pyjson.Object)
		typ, path := cellText(entry, "type"), cellText(entry, "network")
		src, known := timeoutSources[typ]
		row := rows[typ][path]
		switch {
		case !known:
			setTimeoutsNull(entry, fmt.Sprintf(timeoutsNotRead, typ))
		case failed[typ] != "":
			setTimeoutsNull(entry, fmt.Sprintf(timeoutsFailed, typ, failed[typ]))
		case row == nil:
			setTimeoutsNull(entry, fmt.Sprintf(timeoutsNoRow, src.query))
		default:
			entry.Set("timeouts", timeoutsOf(entry, row, src.bacnet))
		}
	}
	return nil
}

func hasNetworkType(networks []any, typ string) bool {
	for _, n := range networks {
		if cellText(n.(*pyjson.Object), "type") == typ {
			return true
		}
	}
	return false
}

func setTimeoutsNull(entry *pyjson.Object, note string) {
	entry.Set("timeouts", nil)
	entry.Set("timeouts_note", note)
}

// timeoutRows runs the select of one network type: its rows by network path, or the text of its failure.
func (t *Tools) timeoutRows(typ, base string, maxRows, timeout int) (map[string]*pyjson.Object, string, error) {
	src := timeoutSources[typ]
	columns, raw, _, _, err := t.query(base, src.query, maxRows, timeout)
	var rows []*pyjson.Object
	if err == nil {
		rows, err = bql.ByPosition(columns, raw, src.columns)
	}
	if err != nil {
		section, err := t.sectionError(err)
		return nil, cellText(section, "error"), err
	}
	out := map[string]*pyjson.Object{}
	for _, row := range rows {
		path := cellText(row, "Slot Path")
		if src.bacnet { // the local device: the network is its parent
			path = parentPath(path)
		}
		out[path] = row
	}
	return out, "", nil
}

// timeoutsOf is the timeouts of one network from its row: the slots as read, the figures computed from
// them (null when a slot they need is not a figure) and what they are compared with.
func timeoutsOf(entry, row *pyjson.Object, bacnet bool) *pyjson.Object {
	var read *pyjson.Object
	var oneMs, downMs any // milliseconds of one unanswered request and until the device is down
	if bacnet {
		timeoutMs, retries := durationCell(row, "Apdu"), intOrNull(cellText(row, "Retries"))
		read = obj("apdu_timeout", textOrNull(cellText(row, "Apdu")), "apdu_timeout_ms", timeoutMs,
			"number_of_apdu_retries", retries)
		oneMs = costMs(timeoutMs, retries)
	} else {
		timeoutMs, retries, maxFails := durationCell(row, "Timeout"), intOrNull(cellText(row, "Retry")), intOrNull(cellText(row, "MaxFails"))
		read = obj("retry_count", retries, "response_timeout", textOrNull(cellText(row, "Timeout")),
			"response_timeout_ms", timeoutMs, "max_fails_until_device_down", maxFails,
			"inter_message_delay", textOrNull(cellText(row, "Delay")), "inter_message_delay_ms", durationCell(row, "Delay"))
		oneMs = costMs(timeoutMs, retries)
		downMs = costMs(oneMs, maxFails)
	}
	computed := obj("one_unanswered_request_s", seconds(oneMs), "until_device_down_s", seconds(downMs))
	return obj("read", read, "computed", computed, "basis", timeoutsBasis,
		"warnings", timeoutWarnings(entry, oneMs))
}

// durationCell is a cell as milliseconds, null for no text or text that is no duration.
func durationCell(row *pyjson.Object, key string) any {
	text := strings.TrimSpace(cellText(row, key))
	if text == "" || strings.EqualFold(text, "null") {
		return nil
	}
	if ms, ok := durationMs(text); ok {
		return numOut(ms)
	}
	return nil
}

// costMs is ms x (count + 1), null when either is not a figure.
func costMs(ms, count any) any {
	v, ok := number(ms)
	n, okN := number(count)
	if !ok || !okN {
		return nil
	}
	return numOut(v * (n + 1))
}

// number is a reply figure (a whole number or a float) as a float.
func number(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case float64:
		return n, true
	}
	return 0, false
}

// seconds is a millisecond figure as seconds, null when it is not one.
func seconds(ms any) any {
	if v, ok := number(ms); ok {
		return numOut(v / 1000)
	}
	return nil
}
