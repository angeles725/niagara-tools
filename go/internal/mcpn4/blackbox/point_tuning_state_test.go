package blackbox

// n4_point_tuning_state (#1281): the tuning state of one proxy point from its proxy extension's spy page, one GET,
// read by row name. The Modbus page below is the lab capture of 2026-11-30 as the issue records it (its layout is
// written from that description); the BACnet rows are written from the code's own printing, not captured.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	ptsPoint = "station:|slot:/Drivers/ModbusNet/Dev$201/Temp"
	ptsPage  = spyNav + "/Drivers/ModbusNet/Dev$201/Temp/proxyExt"
)

// ptsHTML is a spy page: a ProxyExt table of name/value rows, then the base page's headings.
func ptsHTML(rows ...string) []byte {
	var b strings.Builder
	b.WriteString("<html><body><table><tr><th colspan='2'>ProxyExt</th></tr>")
	for i := 0; i+1 < len(rows); i += 2 {
		b.WriteString("<tr><td>" + rows[i] + "</td><td>" + rows[i+1] + "</td></tr>")
	}
	b.WriteString("</table><table><tr><th colspan='2'>Properties</th></tr><tr><td>status</td><td>{stale}</td></tr></table></body></html>")
	return []byte(b.String())
}

// ptsModbus is the lab capture: stale, nothing read or written yet, the point down and disabled.
func ptsModbus() []string {
	return []string{"fatalFault", "false", "stale", "true", "readFault", "null", "writeFault", "null", "lastWorking", "null",
		"convErrP2D", "false", "convErrD2P", "false", "tuning.subscribed", "false", "tuning.readTicks", "null",
		"tuning.writeTicks", "null", "tuning.wrieDesiredTicks", "null", "tuning.writePending", "false",
		"tuning.state", "{down disabled desiredSub}", "tuning.processId", "183"}
}

func ptsRig(t *testing.T, rows ...string) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := servletRig(t, nil)
	if rows != nil {
		shxServeSpy(sv, ptsPage, boxstation.SpyPage{Body: ptsHTML(rows...)})
	}
	return r, sv
}

func TestPointTuningStateReadsTheCapturedModbusPage(t *testing.T) {
	t.Parallel()
	r, sv := ptsRig(t, ptsModbus()...)
	out := r.Srv.OK("n4_point_tuning_state", Args{"point": ptsPoint})
	want := `{"fatal_fault":false,"last_working_age_s":null,"read_age_s":null,"read_fault":null,"stale":true,"state":"{down disabled desiredSub}",` +
		`"subscribed":false,"write_age_s":null,"write_desired_age_s":null,"write_fault":null,"write_pending":false}`
	got := map[string]any{}
	for _, k := range []string{"fatal_fault", "last_working_age_s", "read_age_s", "read_fault", "stale", "state", "subscribed", "write_age_s",
		"write_desired_age_s", "write_fault", "write_pending"} {
		v, has := out[k]
		if !has {
			t.Errorf("no %s in %s", k, jsonOf(t, out))
		}
		got[k] = v
	}
	if jsonOf(t, got) != want {
		t.Errorf("got  %s\nwant %s", jsonOf(t, got), want)
	}
	if out["status"] != "ok" || out["page"] != ptsPage || out["process_id"] != float64(183) || out["bacnet"] != nil {
		t.Errorf("reply %s", jsonOf(t, out))
	}
	if at, _ := out["observed_at"].(string); at == "" {
		t.Errorf("no observed_at")
	}
	if note, _ := out["note"].(string); !strings.Contains(note, "ages at the moment of the read") || !strings.Contains(note, "faultCause") {
		t.Errorf("note %q", note)
	}
	wantStrings(t, "spy requests", shxSpyRequests(sv), []string{"/ord?spy:/" + spyNav + "/Drivers/ModbusNet/Dev%24201/Temp/proxyExt"})
}

func TestPointTuningStateParsesAgesAndIgnoresUnknownRowsAndTheMisspeltOne(t *testing.T) {
	t.Parallel()
	rows := []string{"stale", "false", "tuning.writeTicks", "3sec", "tuning.readTicks", "120ms", "lastWorking", "2sec",
		"tuning.writePending", "true", "somethingNew", "42"} // no wrieDesiredTicks row, an unknown row
	r, _ := ptsRig(t, rows...)
	out := r.Srv.OK("n4_point_tuning_state", Args{"point": ptsPoint})
	if out["write_age_s"] != float64(3) || out["read_age_s"] != 0.12 || out["last_working_age_s"] != float64(2) ||
		out["write_pending"] != true || out["write_desired_age_s"] != nil || out["fatal_fault"] != nil {
		t.Errorf("reply %s", jsonOf(t, out))
	}
	if _, has := out["somethingNew"]; has {
		t.Errorf("an unknown row was passed on")
	}
	r, _ = ptsRig(t, "stale", "false", "tuning.wrieDesiredTicks", "5sec")
	if out := r.Srv.OK("n4_point_tuning_state", Args{"point": ptsPoint}); out["write_desired_age_s"] != float64(5) {
		t.Errorf("the platform's own spelling is read when present: %s", jsonOf(t, out))
	}
}

