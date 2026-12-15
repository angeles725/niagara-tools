package runtimelab

import (
	"fmt"
	"strings"
	"time"
)

// exp5 is LAB-2026-12-14-5: a slot write while an ASYNC action holds the component's own monitor.
func (r *run) exp5(e experiment) *report {
	rp := newReport(e)
	hold := fmt.Sprintf("hold-%d", time.Now().UnixNano())
	a := r.session("write-while-held", []step{
		r.setInt("LabMonitorHold", "holdMs", r.o.holdMs),
		r.setStr("LabMonitorHold", "trigger", hold),
		r.readSlots("LabMonitorHold", "state"),
		r.setInt("LabMonitorHold", "probe", 5),
		r.readSlots("LabMonitorHold", "state"),
	}, sessionOpts{prefix: r.o.credA, execute: true})
	var started, read, wrote int64 // the hold began, the state read before the probe write, the probe write answered
	for _, l := range a.Lines {
		switch {
		case l.Tool == "n4_read_slots" && read == 0:
			read = l.AtMs
		case l.Tool == "n4_set_slot" && l.Phase == "execute" && read != 0:
			wrote = l.AtMs
		}
	}
	if sp := a.spans([]string{"", "trigger"}); len(sp) >= 2 {
		started = sp[1].EndMs
	}
	r.waitMs(started, r.o.holdMs)
	b := r.session("read-after-hold", []step{r.readSlots("LabMonitorHold", "state", "probe")},
		sessionOpts{prefix: r.o.credA})
	rp.Sessions = []*session{a, b}
	state, _ := a.valueOf("state", 0)
	after, _ := b.valueOf("state", 0)
	probe, _ := b.valueOf("probe", 0)
	ms := int64(-1)
	if wrote != 0 {
		ms = wrote - read
	}
	rp.Obs["hold_ms"], rp.Obs["state_while_writing"], rp.Obs["state_after"] = r.o.holdMs, state, after
	rp.Obs["probe_write_ms"], rp.Obs["timed_out"], rp.Obs["probe_value_after"] = ms, a.TimedOut, probe
	switch {
	case a.TimedOut:
		rp.Obs["reading"] = "write hung (call timeout)"
	case ms >= int64(r.o.holdMs)/2:
		rp.Obs["reading"] = "write blocked until the hold ended"
	default:
		rp.Obs["reading"] = "write not blocked"
	}
	if state != "holding" {
		rp.Status, rp.Note = stInconclusive, "the hold was not active when the write was made; raise --hold-ms"
	} else if a.ExitCode != 0 && !a.TimedOut {
		rp.Status, rp.Note = stFailed, "the session failed: "+strings.TrimSpace(a.Stderr)
	}
	return rp
}
