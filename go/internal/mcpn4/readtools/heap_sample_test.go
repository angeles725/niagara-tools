package readtools_test

// n4_heap_sample (#1316): the low point of the heap from read-only sysInfo samples, on a fake station
// with a fake clock (each sleep advances it, so no test waits). No request may name util/gc: a forced
// collection pauses every thread.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// heapPage is a sysInfo page of totalKB committed heap, usedKB of it in use.
func heapPage(totalKB, usedKB int) string {
	return fmt.Sprintf("<html><body><table><tr><th colspan='2'>Performance</th></tr><tr><td>totalMemory</td><td>%dkb</td></tr>"+
		"<tr><td>freeMemory</td><td>%dkb</td></tr></table></body></html>", totalKB, totalKB-usedKB)
}

// heapRig serves the sysInfo pages in order; a sleep advances the fake clock and is recorded.
func heapRig(t *testing.T, pages ...string) (*readtoolstest.Server, *[]float64) {
	t.Helper()
	st := readtoolstest.NewStation()
	s := readtoolstest.NewServer(st, session.Config{})
	s.Connect(t)
	st.SpyPages = map[string]*readtoolstest.SpyPage{"sysInfo": {Bodies: pages}}
	slept := &[]float64{}
	readtools.Register(s.Server, &readtools.Tools{Ctx: s.Ctx, NewClient: st.Factory, ServerVersion: "test",
		Sleep: func(sec float64) { *slept = append(*slept, sec); s.Now += sec }})
	return s, slept
}

// risingPages is n pages whose heap in use rises steadily from 400000 KB by 1000 KB, the committed heap 600000 KB
// except the last (610000 KB).
func risingPages(n int) []string {
	var pages []string
	for i := 0; i < n; i++ {
		total := 600000
		if i == n-1 {
			total = 610000
		}
		pages = append(pages, heapPage(total, 400000+1000*i))
	}
	return pages
}

func TestHeapSampleGivesTheMinimumMaximumAndLastCommittedWithoutAVerdict(t *testing.T) {
	s, slept := heapRig(t, risingPages(12)...)
	out := callOK(t, s, "n4_heap_sample", "budget_s", pyjson.IntLiteral("3600"))
	for k, want := range map[string]string{"samples": "12", "interval_s": "10.0", "min_used_kb": "400000", "max_used_kb": "411000",
		"committed_kb_last": "610000", "partial": "false", "run_s": "110.0", "failed": "0"} {
		if got := marshal(t, get(out, k)); got != want {
			t.Errorf("%s = %s, want %s", k, got, want)
		}
	}
	if len(*slept) != 11 || (*slept)[0] != 10 {
		t.Errorf("slept %v", *slept)
	}
	for _, k := range []string{"verdict", "trend", "leak", "warning", "warnings", "status"} { // a steady rise is not called anything
		if _, ok := out.Get(k); ok {
			t.Errorf("the reply holds %q: %s", k, pyjson.Repr(out))
		}
	}
	if note, _ := get(out, "note").(string); !strings.Contains(note, "upper bound") || !strings.Contains(note, "never forces a collection") {
		t.Errorf("note %q", note)
	}
}

func TestHeapSampleNeverRequestsTheGarbageCollectionPage(t *testing.T) {
	s, _ := heapRig(t, risingPages(12)...)
	callOK(t, s, "n4_heap_sample", "budget_s", pyjson.IntLiteral("3600"))
	st := s.Station
	if len(st.SpyRequests) != 12 || len(st.OrdRequests) != 0 {
		t.Fatalf("spy requests %v, ord requests %v", st.SpyRequests, st.OrdRequests)
	}
	for _, path := range st.SpyRequests {
		if path != "sysInfo" || strings.Contains(path, "gc") {
			t.Errorf("a request names %q", path)
		}
	}
}

func TestHeapSampleRefusesSamplesAndIntervalsOutsideTheirLimitsBeforeAnyRequest(t *testing.T) {
	for _, c := range []struct {
		arg, val, limit string
	}{{"samples", "11", ">= 12"}, {"samples", "121", "<= 120"}, {"interval_s", "4", ">= 5"}, {"interval_s", "61", "<= 60"}} {
		s, _ := heapRig(t, risingPages(12)...)
		if reply := rpcError(t, s, "n4_heap_sample", c.arg, pyjson.IntLiteral(c.val)); !strings.Contains(reply, c.limit) {
			t.Errorf("%s %s: %s", c.arg, c.val, reply)
		}
		if len(s.Station.SpyRequests) != 0 {
			t.Errorf("%s %s: spy requests %v", c.arg, c.val, s.Station.SpyRequests)
		}
	}
}

func TestHeapSampleReturnsPartialSamplesFlaggedWhenItsTimeBudgetEnds(t *testing.T) {
	s, _ := heapRig(t, risingPages(12)...)
	out := callOK(t, s, "n4_heap_sample") // 12 samples 10 s apart need 110 s; the budget is 45 s
	for k, want := range map[string]string{"samples": "5", "samples_requested": "12", "partial": "true", "ended": `"budget"`,
		"run_s": "40.0", "budget_s": "45", "min_used_kb": "400000", "max_used_kb": "404000"} {
		if got := marshal(t, get(out, k)); got != want {
			t.Errorf("%s = %s, want %s", k, got, want)
		}
	}
	if got := marshal(t, get(out, "committed_kb_last")); got != "600000" {
		t.Errorf("committed_kb_last = %s", got)
	}
}

func TestHeapSampleCountsAFailedReadAndLeavesItOutOfTheFigures(t *testing.T) {
	pages := risingPages(12)
	pages[3] = "<html><body>no memory here</body></html>"
	s, _ := heapRig(t, pages...)
	out := callOK(t, s, "n4_heap_sample", "budget_s", pyjson.IntLiteral("3600"))
	if got := marshal(t, get(out, "failed")) + " " + marshal(t, get(out, "samples")) + " " + marshal(t, get(out, "min_used_kb")); got != "1 11 400000" {
		t.Errorf("failed, samples, min = %s", got)
	}
}

func TestHeapSampleStopsAtTheFirstRefusedPageWithNullFigures(t *testing.T) {
	s, _ := heapRig(t)
	s.Station.SpyPages["sysInfo"] = &readtoolstest.SpyPage{Code: 403}
	out := callOK(t, s, "n4_heap_sample")
	if get(out, "min_used_kb") != nil || marshal(t, get(out, "samples")) != "0" || len(s.Station.SpyRequests) != 1 {
		t.Errorf("reply %s, requests %v", pyjson.Repr(out), s.Station.SpyRequests)
	}
	if note, _ := get(out, "read_note").(string); !strings.Contains(note, "sysInfo") {
		t.Errorf("read_note %q", note)
	}
}
