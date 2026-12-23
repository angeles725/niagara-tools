package blackbox

// n4_restart_forensics (#1309): was the last stop clean, and how large is the loss window. Read-only.
// The fixtures: the recorded sysInfo page (up 14034.985 s), a station clock of 2026-11-16T00:44:00-06:00
// (so the boot was 2026-11-15T20:50:05-06:00), a stationManager page, and the history answers.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	rfSecurityHead = "Timestamp,Operation,User,Message\n"
	rfManager      = "sysManagers/stationManager"
	rfClock        = "2026-11-16T00:44:00.000-06:00"
)

// rfStatsPage is a stationManager page with the last successful save time.
func rfStatsPage(saved string) boxstation.SpyPage {
	return boxstation.SpyPage{Body: []byte("<html><body><table><tr><th colspan='2'>StationManager</th></tr>" +
		"<tr><td>lastSuccessfulSaveTime</td><td>" + saved + "</td></tr></table></body></html>")}
}

// rfHistory is the extension row of a regular history of the given interval (ms) whose last record is last.
func rfHistory(name, interval, last string) string {
	return "slot:/Plant/" + name + "/hist,history:NumericIntervalHistoryExt,true,/FakeStation/" + name + ",1:1000,roll,false:" +
		interval + "," + last + ",%parent.name%"
}

// rfRig is a connected servlet rig of the given version with every source of the tool answering, the
// station quiet: the last save at 18:30, the last audit record at 20:49, two histories recorded right
// up to the boot, no Startup or Shutdown event.
func rfRig(t *testing.T, version string) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := servletRig(t, nil)
	r.Station.SetVersion(version)
	r.Connect(nil)
	shxSystemService(r.Station, map[string][2]string{"systemTime": {"baja:AbsTime", rfClock}})
	shxServeSpy(sv, rtSysInfo, boxstation.SpyPage{Body: shxSpyFixture(t, "sysinfo.html")})
	shxServeSpy(sv, rfManager, rfStatsPage("2026-11-15T18:30:00.000-06:00"))
	rfRoutes(sv, rfSecurityHead, map[string]string{"Temp": "2026-11-15T20:49:30.000-06:00",
		"Press": "2026-11-15T20:48:00.000-06:00"})
	return r, sv
}

// rfRoutes answers the reads of the tool: the security events (securityCSV), the audit, the
// extensions (Temp every minute, Press every 5), and each history's last record before the boot.
func rfRoutes(sv *boxstation.Servlets, securityCSV string, before map[string]string) {
	routes := []boxstation.OrdRoute{
		{Needle: "SecurityHistory", Body: []byte(securityCSV)},
		{Needle: "history:/FakeStation/AuditHistory?end=", Body: []byte("Timestamp\n2026-11-15T20:49:00.000-06:00\n")},
		{Needle: "history:HistoryExt", Body: []byte("Slot Path,Type,Enabled,Id,C,C,C,C,C\n" +
			rfHistory("Temp", "60000", "2026-11-16T00:43:00.000-06:00") + "\n" + rfHistory("Press", "300000", "2026-11-16T00:40:00.000-06:00") + "\n")},
	}
	for name, at := range before {
		routes = append(routes, boxstation.OrdRoute{Needle: "history:/FakeStation/" + name + "?end=", Body: []byte("Timestamp\n" + at + "\n")})
	}
	routeOrds(sv, routes...)
}

func rfRun(r *Rig) map[string]any {
	r.T.Helper()
	return r.Srv.OK("n4_restart_forensics", nil)
}

func rfEvidence(out map[string]any) string { return strings.Join(rfStrs(out["evidence"]), "\n") }

func rfStrs(v any) []string {
	var out []string
	for _, x := range v.([]any) {
		out = append(out, x.(string))
	}
	return out
}

func TestRestartForensicsOn415AStartupWithNoShutdownBeforeItIsAnUncleanStop(t *testing.T) {
	t.Parallel()
	r, sv := rfRig(t, "4.15.6.20")
	rfRoutes(sv, rfSecurityHead+"2026-11-15T20:50:30.000-06:00,Startup,,Station startup has completed.\n"+
		"2026-11-10T09:00:00.000-06:00,Startup,,Station startup has completed.\n", nil)
	out := rfRun(r)
	if out["verdict"] != "unclean_stop_recorded" || out["probable_unclean_stop"] != true {
		t.Errorf("verdict %v flag %v", out["verdict"], out["probable_unclean_stop"])
	}
	if ev := rfEvidence(out); !strings.Contains(ev, "Startup at 2026-11-15T20:50:30.000-06:00") ||
		!strings.Contains(ev, "Startup at 2026-11-10T09:00:00.000-06:00") || !strings.Contains(ev, "no Shutdown") {
		t.Errorf("evidence = %s", ev)
	}
}

func TestRestartForensicsOn415AShutdownBeforeTheStartupIsACleanStop(t *testing.T) {
	t.Parallel()
	r, sv := rfRig(t, "4.15.6.20")
	rfRoutes(sv, rfSecurityHead+"2026-11-15T20:50:30.000-06:00,Startup,,Station startup has completed.\n"+
		"2026-11-15T20:49:40.000-06:00,Shutdown,,Station shutdown has been requested.\n"+
		"2026-11-10T09:00:00.000-06:00,Startup,,Station startup has completed.\n", nil)
	out := rfRun(r)
	if out["verdict"] != "clean_stop_recorded" || out["probable_unclean_stop"] != false {
		t.Errorf("verdict %v flag %v", out["verdict"], out["probable_unclean_stop"])
	}
	if ev := rfEvidence(out); !strings.Contains(ev, "Shutdown at 2026-11-15T20:49:40.000-06:00") {
		t.Errorf("evidence = %s", ev)
	}
}

