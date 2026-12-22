package blackbox

// n4_mstp_report counters=true (#1283): the Tokens counters of each port, a lead for the trunk and the
// slots against the values the coprocessor reports. The fixtures are built from the slot names of
// BTokens (receivedTokens, generatedTokens, parseAllMetrics and the lower-cased counter keys), not
// captures of a station. Slot reads only: the fake station fails the test on a write or an invoke.

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// watchWrites fails the test when the station receives a write or an invoke.
func watchWrites(t *testing.T, r *Rig) {
	t.Helper()
	var mu sync.Mutex
	r.Station.SetHook(func(frame map[string]any) (int, []byte) {
		for _, m := range objects(frame["m"]) {
			b, _ := m["b"].(map[string]any)
			if sck, _ := b["sck"].(string); sck == "syncTo" || sck == "invokeAction" {
				mu.Lock()
				t.Errorf("the station received %s", sck)
				mu.Unlock()
			}
		}
		return 0, nil
	})
}

func tokensPort(t *testing.T, out map[string]any, name string) map[string]any {
	t.Helper()
	tok, _ := mstpPortOf(t, out, name)["tokens"].(map[string]any)
	if tok == nil {
		t.Fatalf("port %s has no tokens: %v", name, mstpPortOf(t, out, name))
	}
	return tok
}

func TestMstpCountersPortWithNoTokensChildGetsTheAdviceAndNothingElse(t *testing.T) {
	t.Parallel()
	r, _ := mstpRig(t, []mstpPort{{name: "P1", netNum: 2, addr: 1, maxMstr: 60}}, nil)
	watchWrites(t, r)
	p := mstpPortOf(t, r.Srv.OK("n4_mstp_report", Args{"counters": true}), "P1")
	if p["tokens"] != nil {
		t.Errorf("tokens = %v", p["tokens"])
	}
	gdrContains(t, "tokens_advice", p["tokens_advice"], "add one for a baseline")
}

func TestMstpCountersWithParseAllMetricsOffGivesTheTwoRealSlotsAndNeverOk(t *testing.T) {
	t.Parallel()
	r, _ := mstpRig(t, []mstpPort{{name: "P1", netNum: 2, addr: 1, maxMstr: 60,
		tokens: [][2]string{{"receivedTokens", "12.5"}, {"generatedTokens", "3"}}}}, nil)
	watchWrites(t, r)
	tok := tokensPort(t, r.Srv.OK("n4_mstp_report", Args{"counters": true}), "P1")
	if tok["received_tokens"] != 12.5 || tok["generated_tokens"] != 3.0 || tok["parse_all_metrics"] != false ||
		tok["classification"] != "not_measured" || tok["counters"] != nil {
		t.Errorf("tokens = %v", tok)
	}
	gdrContains(t, "note", tok["note"], "enable Parse All Metrics to see the rest (a write)")
	gdrContains(t, "lag", tok["lag_note"], "one update interval old")
}

// rxbytestotal flat over the window with solemaster 1: nothing is heard on the wire (the class does not
// say the trunk is healthy).
func TestMstpCountersSoleMasterWithFlatBytesIsNoTrafficHeard(t *testing.T) {
	t.Parallel()
	r, _ := mstpRig(t, []mstpPort{{name: "P1", netNum: 2, addr: 1, maxMstr: 60, tokens: [][2]string{
		{"receivedTokens", "0"}, {"parseAllMetrics", "true"}, {"solemaster", "1"}, {"rxbytestotal", "100"}, {"validframes", "0"}}}}, nil)
	watchWrites(t, r)
	tok := tokensPort(t, r.Srv.OK("n4_mstp_report", Args{"counters": true, "window_s": 1}), "P1")
	if tok["classification"] != "no_traffic_heard" || tok["window_s"] != 1.0 {
		t.Errorf("tokens = %v", tok)
	}
	gdrContains(t, "label", tok["classification_label"], "inferred from the Tokens help page")
}

