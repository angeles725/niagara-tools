package blackbox

// Fixtures of the audit_trail section of n4_commissioning_report (#1198): the two audit sources and
// their histories, the five users of uaRig with their password aging and auto logoff, and the
// UserService and authentication scheme policy.

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	atServicePath  = "slot:/Services/AuditHistoryService"
	atSecurityPath = "slot:/Services/AuditHistoryService/SecurityAuditHistorySource"
	atUsers        = "slot:/Services/UserService/"
)

// atSource is the config row of one audit source: path, enabled, capacity, full policy and last record.
func atSource(path, enabled, capacity, policy string) string {
	return path + "," + enabled + "," + capacity + "," + policy + ",2026-11-12T08:00:00.000-06:00\n"
}

// atRecords is n audit records an hour apart ending at 2026-11-12T08:00-06:00, newest first, as the
// five columns of the AuditHistory read.
func atRecords(n int) string {
	var b strings.Builder
	zone := time.FixedZone("", -6*3600)
	for i := 0; i < n; i++ {
		at := time.Date(2026, 11, 12, 8, 0, 0, 0, zone).Add(-time.Duration(i) * time.Hour)
		fmt.Fprintf(&b, "%s,Changed,admin,x,slot:/A\n", at.Format("2006-01-02T15:04:05.000-07:00"))
	}
	return b.String()
}

// atRoutes answers the two source reads, the count and the records of both audit histories, and the
// login read of n4_users_audit (the first route: its text also names SecurityHistory).
func atRoutes(service, security string, auditRecords int) []boxstation.OrdRoute {
	head := "Slot Path,Enabled,Capacity,Full Policy,Last\n"
	return []boxstation.OrdRoute{
		{Needle: "operation = 'Login'", Body: []byte(uaLogins())},
		{Needle: "from history:AuditHistoryService", Body: []byte(head + service)},
		{Needle: "from history:SecurityAuditHistorySource", Body: []byte(head + security)},
		{Needle: "AuditHistory|bql:select count(*)", Body: []byte(fmt.Sprintf("count(toString)\n%d\n", auditRecords))},
		{Needle: "SecurityHistory|bql:select count(*)", Body: []byte("count(toString)\n2\n")},
		{Needle: "AuditHistory|bql:select timestamp", Body: []byte("Timestamp,Operation,User,Slot,Target\n" + atRecords(auditRecords))},
		{Needle: "SecurityHistory|bql:select timestamp", Body: []byte("Timestamp,Operation,User\n2026-11-12T08:00:00.000-06:00,Login,admin\n")},
	}
}

// atSetUsers gives each of the five users of uaRig an expiration (never: "") and an auto logoff.
func atSetUsers(r *Rig, neverExpires, logoffOff string) {
	for _, name := range []string{"admin", "off", "old", "idle", "ghost"} {
		expiration := "2031-05-06T00:00:00.000-06:00"
		if name == neverExpires {
			expiration = ""
		}
		upUser(r, name, expiration, false, upLogoff(name != logoffOff, ""), nil)
	}
}

// atPolicy sets the UserService lock-out and one authentication scheme whose minimumLength is minLength
// ("" keeps the type default 10).
func atPolicy(r *Rig, lockOut bool, minLength string) {
	r.Station.Do(func(st *boxstation.Station) {
		services := st.Root().Child("Services")
		if !lockOut {
			users := services.Child("UserService")
			users.Children = append(users.Children, &boxstation.Node{Name: "lockOutEnabled", Type: "baja:Boolean", Value: false})
		}
		auth := st.Component(services, "AuthenticationService", "baja:AuthenticationService", "")
		schemes := st.Component(auth, "authenticationSchemes", "baja:Folder", "")
		digest := st.Component(schemes, "DigestScheme", "authn:DigestScheme", "")
		cfg := st.Component(digest, "globalPasswordConfiguration", "authn:GlobalPasswordConfiguration", "")
		if minLength != "" {
			cfg.Children = append(cfg.Children, &boxstation.Node{Name: "passwordStrength", Type: "baja:PasswordStrength",
				Children: []*boxstation.Node{{Name: "minimumLength", Type: "baja:Integer", Value: minLength}}})
		}
	})
}

// atRig is a station whose audit service is disabled, whose admin never expires and whose old user has
// auto logoff off, with a lock-out switched off and a lowered minimum length.
func atRig(t *testing.T) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := uaRig(t, "")
	atSetUsers(r, "admin", "old")
	atPolicy(r, false, "6")
	routeOrds(sv, atRoutes(atSource(atServicePath, "false", "1:5000", "roll"), atSource(atSecurityPath, "true", "1:5000", "roll"), 3)...)
	return r, sv
}

// atCleanRig is a station with nothing to find.
func atCleanRig(t *testing.T) (*Rig, *boxstation.Servlets) {
	t.Helper()
	r, sv := uaRig(t, "")
	atSetUsers(r, "", "")
	atPolicy(r, true, "")
	routeOrds(sv, atRoutes(atSource(atServicePath, "true", "1:5000", "roll"), atSource(atSecurityPath, "true", "1:5000", "roll"), 3)...)
	return r, sv
}

// atSection is the audit_trail section of a report over the whole station.
func atSection(t *testing.T, r *Rig) (map[string]any, map[string]any) {
	t.Helper()
	out := r.Srv.OK("n4_commissioning_report", Args{"sections": []any{"audit_trail"}})
	return shxSection(t, out, "audit_trail"), out
}