func TestPointTuningStateAnAgeInAnUnknownUnitIsNullWithANote(t *testing.T) {
	t.Parallel()
	r, _ := ptsRig(t, "stale", "false", "tuning.writeTicks", "3 fortnights")
	out := r.Srv.OK("n4_point_tuning_state", Args{"point": ptsPoint})
	if out["write_age_s"] != nil || !strings.Contains(jsonOf(t, out["notes"]), "tuning.writeTicks") {
		t.Errorf("reply %s", jsonOf(t, out))
	}
}

func TestPointTuningStateAddsTheBacnetRowsAsPrinted(t *testing.T) {
	t.Parallel()
	// written from the code's own printing of BBacnetProxyExt (not captured on a station)
	r, _ := ptsRig(t, append(ptsModbus(), "asnType", "Real", "lastReadError", "null", "lastWriteLevel", "8", "subState", "{subscribed}",
		"prioritizedPV", "21.5")...)
	out := r.Srv.OK("n4_point_tuning_state", Args{"point": ptsPoint})
	if got := jsonOf(t, out["bacnet"]); got != `{"last_read_error":null,"last_write_level":"8","prioritized_pv":"21.5","sub_state":"{subscribed}"}` {
		t.Errorf("bacnet %s", got)
	}
}

func TestPointTuningStateAPointWithNoProxyExtensionIsNotChecked(t *testing.T) {
	t.Parallel()
	r, sv := ptsRig(t) // no page: the station answers Spy Not Found
	out := r.Srv.OK("n4_point_tuning_state", Args{"point": ptsPoint})
	if out["status"] != "not_checked" || !strings.Contains(out["reason"].(string), "no proxyExt page") {
		t.Errorf("reply %s", jsonOf(t, out))
	}
	if len(shxSpyRequests(sv)) != 1 {
		t.Errorf("requests %v: one GET", shxSpyRequests(sv))
	}
	if _, has := out["stale"]; has {
		t.Errorf("a point that was not read has no state: %s", jsonOf(t, out))
	}
}

func TestPointTuningStateAForbiddenPageSaysSpyPagesNeedASuperUser(t *testing.T) {
	t.Parallel()
	r, sv := ptsRig(t)
	shxServeSpy(sv, ptsPage, boxstation.SpyPage{Status: 403})
	out := r.Srv.OK("n4_point_tuning_state", Args{"point": ptsPoint})
	if out["status"] != "not_checked" || !strings.Contains(out["reason"].(string), "super user") {
		t.Errorf("reply %s", jsonOf(t, out))
	}
}

func TestPointTuningStateAPageWithoutAProxyExtTableIsNotChecked(t *testing.T) {
	t.Parallel()
	r, sv := ptsRig(t)
	shxServeSpy(sv, ptsPage, boxstation.SpyPage{Body: []byte("<html><body><table><tr><th colspan='2'>Other</th></tr><tr><td>a</td><td>b</td></tr></table></body></html>")})
	out := r.Srv.OK("n4_point_tuning_state", Args{"point": ptsPoint})
	if out["status"] != "not_checked" || !strings.Contains(out["reason"].(string), "ProxyExt table") {
		t.Errorf("reply %s", jsonOf(t, out))
	}
}

func TestPointTuningStateRefusesABadPointBeforeAnyRequest(t *testing.T) {
	t.Parallel()
	r, sv := ptsRig(t, ptsModbus()...)
	for _, bad := range []string{"", "Drivers/Net", "station:|slot:/Drivers//Net", "station:|slot:/Drivers/x$3ftoken$3dy"} {
		if res := r.Srv.Call("n4_point_tuning_state", Args{"point": bad}); !res.IsError {
			t.Errorf("point %q: %s", bad, jsonOf(t, res.Raw))
		}
	}
	if res := r.Srv.Request("tools/call", Args{"name": "n4_point_tuning_state", "arguments": Args{}}); Dig(res, "error", "message") == nil {
		t.Errorf("no point: %v", res)
	}
	if got := shxSpyRequests(sv); len(got) != 0 {
		t.Errorf("a refused call reached the station: %v", got)
	}
}
