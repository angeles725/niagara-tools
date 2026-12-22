package journal

import (
	"bytes"
	"os"
	"strings"
	"sync"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// Journal is the append-only write-ahead record: an "intent" before each station op and a
// "result" after; entries of one batch share batch_id. An intent without a result, or a result
// flagged in_doubt, leaves the batch in-doubt: the station state is unknown.
type Journal struct {
	File
	mu   sync.Mutex // guards last
	last *parsed
}

// New is Journal(state_dir): <state_dir>/journal.jsonl.
func New(stateDir string) *Journal { return &Journal{File: newFile(stateDir, "journal.jsonl")} }

// Append is File.Append; an intent is on disk when it returns, so the request it announces is
// never sent ahead of its record. A lost result only leaves its batch in-doubt.
func (j *Journal) Append(entry *pyjson.Object) error {
	phase, _ := get(entry, "phase").(string)
	return j.File.append(entry, strings.HasSuffix(phase, "intent"), true)
}

// Unreadable is one journal line the views leave out (issue #448): not UTF-8 (Reason
// "UnicodeDecodeError", its batch unknown), changed after it was written (Reason
// "ChecksumError", its batch unknown, #1820), torn (Reason "JSONDecodeError", Torn its text), or a line of a batch phase whose batch_id or
// rollback_of cannot key a dict or whose component ops cannot extend a list ("TypeError", its
// batch known: BatchID and RollbackOf are the line's values).
type Unreadable struct {
	Line                int
	Reason              string
	Known               bool
	BatchID, RollbackOf any
	Torn                string
}

// parsed is what one content of the file holds. Its objects are shared by every lookup: a public
// method hands out copies.
type parsed struct {
	data  []byte
	order []string
	byKey map[string]*pyjson.Object
	bad   []Unreadable
}

// views parses the file only when its content changed since the last lookup, so the several
// lookups of one call parse it once.
func (j *Journal) views() *parsed {
	data, err := os.ReadFile(j.Path)
	if err != nil {
		data = nil
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.last == nil || !bytes.Equal(j.last.data, data) {
		order, byKey, bad := parse(splitLines(data))
		j.last = &parsed{data, order, byKey, bad}
	}
	return j.last
}

// parse is _scan: the merged view of every batch with an intent, keyed as Python keys them, in
// the order of the batches' first intents, and the unreadable lines.
func parse(lines []line) ([]string, map[string]*pyjson.Object, []Unreadable) {
	var order []string
	var bad []Unreadable
	intents, results := map[string]*pyjson.Object{}, map[string]*pyjson.Object{}
	relinks, comps := map[string]any{}, map[string][]any{}
	for _, l := range lines {
		e := l.entry
		if e == nil {
			bad = append(bad, Unreadable{Line: l.n, Reason: l.reason, Torn: l.torn})
			continue
		}
		phase, _ := get(e, "phase").(string)
		if phase != "intent" && phase != "relink-intent" && phase != "component-intent" && phase != "result" {
			continue
		}
		key, err := pyjson.DictKey(get(e, "batch_id"))
		if of := get(e, "rollback_of"); err == nil && (phase == "intent" || phase == "result") && pyjson.Truthy(of) {
			_, err = pyjson.DictKey(of) // n4_list_batches keys rolled_back_by by it
		}
		var ops []any
		if err == nil && phase == "component-intent" {
			ops, err = extend(nil, orEmpty(get(e, "ops")))
		}
		if err != nil {
			bad = append(bad, Unreadable{Line: l.n, Reason: "TypeError", Known: true,
				BatchID: get(e, "batch_id"), RollbackOf: get(e, "rollback_of")})
			continue
		}
		switch phase {
		case "intent":
			if _, seen := intents[key]; !seen {
				intents[key] = e
				order = append(order, key)
			}
		case "relink-intent":
			if _, seen := relinks[key]; !seen {
				relinks[key] = orEmpty(get(e, "ops"))
			}
		case "component-intent":
			comps[key] = append(comps[key], ops...)
			if comps[key] == nil {
				comps[key] = []any{}
			}
		case "result":
			results[key] = e
		}
	}
	out := map[string]*pyjson.Object{}
	for _, key := range order {
		r, hasRelinks := relinks[key]
		c, hasComps := comps[key]
		out[key] = merge(intents[key], results[key], r, hasRelinks, c, hasComps)
	}
	return order, out, bad
}

// Scan is scan(): Views and the unreadable lines, from one read of the file.
func (j *Journal) Scan() ([]*pyjson.Object, []Unreadable, error) {
	p := j.views()
	out := make([]*pyjson.Object, len(p.order))
	for i, k := range p.order {
		out[i] = clone(p.byKey[k]).(*pyjson.Object)
	}
	return out, append([]Unreadable(nil), p.bad...), nil
}

// UnreadableFor is unreadable_for(batch_id), the rollback check of issue #448: the unreadable
// lines that may belong to batchID. That is every line whose batch is unknown (not UTF-8), and a
// line whose batch_id or rollback_of is batchID (a lost rollback of a batch could let it be
// rolled back twice), and a torn line that mentions batchID, unless it proves nothing was sent
// (neverSent). A line of another known batch blocks only that batch.
func (j *Journal) UnreadableFor(batchID string) []Unreadable {
	var out []Unreadable
	p := j.views()
	for _, u := range p.bad {
		if u.Torn != "" { // its batch is only what its text says
			if strings.Contains(u.Torn, batchID) && !neverSent(p.data, u.Torn, batchID) {
				out = append(out, u)
			}
			continue
		}
		id, _ := u.BatchID.(string)
		of, _ := u.RollbackOf.(string)
		if !u.Known || u.BatchID != nil && id == batchID || u.RollbackOf != nil && of == batchID {
			out = append(out, u)
		}
	}
	return out
}

// Views is views(): the merged views of every journaled batch, in journal order.
func (j *Journal) Views() ([]*pyjson.Object, error) {
	views, _, err := j.Scan()
	return views, err
}

// Read is read(batch_id): the merged view of one batch, nil when it was never journaled.
func (j *Journal) Read(batchID string) (*pyjson.Object, error) {
	if v := j.views().byKey["s"+batchID]; v != nil {
		return clone(v).(*pyjson.Object), nil
	}
	return nil, nil
}

// RollbacksOf is rollbacks_of(batch_id): the views of every batch whose rollback_of is it.
func (j *Journal) RollbacksOf(batchID string) ([]*pyjson.Object, error) {
	views, err := j.Views()
	if err != nil {
		return nil, err
	}
	var out []*pyjson.Object
	for _, v := range views {
		if s, ok := get(v, "rollback_of").(string); ok && s == batchID {
			out = append(out, v)
		}
	}
	return out, nil
}