func TestMstpCountersRisingCrcCounterIsNoisyWithItsRate(t *testing.T) {
	// serial: the counters change 300 ms in, between the two samples
	r, _ := mstpRig(t, []mstpPort{{name: "P1", netNum: 2, addr: 1, maxMstr: 60, tokens: [][2]string{
		{"parseAllMetrics", "true"}, {"solemaster", "0"}, {"rxbytestotal", "100"}, {"badheadercrc", "4"}}}}, nil)
	time.AfterFunc(300*time.Millisecond, func() {
		r.Station.Do(func(st *boxstation.Station) {
			tok := st.Root().Child("Drivers").Child("BacnetNetwork").Child("bacnetComm").Child("network").Child("P1").Child("Tokens")
			tok.Child("badheadercrc").Value = "9"
			tok.Child("rxbytestotal").Value = "500"
		})
	})
	tok := tokensPort(t, r.Srv.OK("n4_mstp_report", Args{"counters": true, "window_s": 1}), "P1")
	rates, _ := tok["rates"].(map[string]any)
	crc, _ := rates["badheadercrc"].(map[string]any)
	if tok["classification"] != "noisy" || crc["change"] != 5.0 || crc["per_s"] != 5.0 {
		t.Errorf("tokens = %v", tok)
	}
	used, _ := tok["classification_counters"].(map[string]any)
	if used["badheadercrc"] == nil {
		t.Errorf("classification_counters = %v", used)
	}
}

// The slots against the dump of the coprocessor: 40 against 127 is reported, equal values report
// nothing and a value the dump lacks is not_measured.
func TestMstpCountersSlotAgainstCoprocessorValue(t *testing.T) {
	t.Parallel()
	r, _ := mstpRig(t, []mstpPort{{name: "P1", netNum: 2, addr: 1, maxMstr: 40, tokens: [][2]string{
		{"parseAllMetrics", "true"}, {"maxmaster", "127"}, {"maxinfoframes", "20"}}}}, nil)
	out := r.Srv.OK("n4_mstp_report", Args{"counters": true})
	rows := objects(tokensPort(t, out, "P1")["slot_differs_from_coprocessor"])
	if len(rows) != 2 || rows[0]["slot"] != "maxMaster" || rows[0]["slot_value"] != 40.0 || rows[0]["coprocessor_value"] != 127.0 ||
		rows[0]["result"] != "differs" || rows[1]["slot"] != "mstpAddress" || rows[1]["result"] != "not_measured" {
		t.Errorf("rows = %v (maxInfoFrames 20 = 20 reports nothing)", rows)
	}
	if got := mstpFindings(out, "slot_differs_from_coprocessor"); len(got) != 1 || got[0]["slot"] != "maxMaster" {
		t.Errorf("findings = %v", got)
	}
}

// Without counters the reply is the one the tool gave before; a window needs counters.
func TestMstpCountersOffKeepsTheReplyAndAWindowNeedsThem(t *testing.T) {
	t.Parallel()
	r, _ := mstpRig(t, []mstpPort{{name: "P1", netNum: 2, addr: 1, maxMstr: 60, tokens: [][2]string{{"receivedTokens", "1"}}}}, nil)
	for _, args := range []Args{nil, {"counters": false}} {
		p := mstpPortOf(t, r.Srv.OK("n4_mstp_report", args), "P1")
		if _, has := p["tokens"]; has || p["tokens_advice"] != nil {
			t.Errorf("args %v: port = %v", args, p)
		}
	}
	gdrContains(t, "refusal", r.Srv.Err("n4_mstp_report", Args{"window_s": 5}), "counters=true")
}

// A counter the second reading lacks is unknown there, not 0 (#1820).
func TestMstpCountersMissingFromTheSecondReadingIsUnknown(t *testing.T) {
	// serial: the slot goes 300 ms in, between the two samples
	r, _ := mstpRig(t, []mstpPort{{name: "P1", netNum: 2, addr: 1, maxMstr: 60, tokens: [][2]string{
		{"parseAllMetrics", "true"}, {"solemaster", "1"}, {"rxbytestotal", "100"}}}}, nil)
	time.AfterFunc(300*time.Millisecond, func() {
		r.Station.Do(func(st *boxstation.Station) {
			tok := st.Root().Child("Drivers").Child("BacnetNetwork").Child("bacnetComm").Child("network").Child("P1").Child("Tokens")
			tok.Children = slices.DeleteFunc(tok.Children, func(n *boxstation.Node) bool { return n.Name == "solemaster" })
		})
	})
	tok := tokensPort(t, r.Srv.OK("n4_mstp_report", Args{"counters": true, "window_s": 1}), "P1")
	used, _ := tok["classification_counters"].(map[string]any)
	if !same(used["solemaster"], map[string]any{"first": 1, "second": nil}) {
		t.Errorf("solemaster = %v (tokens %v)", used["solemaster"], tok)
	}
}
