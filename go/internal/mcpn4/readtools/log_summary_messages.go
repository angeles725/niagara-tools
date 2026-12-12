package readtools

import (
	"fmt"
	"sort"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// logMessages is the messages option of n4_log_summary: the most frequent messages of one
// logger (logger and where already checked). A failed read leaves top null with a note; the
// rest of the reply stands.
func (t *Tools) logMessages(id, params, where, logger string, args *pyjson.Object, timeout int) (*pyjson.Object, int, error) {
	out := obj("logger", logger, "top", nil)
	note := fmt.Sprintf(logMsgNote, logMessageMaxRunes)
	ord, err := bql.ComposeFilteredHistoryOrd(id, params, bql.LogMessagesQuery, where, "")
	if err != nil {
		return nil, 0, toolError("%s", err.Error())
	}
	columns, raw, cut, ms, err := t.fetchHistory(ord, intArg(args, "max_records", logDefaultRecords), timeout)
	var rows []*pyjson.Object
	if err == nil {
		rows, err = bql.ByPosition(columns, raw, []string{"message"})
	}
	if err != nil {
		section, fatal := t.sectionError(err)
		if fatal != nil {
			return nil, ms, fatal
		}
		out.Set("note", note+" "+fmt.Sprintf(logMsgFailed, lookup(section, "error")))
		return out, ms, nil
	}
	counts := map[string]int{}
	for _, row := range rows {
		counts[cellText(row, "message")]++
	}
	texts := make([]string, 0, len(counts))
	for text := range counts {
		texts = append(texts, text)
	}
	sort.Slice(texts, func(i, j int) bool {
		if counts[texts[i]] != counts[texts[j]] {
			return counts[texts[i]] > counts[texts[j]]
		}
		return texts[i] < texts[j]
	})
	n := intArg(args, "messages_top", logDefaultMsgTop)
	top := []any{}
	for _, text := range texts[:min(n, len(texts))] {
		top = append(top, obj("message", cutRunes(text, logMessageMaxRunes), "count", counts[text]))
	}
	out.Set("top", top)
	out.Set("distinct_messages", len(texts))
	out.Set("records_read", len(rows))
	out.Set("truncated", cut)
	out.Set("note", note)
	return out, ms, nil
}

// cutRunes is s cut to n characters, with an ellipsis when it was longer.
func cutRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