func TestRestartForensicsOn414AHistoryGapBeforeTheBootIsAProbableUncleanStop(t *testing.T) {
	t.Parallel()
	r, sv := rfRig(t, "4.14.0.162")
	rfRoutes(sv, "", map[string]string{"Temp": "2026-11-15T20:20:00.000-06:00", "Press": "2026-11-15T20:48:00.000-06:00"})
	out := rfRun(r)
	if out["verdict"] != "probable_unclean_stop" || out["probable_unclean_stop"] != true {
		t.Errorf("verdict %v flag %v", out["verdict"], out["probable_unclean_stop"])
	}
	gaps := objects(out["histories"].(map[string]any)["gaps"])
	if len(gaps) != 1 || gaps[0]["history_id"] != "/FakeStation/Temp" || gaps[0]["last_before_boot"] != "2026-11-15T20:20:00.000-06:00" {
		t.Errorf("gaps = %v", gaps)
	}
	if ev := rfEvidence(out); !strings.Contains(ev, "/FakeStation/Temp") || strings.Contains(ev, "/FakeStation/Press") {
		t.Errorf("evidence = %s", ev)
	}
	if audit := out["audit_events"].(map[string]any); audit["status"] != "not_checked" || !strings.Contains(audit["reason"].(string), "4.15") {
		t.Errorf("audit_events = %v", audit)
	}
}

func TestRestartForensicsOn414WithNothingUnusualNeverSaysClean(t *testing.T) {
	t.Parallel()
	r, _ := rfRig(t, "4.14.0.162")
	out := rfRun(r)
	if out["verdict"] != "no_evidence_of_unclean_stop" || out["probable_unclean_stop"] != false {
		t.Errorf("verdict %v flag %v", out["verdict"], out["probable_unclean_stop"])
	}
	if strings.Contains(asJSONText(t, out), "clean_stop_recorded") {
		t.Errorf("a 4.14 reply says clean: %v", out)
	}
	if note, _ := out["limit_note"].(string); !strings.Contains(note, "no clean-stop marker") {
		t.Errorf("limit_note = %q", out["limit_note"])
	}
}

func TestRestartForensicsGivesTheUptimeTheSaveAndTheLossWindow(t *testing.T) {
	t.Parallel()
	r, _ := rfRig(t, "4.14.0.162")
	out := rfRun(r)
	if up := out["uptime"].(map[string]any); up["uptime_s"] != 14034.985 {
		t.Errorf("uptime = %v", up)
	}
	if boot := out["boot"].(map[string]any); boot["time"] != "2026-11-15T20:50:05.015-06:00" {
		t.Errorf("boot = %v", boot)
	}
	if save := out["last_save"].(map[string]any); save["status"] != "ok" || save["time"] != "2026-11-15T18:30:00.000-06:00" {
		t.Errorf("last_save = %v", save)
	}
	loss := out["loss_window"].(map[string]any)
	if loss["seconds"] != 8340.0 || loss["from"] != "2026-11-15T18:30:00.000-06:00" || loss["to"] != "2026-11-15T20:49:00.000-06:00" {
		t.Errorf("loss_window = %v", loss)
	}
}

func TestRestartForensicsSaysWhatItCouldNotReadWithItsReason(t *testing.T) {
	t.Parallel()
	r, sv := rfRig(t, "4.14.0.162")
	shxServeSpy(sv, rfManager, boxstation.SpyPage{Status: 403})
	shxServeSpy(sv, rtSysInfo, boxstation.SpyPage{Status: 404})
	out := rfRun(r)
	for _, key := range []string{"last_save", "uptime"} {
		if section := out[key].(map[string]any); section["status"] == "ok" || section["status"] == nil {
			t.Errorf("%s = %v", key, section)
		}
	}
	if out["boot"] != nil || out["loss_window"] != nil || out["boot_note"] == nil || out["loss_window_note"] == nil {
		t.Errorf("boot %v loss_window %v", out["boot"], out["loss_window"])
	}
	if h := out["histories"].(map[string]any); h["status"] != "not_checked" || h["reason"] == nil {
		t.Errorf("histories = %v", h)
	}
	if out["verdict"] != "no_evidence_of_unclean_stop" && out["verdict"] != "not_determined" {
		t.Errorf("verdict = %v", out["verdict"])
	}
}

func TestRestartForensicsIsReadOnlyAndSaysTheNonCriticalLimit(t *testing.T) {
	t.Parallel()
	r, sv := rfRig(t, "4.14.0.162")
	out := rfRun(r)
	for _, key := range []string{"confirmation_token", "plan", "batch_id"} {
		if _, has := out[key]; has {
			t.Errorf("a read carries %s", key)
		}
	}
	if lines := r.Lines("journal.jsonl"); len(lines) != 0 {
		t.Errorf("journal = %v", lines)
	}
	if note, _ := out["non_critical_note"].(string); !strings.Contains(note, "Non-Critical") || !strings.Contains(note, "log history") {
		t.Errorf("non_critical_note = %q", note)
	}
	for _, p := range shxSpyRequests(sv) {
		if strings.Contains(p, "action") {
			t.Errorf("a page that acts was read: %s", p)
		}
	}
}
