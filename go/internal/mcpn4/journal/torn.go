package journal

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// neverSent is whether a cut line is the intent of a rollback of batchID that was never sent: an op
// goes out only after its whole intent line is written and synced. The line must be one record
// whose complete members say intent and rollback_of batchID, without the zero bytes of a crash,
// and no other record may name its batch, except the one that says it was not sent.
func neverSent(data []byte, torn, batchID string) bool {
	members := cutMembers(torn)
	id, _ := members["batch_id"].(string)
	if members["phase"] != "intent" || members["rollback_of"] != batchID || id == batchID || !batchIDPattern.MatchString(id) ||
		strings.ContainsRune(torn, 0) || strings.Count(torn, `"batch_id"`) != 1 { // a record glued to it
		return false
	}
	others := bytes.Count(data, []byte(id)) - 1 // this line names it once
	for _, l := range splitLines(data) {
		if l.entry != nil && get(l.entry, "batch_id") == id && pyjson.Truthy(get(l.entry, "not_sent")) {
			others--
		}
	}
	return others == 0
}

// cutMembers are the top-level members a cut record still holds whole.
func cutMembers(torn string) map[string]any {
	out := map[string]any{}
	dec := json.NewDecoder(strings.NewReader(torn))
	if open, err := dec.Token(); err != nil || open != json.Delim('{') {
		return out
	}
	for dec.More() {
		key, err := dec.Token()
		var value any
		if err != nil || dec.Decode(&value) != nil {
			break
		}
		name, _ := key.(string)
		out[name] = value
	}
	return out
}

// cutAdvice is what to check before a cut line is removed, "" when none of bad is one.
func cutAdvice(bad []Unreadable, batchID string) string {
	for _, u := range bad {
		if u.Reason == reasonChanged {
			return ". A ChecksumError line was changed after it was written: compare what it records with the station " +
				"before you repair or remove it, because without the line of a rollback that rollback can run again"
		}
	}
	for _, u := range bad {
		if m := cutMembers(u.Torn); m["phase"] == "result" && m["batch_id"] == batchID {
			return ". The cut line is the result of this batch, and without it the batch is in doubt, so removing the " +
				"line does not help: compare the station with the batch's intent line and undo it by hand"
		}
	}
	for _, u := range bad {
		if u.Torn != "" {
			return ". A JSONDecodeError line is cut short, so the journal cannot show whether what it records was " +
				"sent: open journal.jsonl at that line and read on the station whether the changes of batch " + batchID +
				" are all still in place. If they are, remove the line (keep a copy of the file) and run n4_rollback " +
				"again; if any is already undone, keep the line and finish by hand"
		}
	}
	return ""
}
