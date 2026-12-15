package runtimelab

import "encoding/json"

// The four lab components, in creation order; the name of each is its type name.
var labNames = []string{"LabThreadProbe", "LabSlowChanged", "LabCoalesce", "LabMonitorHold"}

// ord is the ORD of one lab component.
func (r *run) ord(name string) string { return r.o.parent + "/" + name }

func (r *run) setInt(name, slot string, v int) step {
	return step{Tool: "n4_set_slot", Write: true, Args: map[string]any{"ord": r.ord(name), "slot": slot, "value": v,
		"value_type": "baja:Integer"}}
}

func (r *run) setStr(name, slot, v string) step {
	return step{Tool: "n4_set_slot", Write: true, Args: map[string]any{"ord": r.ord(name), "slot": slot, "value": v,
		"value_type": "baja:String"}}
}

func (r *run) readSlots(name string, slots ...string) step {
	args := map[string]any{"ord": r.ord(name)}
	if len(slots) > 0 {
		args["slots"] = slots
	}
	return step{Tool: "n4_read_slots", Args: args}
}

func create(parent, name string) step {
	return step{Tool: "n4_create_component", Write: true, Args: map[string]any{"parent_ord": parent, "name": name,
		"type": "RuntimeLab:" + name}}
}

func rollback(batch string) step {
	return step{Tool: "n4_rollback", Write: true, Execute: true, Args: map[string]any{"batch_id": batch, "chain": true}}
}

// slotValue is the value of the slot called name in a tool result (the first object with that name and a value).
func slotValue(raw json.RawMessage, name string) (any, bool) {
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return nil, false
	}
	return find(v, name)
}

func find(v any, name string) (any, bool) {
	switch x := v.(type) {
	case map[string]any:
		if n, ok := x["name"].(string); ok && n == name {
			if val, ok := x["value"]; ok {
				return val, true
			}
		}
		for _, e := range x {
			if got, ok := find(e, name); ok {
				return got, true
			}
		}
	case []any:
		for _, e := range x {
			if got, ok := find(e, name); ok {
				return got, true
			}
		}
	}
	return nil, false
}

// valueOf is the value of a slot read in the session's lines of tool n4_read_slots, the nth such read (0-based).
func (s *session) valueOf(slot string, nth int) (any, bool) {
	k := 0
	for _, l := range s.Lines {
		if l.Tool != "n4_read_slots" {
			continue
		}
		if k == nth {
			return slotValue(l.Result, slot)
		}
		k++
	}
	return nil, false
}

// writeSpan is the time of one executed write: from its dry run's answer to its execute answer.
type writeSpan struct {
	Slot           string `json:"slot"`
	Prefix         string `json:"credential_env"`
	StartMs, EndMs int64
	Ms             int64 `json:"ms"`
	Failed         bool  `json:"failed"`
}

// spans are the executed n4_set_slot writes of a session in order, each timed.
func (s *session) spans(slots []string) []writeSpan {
	var out []writeSpan
	var dry int64
	for _, l := range s.Lines {
		if l.Tool != "n4_set_slot" {
			continue
		}
		if l.Phase == "dry_run" {
			dry = l.AtMs
			continue
		}
		i := len(out)
		sp := writeSpan{Prefix: s.Prefix, StartMs: dry, EndMs: l.AtMs, Ms: l.AtMs - dry, Failed: l.Error}
		if i < len(slots) {
			sp.Slot = slots[i]
		}
		out = append(out, sp)
	}
	return out
}
