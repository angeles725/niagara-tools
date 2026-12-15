package runtimelab

import (
	"encoding/json"
	"reflect"
	"sort"
)

// children is the lab parent's child list as the station answered it, sorted; ok is false when it was not read.
func (r *run) children(label string) (names []string, ok bool) {
	s := r.session(label, []step{{Tool: "n4_navigate", Args: map[string]any{"ord": r.o.parent, "depth": 1}}},
		sessionOpts{prefix: r.o.credA})
	for _, l := range s.Lines {
		if l.Tool != "n4_navigate" || l.Error {
			continue
		}
		var res struct{ Children []any }
		if json.Unmarshal(l.Result, &res) == nil {
			for _, c := range res.Children {
				names = append(names, str(c))
			}
			sort.Strings(names)
			return names, s.ExitCode == 0
		}
	}
	return nil, false
}

func str(v any) string {
	if m, ok := v.(map[string]any); ok {
		v = m["name"]
	}
	s, _ := v.(string)
	return s
}

// setup creates the four lab components; it records every batch it made so the cleanup can undo them even when
// the setup itself failed half way.
func (r *run) setup() bool {
	var steps []step
	for _, n := range labNames {
		steps = append(steps, create(r.o.parent, n))
	}
	s := r.session("setup", steps, sessionOpts{prefix: r.o.credA, execute: true})
	for _, l := range s.Lines {
		var res struct {
			BatchID string `json:"batch_id"`
		}
		if l.Tool == "n4_create_component" && l.Phase == "execute" && !l.Error && json.Unmarshal(l.Result, &res) == nil &&
			res.BatchID != "" {
			r.batches = append(r.batches, res.BatchID)
		}
	}
	if s.ExitCode != 0 || len(r.batches) != len(labNames) {
		r.warn("setup failed (exit %d, %d of %d components made): %s", s.ExitCode, len(r.batches), len(labNames), s.Stderr)
		return false
	}
	return true
}

// cleanup rolls back every batch the run made, newest first, one session each so a refusal stops nothing else; it
// returns the batches it could not roll back.
func (r *run) cleanup() (failed []string) {
	for i := len(r.batches) - 1; i >= 0; i-- {
		s := r.session("rollback-"+r.batches[i], []step{rollback(r.batches[i])},
			sessionOpts{prefix: r.o.credA, execute: true, destructive: true})
		if s.ExitCode != 0 {
			failed = append(failed, r.batches[i])
			r.warn("rollback of batch %s failed (exit %d): %s", r.batches[i], s.ExitCode, s.Stderr)
		}
	}
	return failed
}

// endState compares the lab parent's children with the start's.
func (r *run) endState(start []string, startOK bool) string {
	end, ok := r.children("end")
	switch {
	case !startOK || !ok:
		return "unknown (a state read failed)"
	case reflect.DeepEqual(start, end):
		return "equals start state"
	}
	return "DIFFERS from start state"
}
