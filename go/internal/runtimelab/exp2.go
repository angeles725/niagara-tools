package runtimelab

import (
	"sync"
	"time"
)

// exp2 is LAB-2026-12-14-2: which thread runs changed(), and what a changed() that sleeps does to the writer and to
// everyone else. The BOX leg only: the Fox and browser legs are in the checklist of labs/README.md.
func (r *run) exp2(e experiment) *report {
	rp := newReport(e)
	reads := r.o.sleepMs / 10
	if reads < 20 {
		reads = 20
	} else if reads > 1000 {
		reads = 1000
	}
	var readerSteps []step
	for i := 0; i < reads; i++ {
		readerSteps = append(readerSteps, r.readSlots("LabThreadProbe", "threads"))
	}
	var rd *session
	var wg sync.WaitGroup
	var dump func()
	started := sync.Once{}
	hook := func(n int, l line) { // the slow write's dry run answered: the sleep starts now
		if l.Tool == "n4_set_slot" && l.Phase == "dry_run" && n == 6 {
			started.Do(func() {
				wg.Add(1)
				go func() {
					defer wg.Done()
					rd = r.session("parallel-reader", readerSteps, sessionOpts{prefix: r.o.credA})
				}()
				dump = r.jcmdAfter(time.Duration(r.o.sleepMs/2)*time.Millisecond, rp.Obs)
			})
		}
	}
	a := r.session("slow-write", []step{
		r.setInt("LabSlowChanged", "sleepMs", r.o.sleepMs),
		r.setStr("LabThreadProbe", "trigger", "quick"),
		r.setStr("LabSlowChanged", "trigger", "slow"),
		r.readSlots("LabSlowChanged", "threads"),
		r.readSlots("LabThreadProbe", "threads"),
	}, sessionOpts{prefix: r.o.credA, execute: true, onLine: hook})
	wg.Wait()
	if dump != nil {
		dump()
	}
	rp.Sessions = []*session{a}
	sp := a.spans([]string{"sleepMs", "quick", "slow"})
	if len(sp) < 3 {
		rp.Status, rp.Note = stFailed, "the writes did not all answer: "+a.Stderr
		return rp
	}
	rp.Obs["sleep_ms"], rp.Obs["quick_write_ms"], rp.Obs["slow_write_ms"] = r.o.sleepMs, sp[1].Ms, sp[2].Ms
	rp.Obs["threads_slow"], _ = a.valueOf("threads", 0)
	rp.Obs["threads_probe"], _ = a.valueOf("threads", 1)
	if rd != nil {
		rp.Sessions = append(rp.Sessions, rd)
		r.reader(rp, rd, sp[2])
	}
	rp.Obs["reading"] = "raw: compare slow_write_ms with sleep_ms (the writer waits for changed()) and the reader gap"
	rp.Note = "BOX leg only; repeat from Workbench (Fox) and a browser as labs/README.md says"
	return rp
}

// reader adds the parallel reader's timeline: its reads during the slow write and the longest gap between two.
func (r *run) reader(rp *report, rd *session, slow writeSpan) {
	var at []int64
	var during int
	var last, gap int64 = slow.StartMs, 0
	for _, l := range rd.Lines {
		if l.Tool != "n4_read_slots" {
			continue
		}
		at = append(at, l.AtMs)
		if l.AtMs >= slow.StartMs && l.AtMs <= slow.EndMs {
			during++
			if l.AtMs-last > gap {
				gap = l.AtMs - last
			}
			last = l.AtMs
		}
	}
	if len(at) > 2000 {
		at = at[:2000]
	}
	rp.Obs["parallel_reads"], rp.Obs["parallel_reads_during_slow_write"] = len(at), during
	rp.Obs["slow_write_window_ms"], rp.Obs["reader_at_ms"] = []int64{slow.StartMs, slow.EndMs}, at
	rp.Obs["reader_max_gap_in_window_ms"] = gap
}
