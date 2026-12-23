package blackbox

// n4_commissioning_report, the audit_trail section (#1198), second half: scope, defaults, journal and
// the reads the three audit tools keep recording.

import (
	"strings"
	"testing"
)

func TestCommissioningAuditTrailIsSkippedBelowTheWholeStationAndReadsNothing(t *testing.T) {
	t.Parallel()
	r, sv := atRig(t)
	gets, posts := getCount(sv), r.Station.Requests()
	out := r.Srv.OK("n4_commissioning_report", Args{"scope": Folder, "sections": []any{"audit_trail"}})
	s := shxSection(t, out, "audit_trail")
	if s["state"] != "skipped" || !strings.Contains(comSummary(out, "audit_trail"), "skipped: the scope is not the whole station") {
		t.Errorf("subtree scope: %v / %q", s, comSummary(out, "audit_trail"))
	}
	if len(s["checks"].(map[string]any)) != 6 || getCount(sv) != gets || r.Station.Requests() != posts {
		t.Errorf("checks %v, %d GETs, %d POSTs more", s["checks"], getCount(sv)-gets, r.Station.Requests()-posts)
	}
}

func TestCommissioningAuditTrailIsNotInTheDefaultSections(t *testing.T) {
	t.Parallel()
	r, sv := atRig(t)
	out := r.Srv.OK("n4_commissioning_report", Args{})
	if out["audit_trail"] != nil || comSummary(out, "audit_trail") != "" {
		t.Errorf("audit_trail built without being asked: %v", out["audit_trail"])
	}
	for _, o := range ordRequests(sv) {
		if strings.Contains(o, "AuditHistoryService") || strings.Contains(o, "SecurityAuditHistorySource") || strings.Contains(o, "operation = 'Login'") {
			t.Errorf("an audit trail read without the section: %s", o)
		}
	}
}

func TestCommissioningAuditTrailReadsWithoutPlanTokenOrJournal(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	r, sv := uaRigWith(t, "", func(o *Options) {
		o.AllowWrites, o.StateDir, o.WriteScopes, o.MaxWrites = true, dir, []string{Folder}, 200
	})
	r.StateDir = dir
	atSetUsers(r, "admin", "old")
	atPolicy(r, false, "6")
	routeOrds(sv, atRoutes(atSource(atServicePath, "false", "1:5000", "roll"), atSource(atSecurityPath, "true", "1:5000", "roll"), 3)...)
	_, _ = atSection(t, r)
	if lines := r.Lines("journal.jsonl"); len(lines) != 0 {
		t.Errorf("journal = %v", lines)
	}
	tools := map[string]int{}
	for _, line := range r.Lines("audit.jsonl") {
		name, _ := line["tool"].(string)
		tools[name]++
	}
	if len(tools) != 1 || tools["n4_commissioning_report"] != 1 {
		t.Errorf("audit lines by tool = %v, want only the report's own read", tools)
	}
}

func TestCommissioningAuditTrailNamesTheUsersWhoseSlotsWereNotRead(t *testing.T) {
	t.Parallel()
	r, sv := uaRig(t, "")
	for _, name := range []string{"admin", "off", "old", "idle"} { // ghost has no authenticator and no auto logoff
		upUser(r, name, "2031-05-06T00:00:00.000-06:00", false, upLogoff(true, ""), nil)
	}
	atPolicy(r, true, "")
	routeOrds(sv, atRoutes(atSource(atServicePath, "true", "1:5000", "roll"), atSource(atSecurityPath, "true", "1:5000", "roll"), 3)...)
	s, _ := atSection(t, r)
	for _, name := range []string{"users_password_never_expires", "users_auto_logoff_off"} {
		c := comWant(t, s, name, 0)
		if c["users"] != 5.0 || c["not_read"] != 1.0 {
			t.Errorf("%s = %v", name, c)
		}
	}
}

func TestTheThreeAuditToolsStillRecordTheirOwnRead(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	r, sv := uaRigWith(t, "", func(o *Options) {
		o.AllowWrites, o.StateDir, o.WriteScopes, o.MaxWrites = true, dir, []string{Folder}, 200
	})
	r.StateDir = dir
	atSetUsers(r, "admin", "old")
	atPolicy(r, false, "6")
	routeOrds(sv, atRoutes(atSource(atServicePath, "false", "1:5000", "roll"), atSource(atSecurityPath, "true", "1:5000", "roll"), 3)...)
	for _, tool := range []string{"n4_audit_trail_health", "n4_users_audit", "n4_security_policy"} {
		r.Srv.OK(tool, nil)
	}
	tools := map[string]int{}
	for _, line := range r.Lines("audit.jsonl") {
		name, _ := line["tool"].(string)
		tools[name]++
	}
	for _, tool := range []string{"n4_audit_trail_health", "n4_users_audit", "n4_security_policy"} {
		if tools[tool] != 1 {
			t.Errorf("audit lines by tool = %v, want one read of %s", tools, tool)
		}
	}
}
