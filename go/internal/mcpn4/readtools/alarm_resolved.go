package readtools

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// msg_text_resolved of n4_read_alarms [ev: retro lab-415-alarms-and-kit-module Δ6]: msg_text is the
// raw BFormat pattern of the record ("%alarmData.sourceName% HIGH %alarmData.presentValue%"), so
// one more fixed select reads the alarmData keys those patterns name and each %alarmData.<key>%
// is replaced by the station's own rendering of that column (a locale decimal comma included).
// The whole alarmData column is never parsed: its values hold commas.

const (
	alarmDataPrefix  = "alarmData."
	alarmDataMaxKeys = 20
	alarmDataNull    = "NULL" // what the station shows for a key the record does not hold
)

// Messages of the resolved text, as data.
const (
	msgResolvedFailed = "msg_text_resolved is null for the rows with %%alarmData.<key>%% tokens: the alarmData read failed: %s"
	msgResolvedShape  = "msg_text_resolved: the alarmData read answered %d column(s), expected %d"
	msgResolvedCapped = "msg_text_resolved read the first %d of %d distinct alarmData keys; the others stay as written and are listed in msg_text_unresolved"
)

// alarmDataKeyRE is a key the second select may name: no BQL of the record reaches the station.
var alarmDataKeyRE = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// alarmDataKey is the key of a %alarmData.<key>% script body.
func alarmDataKey(body string) (string, bool) {
	key, ok := strings.CutPrefix(body, alarmDataPrefix)
	return key, ok && alarmDataKeyRE.MatchString(key)
}

// alarmDataKeys are the distinct keys the texts name, in order of first appearance.
func alarmDataKeys(texts []string) []string {
	var keys []string
	seen := map[string]bool{}
	for _, text := range texts {
		scripts, _ := formatScripts(text)
		for _, body := range scripts {
			if key, ok := alarmDataKey(body); ok && !seen[key] {
				seen[key] = true
				keys = append(keys, key)
			}
		}
	}
	return keys
}

// resolveAlarmText is text with each %alarmData.<key>% replaced by values[key], and the distinct
// keys it could not replace (absent or NULL: the token stays as written). %% and every other
// script (%lexicon(...)%) stay as written, and so does a text BFormat cannot parse.
func resolveAlarmText(text string, values map[string]string) (string, []string) {
	if _, ok := formatScripts(text); !ok {
		return text, nil
	}
	var b strings.Builder
	var missing []string
	for i := 0; i < len(text); i++ {
		if text[i] != '%' {
			b.WriteByte(text[i])
			continue
		}
		if text[i+1] == '%' {
			b.WriteString("%%")
			i++
			continue
		}
		end := scriptEnd(text, i+1)
		key, isData := alarmDataKey(text[i+1 : end])
		if v, ok := values[key]; isData && ok && v != alarmDataNull {
			b.WriteString(v)
		} else {
			b.WriteString(text[i : end+1])
			if isData && !slices.Contains(missing, key) {
				missing = append(missing, key)
			}
		}
		i = end
	}
	return b.String(), missing
}

// alarmDataQuery is the one second select: the uuid and each key's column, over the first read's
// where clause and order, so the same newest records come back.
func alarmDataQuery(keys []string) string {
	cols := []string{"uuid"}
	for _, k := range keys {
		cols = append(cols, alarmDataPrefix+k)
	}
	return "select " + strings.Join(cols, ", ")
}

// resolveAlarmMessages adds msg_text_resolved (and msg_text_unresolved when a key stays) to each
// row. A row with no alarmData token gets msg_text itself. At most one more read, only when a
// token exists; when it fails the rows with tokens get null and the note says why, never a failed
// call. It answers the note ("" when none) and the read's milliseconds.
func (t *Tools) resolveAlarmMessages(rows []*pyjson.Object, where string, limit, timeout int) (string, int) {
	texts := make([]string, len(rows))
	for i, row := range rows {
		texts[i] = pyjson.Str(get(row, "msg_text"))
	}
	keys := alarmDataKeys(texts)
	note, elapsed := "", 0
	var byUUID map[string]map[string]string
	read := keys
	if len(read) > alarmDataMaxKeys {
		read = keys[:alarmDataMaxKeys]
		note = fmt.Sprintf(msgResolvedCapped, alarmDataMaxKeys, len(keys))
	}
	failed := false
	if len(read) > 0 {
		var err error
		byUUID, elapsed, err = t.readAlarmData(read, where, limit, timeout)
		if err != nil {
			failed, note = true, fmt.Sprintf(msgResolvedFailed, err.Error())
		}
	}
	for i, row := range rows {
		switch {
		case len(alarmDataKeys(texts[i:i+1])) == 0:
			row.Set("msg_text_resolved", texts[i])
		case failed:
			row.Set("msg_text_resolved", nil)
		default:
			resolved, missing := resolveAlarmText(texts[i], byUUID[pyjson.Str(get(row, "uuid"))])
			row.Set("msg_text_resolved", resolved)
			if len(missing) > 0 {
				row.Set("msg_text_unresolved", strs(missing))
			}
		}
	}
	return note, elapsed
}

// readAlarmData is the values of keys per record uuid, as the station renders each column.
func (t *Tools) readAlarmData(keys []string, where string, limit, timeout int) (map[string]map[string]string, int, error) {
	ord := bql.ComposeAlarmOrd(alarmDataQuery(keys), where, bql.AlarmOrder)
	columns, rows, _, ms, err := t.fetchHistory(ord, limit, timeout)
	if err != nil {
		return nil, ms, err
	}
	names := []string{"uuid"}
	for _, k := range keys {
		names = append(names, alarmDataPrefix+k)
	}
	if len(rows) > 0 && len(columns) != len(names) {
		return nil, ms, fmt.Errorf(msgResolvedShape, len(columns), len(names))
	}
	keyed, err := bql.ByPosition(columns, rows, names)
	if err != nil {
		return nil, ms, err
	}
	out := map[string]map[string]string{}
	for _, row := range keyed {
		values := map[string]string{}
		for _, k := range keys {
			values[k] = pyjson.Str(get(row, alarmDataPrefix+k))
		}
		out[pyjson.Str(get(row, "uuid"))] = values
	}
	return out, ms, nil
}
