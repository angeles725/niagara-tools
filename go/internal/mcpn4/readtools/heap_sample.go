package readtools

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/spy"
)

// n4_heap_sample (#1316): the low point of the heap from read-only samples. The number that says whether a
// station is short of memory is the heap in use right after a collection; the only way to ask for one is the
// spy page util/gc, which forces a full collection that pauses every thread (on a single-core controller
// that stops the engine), and n4_spy_page refuses it. This tool reads the sysInfo page repeatedly (the
// totalMemory and freeMemory the heap item of n4_station_health reads) and never touches util/gc: the
// smallest reading is an upper bound of the true low point, never the low point. It gives no verdict and no
// threshold. The whole call is held to a time budget and returns the samples taken, flagged, instead of
// passing it (the client's request limit is 60 s).

const (
	heapSamplesDefault  = 12
	heapSamplesMin      = 12
	heapSamplesMax      = 120
	heapIntervalDefault = 10.0
	heapIntervalMin     = 5.0
	heapIntervalMax     = 60.0
	heapBudgetDefault   = 45 // seconds: plan.DefaultReplyBudget, inside the client's 60 s request limit
	heapBudgetMax       = 3600
	heapReadTimeout     = 10
	heapNote            = "min_used_kb is an upper bound of the true low point: the heap in use right after a collection is at or " +
		"below any reading taken between collections, and this tool never forces a collection (the spy page util/gc pauses every " +
		"thread, and on a single-core controller stops the engine); no verdict is given, and a steady rise is not called a leak"
	heapRangeSamples  = "samples must be %d to %d, got %d"
	heapRangeInterval = "interval_s must be %g to %g, got %g"
	heapUnreadable    = "the first sysInfo read gave no sample: %s"
	heapStopped       = "the sampling stopped early: %s"
)

// HeapSample is n4_heap_sample.
func (t *Tools) HeapSample(args *pyjson.Object) (*pyjson.Object, error) {
	n, interval := intArg(args, "samples", heapSamplesDefault), floatArg(args, "interval_s", heapIntervalDefault)
	budget, timeout := float64(intArg(args, "budget_s", heapBudgetDefault)), intArg(args, "timeout_s", heapReadTimeout)
	switch {
	case n < heapSamplesMin || n > heapSamplesMax:
		return nil, toolError(heapRangeSamples, heapSamplesMin, heapSamplesMax, n)
	case interval < heapIntervalMin || interval > heapIntervalMax:
		return nil, toolError(heapRangeInterval, heapIntervalMin, heapIntervalMax, interval)
	}
	start, readings, failed := t.Ctx.Clock(), []int64{}, 0
	var committedLast any
	ended, why := "complete", ""
	for i := 0; i < n; i++ {
		if i > 0 { // on a fixed schedule from the start, so a slow read does not drift the next
			due := float64(i) * interval
			if due > budget {
				ended = "budget"
				break
			}
			if wait := start + due - t.Ctx.Clock(); wait > 0 {
				t.sleep(wait)
			}
		}
		used, committed, note, err := t.heapReading(timeout)
		switch {
		case err != nil && len(readings)+failed == 0:
			return nil, err
		case err != nil:
			ended, why = "stopped", fmt.Sprintf(heapStopped, t.Ctx.Scrub(err.Error()))
		case note != "" && i == 0: // a page the station refuses answers the same every time
			ended, why = "unreadable", fmt.Sprintf(heapUnreadable, note)
		case note != "":
			failed++
			why = note
		default:
			readings, committedLast = append(readings, used), committed
		}
		if ended != "complete" {
			break
		}
		if t.Ctx.Clock()-start >= budget && i < n-1 {
			ended = "budget"
			break
		}
	}
	t.recordRead("n4_heap_sample", "", args, len(readings))
	return heapReply(readings, failed, n, interval, budget, t.Ctx.Clock()-start, committedLast, ended, why), nil
}

// heapReading is one sysInfo read: the heap in use and the committed heap in KB, or the note saying why
// there is no reading; err is only an error that fails the call (an authentication failure).
func (t *Tools) heapReading(timeout int) (used int64, committed int64, note string, err error) {
	page, note, err := t.platformPage(platformSysInfoPage, timeout)
	if page == nil {
		return 0, 0, note, err
	}
	return heapFromPage(page)
}

// heapFromPage is the heap in use (totalMemory less freeMemory) and the committed heap (totalMemory) of a
// sysInfo page, or a note when it holds no memory pair in KB.
func heapFromPage(page *spy.Page) (int64, int64, string, error) {
	props := pageProps(page)
	total, okT := kilobytes(props[sysInfoTotal])
	free, okF := kilobytes(props[sysInfoFree])
	if !okT || !okF || free > total {
		return 0, 0, heapNoMemory, nil
	}
	return total - free, total, "", nil
}

// heapReply is the reply: the figures of the readings taken, the run and whether the budget cut it short.
func heapReply(readings []int64, failed, requested int, interval, budget, run float64, committed any, ended, why string) *pyjson.Object {
	var low, high any
	for _, r := range readings {
		if low == nil || r < low.(int64) {
			low = r
		}
		if high == nil || r > high.(int64) {
			high = r
		}
	}
	out := obj("samples", len(readings), "samples_requested", requested, "interval_s", interval, "min_used_kb", low,
		"max_used_kb", high, "committed_kb_last", committed, "failed", failed,
		"partial", len(readings)+failed < requested, "ended", ended, "run_s", round3(run), "budget_s", int(budget))
	if why != "" {
		out.Set("read_note", why)
	}
	out.Set("note", heapNote)
	out.Set("source", "spy:/"+platformSysInfoPage)
	return out
}
