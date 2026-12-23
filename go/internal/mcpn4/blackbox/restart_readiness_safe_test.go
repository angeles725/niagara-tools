package blackbox

// The safe-state lists, the failures and the bounds of n4_restart_readiness (#1227).

import (
	"strings"
	"testing"
)

func rdyList(t *testing.T, out map[string]any, name string) map[string]any {
	t.Helper()
	l, ok := out["safe_state"].(map[string]any)[name].(map[string]any)
	if !ok {
		t.Fatalf("safe_state.%s = %v", name, out["safe_state"])
	}
	return l
}

func TestRestartReadinessSafeStateListsNullFallbackNrioCommLossAndNrioWriteOnStart(t *testing.T) {
	t.Parallel()
	r, _ := rdyRig(t, rdyFull())
	out := rdyRun(r, nil)
	nf := rdyList(t, out, "null_fallback")
	if nf["count"] != 2.0 || nf["more"] != false || strings.Join(sortedStrings(nf["items"], "ord"), "|") !=
		"station:|slot:/Drivers/ModbusNet/DevM/points/MNull|station:|slot:/Drivers/NrioNet/DevR/points/RNull" {
		t.Errorf("null_fallback = %v", nf)
	}
	cl := rdyList(t, out, "nrio_comm_loss_defaults_off")
	if cl["count"] != 1.0 || objects(cl["items"])[0]["ord"] != "station:|slot:/Drivers/NrioNet/Mod1" {
		t.Errorf("nrio_comm_loss_defaults_off = %v", cl)
	}
	ws := rdyList(t, out, "nrio_write_on_start_false")
	if ws["count"] != 1.0 || objects(ws["items"])[0]["ord"] != "station:|slot:/Drivers/NrioNet/TuningPolicies/defaultPolicy" {
		t.Errorf("nrio_write_on_start_false = %v", ws)
	}
}

func TestRestartReadinessAStationWithoutNrioCountsZeroAndAsksNoModuleQuery(t *testing.T) {
	t.Parallel()
	tb := rdyFull()
	tb.networks = strings.ReplaceAll(tb.networks, "nrio:NrioNetwork", "other:OtherNetwork")
	tb.points = strings.ReplaceAll(tb.points, "nrio:Nrio16WriteProxyExt", "other:OtherProxyExt")
	r, sv := rdyRig(t, tb)
	out := rdyRun(r, nil)
	if rdyList(t, out, "nrio_comm_loss_defaults_off")["count"] != 0.0 || strings.Contains(strings.Join(ordRequests(sv), "\n"), "nrio:NrioModule") {
		t.Errorf("reply = %v", out["safe_state"])
	}
}

func TestRestartReadinessAFailedReadIsNotCheckedAndNeverAVerdict(t *testing.T) {
	t.Parallel()
	tb := rdyFull()
	tb.policies = ""
	r, _ := rdyRig(t, tb)
	out := rdyRun(r, nil)
	for name, v := range rdyVerdicts(out) {
		if v != "" && name != "NPt" && name != "RNull" { // niagara and a null NRIO output need no policy
			t.Errorf("%s has verdict %q without the policies", name, v)
		}
	}
	if nc := out["not_checked"].([]any); len(nc) == 0 || nc[0] != "policies" {
		t.Errorf("not_checked = %v", out["not_checked"])
	}
	tb = rdyFull()
	tb.points = ""
	r, _ = rdyRig(t, tb)
	points := rdyRun(r, nil)["points"].(map[string]any)
	if points["status"] != "not_checked" || points["count"] != nil {
		t.Errorf("points = %v", points)
	}
}

func TestRestartReadinessAFailedDeviceTableLeavesTheDeviceDependentVerdictsOut(t *testing.T) {
	t.Parallel()
	tb := rdyFull()
	tb.devices = ""
	r, _ := rdyRig(t, tb)
	got := rdyVerdicts(rdyRun(r, nil))
	if got["BDown"] != "" || got["BUp"] != "" || got["NPt"] != "no-write-until-change" {
		t.Errorf("verdicts = %v", got)
	}
}

func TestRestartReadinessCapsTheListAndAsksOneQueryPerTableAndIsReadOnly(t *testing.T) {
	t.Parallel()
	r, sv := rdyRig(t, rdyFull())
	out := rdyRun(r, Args{"limit": 3})
	points := out["points"].(map[string]any)
	if points["count"] != 8.0 || len(points["items"].([]any)) != 3 || points["more"] != true {
		t.Errorf("points = %v", points)
	}
	n := 0
	for _, o := range ordRequests(sv) {
		if strings.Contains(o, "|bql:") {
			n++
		}
	}
	if n != 5 || out["confirmation_token"] != nil || out["plan"] != nil || len(r.Lines("journal.jsonl")) != 0 {
		t.Errorf("%d queries; reply %v", n, out)
	}
}
