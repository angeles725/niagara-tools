package runtimelab

import (
	"encoding/json"
	"sync"
	"time"
)

// exp1 is LAB-2026-12-14-1: two accounts write one slot, the second gap-ms after the first. The real gap between the
// two executed writes is measured, then the final value and the audit rows are read.
func (r *run) exp1(e experiment) *report {
	rp := newReport(e)
	if r.o.credB == "" {
		rp.Status = stSkipped
		rp.Note = "needs a second account: give --credential-env-b PREFIX " +
			"(PREFIX_USER and PREFIX_PASSWORD in the environment)"
		return rp
	}
	var wg sync.WaitGroup
	sessions := make([]*session, 2)
	for i, c := range []struct {
		prefix string
		value  int
	}{{r.o.credA, 111}, {r.o.credB, 222}} {
		if i == 1 {
			time.Sleep(time.Duration(r.o.gapMs) * time.Millisecond)
		}
		wg.Add(1)
		go func(i int, prefix string, value int) {
			defer wg.Done()
			sessions[i] = r.session("writer-"+prefix, []step{r.readSlots("LabMonitorHold", "probe"),
				r.setInt("LabMonitorHold", "probe", value)}, sessionOpts{prefix: prefix, execute: true})
		}(i, c.prefix, c.value)
	}
	wg.Wait()
	audit := step{Tool: "n4_read_audit", Args: map[string]any{"target": r.ord("LabMonitorHold"), "slot": "probe",
		"limit": 20}}
	c := r.session("read-final", []step{r.readSlots("LabMonitorHold", "probe"), audit}, sessionOpts{prefix: r.o.credA})
	rp.Sessions = append(sessions, c)
	var writes []writeSpan
	for _, s := range sessions {
		writes = append(writes, s.spans([]string{"probe"})...)
	}
	rp.Obs["writes"], rp.Obs["gap_ms_requested"] = writes, r.o.gapMs
	if len(writes) == 2 {
		d := writes[0].EndMs - writes[1].EndMs
		if d < 0 {
			d = -d
		}
		rp.Obs["actual_gap_ms"] = d
	}
	rp.Obs["values_written"] = map[string]int{r.o.credA: 111, r.o.credB: 222}
	rp.Obs["final_value"], _ = c.valueOf("probe", 0)
	for _, l := range c.Lines {
		if l.Tool == "n4_read_audit" {
			rp.Obs["audit_rows"] = json.RawMessage(l.Result)
		}
	}
	rp.Obs["reading"] = "raw: the final value shows which write was last; the audit rows show both users"
	if len(writes) != 2 || c.ExitCode != 0 {
		rp.Status, rp.Note = stFailed, "a writer or the final read did not answer"
	}
	return rp
}
