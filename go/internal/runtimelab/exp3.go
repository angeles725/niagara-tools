package runtimelab

import (
	"fmt"
	"strings"
	"time"
)

// waitMs sleeps until ms milliseconds have passed since the run's clock was at start, plus the settle time.
func (r *run) waitMs(start int64, ms int) {
	if d := start + int64(ms) + int64(r.o.settleMs) - r.now(); d > 0 {
		time.Sleep(time.Duration(d) * time.Millisecond)
	}
}

// exp3 is LAB-2026-12-14-3: two ASYNC posts queued behind a busy engine thread; which value does the action see?
func (r *run) exp3(e experiment) *report {
	rp := newReport(e)
	hold := fmt.Sprintf("hold-%d", time.Now().UnixNano())
	a := r.session("queue-two-posts", []step{
		r.setInt("LabCoalesce", "request", -1),
		r.setInt("LabMonitorHold", "holdMs", r.o.holdMs),
		r.setStr("LabMonitorHold", "trigger", hold),
		r.setInt("LabCoalesce", "request", 1),
		r.setInt("LabCoalesce", "request", 2),
		r.readSlots("LabMonitorHold", "state"),
	}, sessionOpts{prefix: r.o.credA, execute: true})
	started := int64(0)
	if sp := a.spans([]string{"", "", "trigger"}); len(sp) >= 3 {
		started = sp[2].EndMs
	}
	r.waitMs(started, r.o.holdMs)
	b := r.session("read-after-hold", []step{r.readSlots("LabCoalesce", "received"),
		r.readSlots("LabMonitorHold", "state")}, sessionOpts{prefix: r.o.credA})
	rp.Sessions = []*session{a, b}
	state, _ := a.valueOf("state", 0)
	received, ok := b.valueOf("received", 0)
	busy := state == "holding"
	rp.Obs["hold_ms"], rp.Obs["engine_busy_at_posts"] = r.o.holdMs, busy
	rp.Obs["state_after_posts"], rp.Obs["received"] = state, received
	rp.Obs["reading"] = readCoalesce(busy, ok, received)
	switch {
	case a.ExitCode != 0 || b.ExitCode != 0 || !ok:
		rp.Status, rp.Note = stFailed, "a session failed: "+strings.TrimSpace(a.Stderr+" "+b.Stderr)
	case !busy:
		rp.Status, rp.Note = stInconclusive, "the engine thread was not busy when the second post was made "+
			"(state read: "+fmt.Sprint(state)+"); raise --hold-ms"
	}
	return rp
}

// readCoalesce names what the action's log shows.
func readCoalesce(busy, ok bool, received any) string {
	switch got := fmt.Sprint(received); {
	case !busy || !ok:
		return "inconclusive"
	case got == "1":
		return "first-wins"
	case got == "2":
		return "last-wins"
	case got == "1,2":
		return "both-ran"
	default:
		return "other: " + got
	}
}
