package blackbox

// n4_commissioning_report, the audit_trail section (#1198): the audit service and its security source,
// the size of the trail, the users' password aging and auto logoff and the station policy, read through
// the code of n4_audit_trail_health, n4_users_audit and n4_security_policy.

import (
	"strings"
	"testing"
)

func TestCommissioningAuditTrailFindsADisabledServiceAndTheUsersWhoNeverExpireOrLogOff(t *testing.T) {
	t.Parallel()
	r, _ := atRig(t)
	s, out := atSection(t, r)
	comWant(t, s, "audit_service_absent_or_disabled", 1, atServicePath)
	comWant(t, s, "security_source_disabled", 0)
	comWant(t, s, "trail_at_default_capacity", 0)
	comWant(t, s, "users_password_never_expires", 1, atUsers+"admin")
	comWant(t, s, "users_auto_logoff_off", 1, atUsers+"old")
	if s["state"] != "findings" || s["findings"] != 3.0 || comSummary(out, "audit_trail") != "audit_trail: 3 finding(s)" {
		t.Errorf("state %v, findings %v, summary %q", s["state"], s["findings"], comSummary(out, "audit_trail"))
	}
	if fact := comFact(comCheck(t, s, "audit_service_absent_or_disabled"), atServicePath); !strings.Contains(fact, "enabled is false") {
		t.Errorf("fact = %q", fact)
	}
}

func TestCommissioningAuditTrailListsThePolicyAsInformationNotAsAFailure(t *testing.T) {
	t.Parallel()
	r, _ := atRig(t)
	s, _ := atSection(t, r)
	c := comWant(t, s, "policy_not_default", 2, "slot:/Services/UserService",
		"slot:/Services/AuthenticationService/authenticationSchemes/DigestScheme/globalPasswordConfiguration")
	if note, _ := c["note"].(string); note == "" {
		t.Errorf("policy_not_default has no note: %v", c)
	}
	if fact := comFact(c, "slot:/Services/UserService"); fact != "lockOutEnabled is false, the type default is true" {
		t.Errorf("lock-out fact = %q", fact)
	}
	path := "slot:/Services/AuthenticationService/authenticationSchemes/DigestScheme/globalPasswordConfiguration"
	if fact := comFact(c, path); fact != "passwordStrength.minimumLength is 6, below the type default 10" {
		t.Errorf("strength fact = %q", fact)
	}
	clean, _ := atCleanRig(t)
	s, out := atSection(t, clean)
	comWant(t, s, "policy_not_default", 0)
	if s["state"] != "ok" || s["findings"] != 0.0 || comSummary(out, "audit_trail") != "audit_trail: ok" {
		t.Errorf("a clean station: %v / %q", s, comSummary(out, "audit_trail"))
	}
}

func TestCommissioningAuditTrailGivesNoFindingForACleanStation(t *testing.T) {
	t.Parallel()
	r, _ := atCleanRig(t)
	s, _ := atSection(t, r)
	for _, name := range []string{"audit_service_absent_or_disabled", "security_source_disabled", "trail_at_default_capacity",
		"users_password_never_expires", "users_auto_logoff_off"} {
		comWant(t, s, name, 0)
	}
}

func TestCommissioningAuditTrailFlagsADisabledSecuritySourceAndAnAbsentService(t *testing.T) {
	t.Parallel()
	r, sv := atCleanRig(t)
	routeOrds(sv, atRoutes(atSource(atServicePath, "true", "1:5000", "roll"), atSource(atSecurityPath, "false", "1:5000", "roll"), 3)...)
	s, _ := atSection(t, r)
	comWant(t, s, "security_source_disabled", 1, atSecurityPath)
	comWant(t, s, "audit_service_absent_or_disabled", 0)
	routeOrds(sv, atRoutes("", "", 3)...)
	s, _ = atSection(t, r)
	c := comWant(t, s, "audit_service_absent_or_disabled", 1, "")
	if fact := comFact(c, ""); !strings.Contains(fact, "no AuditHistoryService component answered") || !strings.Contains(fact, "not yet been read on a live station") {
		t.Errorf("fact = %q", fact)
	}
	if why, _ := comCheck(t, s, "security_source_disabled")["not_checked"].(string); !strings.Contains(why, "AuditHistoryService is absent") {
		t.Errorf("security_source_disabled = %v", comCheck(t, s, "security_source_disabled"))
	}
	if why, _ := comCheck(t, s, "trail_at_default_capacity")["not_checked"].(string); !strings.Contains(why, "no audit source is present") {
		t.Errorf("trail_at_default_capacity = %v", comCheck(t, s, "trail_at_default_capacity"))
	}
}

func TestCommissioningAuditTrailGivesTheWindowOfAFullDefaultTrail(t *testing.T) {
	t.Parallel()
	r, sv := atCleanRig(t)
	routeOrds(sv, atRoutes(atSource(atServicePath, "true", "1:500", "roll"), atSource(atSecurityPath, "true", "1:5000", "roll"), 500)...)
	s, out := atSection(t, r)
	c := comWant(t, s, "trail_at_default_capacity", 1, atServicePath)
	fact := comFact(c, atServicePath)
	if !strings.Contains(fact, "500 records and roll") || !strings.Contains(fact, "20d19h") {
		t.Errorf("fact = %q", fact)
	}
	windows := objects(c["windows"])
	if len(windows) != 1 || windows[0]["source"] != "AuditHistoryService" || windows[0]["window"] != "20d19h" {
		t.Errorf("windows = %v", c["windows"])
	}
	if comSummary(out, "audit_trail") != "audit_trail: 1 finding(s)" {
		t.Errorf("summary = %q", comSummary(out, "audit_trail"))
	}
	// a default trail that is not full has no window
	routeOrds(sv, atRoutes(atSource(atServicePath, "true", "1:500", "roll"), atSource(atSecurityPath, "true", "1:5000", "roll"), 3)...)
	s, _ = atSection(t, r)
	if c = comWant(t, s, "trail_at_default_capacity", 1, atServicePath); c["windows"] != nil || strings.Contains(comFact(c, atServicePath), "covers") {
		t.Errorf("a trail that is not full: %v", c)
	}
}

func TestCommissioningAuditTrailNeverReportsAFailedReadAsClean(t *testing.T) {
	t.Parallel()
	r := stationRig(t) // no audit service, no users, no policy services, no routes
	s, out := atSection(t, r)
	if s["state"] != "not_checked" || s["findings"] != nil || !strings.HasPrefix(comSummary(out, "audit_trail"), "audit_trail: not checked: ") {
		t.Fatalf("state %v, findings %v, summary %q", s["state"], s["findings"], comSummary(out, "audit_trail"))
	}
	for name, v := range s["checks"].(map[string]any) {
		if c := v.(map[string]any); c["not_checked"] == nil || c["count"] != nil {
			t.Errorf("%s = %v", name, c)
		}
	}
	if len(s["checks"].(map[string]any)) != 6 {
		t.Errorf("checks = %v", s["checks"])
	}
}

func TestCommissioningAuditTrailKeepsTheChecksOfAReadThatWorked(t *testing.T) {
	t.Parallel()
	r, sv := atRig(t)
	routeOrds(sv) // the audit sources answer 404; the users and the policy are read from the slots
	s, _ := atSection(t, r)
	for _, name := range []string{"audit_service_absent_or_disabled", "security_source_disabled", "trail_at_default_capacity"} {
		if why, _ := comCheck(t, s, name)["not_checked"].(string); !strings.Contains(why, "404") {
			t.Errorf("%s = %v", name, comCheck(t, s, name))
		}
	}
	comWant(t, s, "users_password_never_expires", 1, atUsers+"admin")
	if s["state"] != "findings" || s["findings"] != 2.0 {
		t.Errorf("state %v, findings %v", s["state"], s["findings"])
	}
}

func TestCommissioningAuditTrailNamesWhatNoLiveStationHasRead(t *testing.T) {
	t.Parallel()
	r, _ := atCleanRig(t)
	s, _ := atSection(t, r)
	names, _ := s["unverified"].([]any)
	have := map[string]bool{}
	for _, n := range names {
		have[n.(string)] = true
	}
	for _, want := range []string{"history:AuditHistoryService", "history:SecurityAuditHistorySource", "AuditHistory", "SecurityHistory",
		"authenticator/passwordConfig/expiration", "autoLogoffSettings", "lockOutEnabled", "globalPasswordConfiguration"} {
		if !have[want] {
			t.Errorf("unverified lacks %s: %v", want, names)
		}
	}
	if note, _ := s["unverified_note"].(string); !strings.Contains(note, "no live station") {
		t.Errorf("unverified_note = %q", note)
	}
}
