package blackbox

// n4_users_audit, password aging and sessions (#1193): per user the two non-secret slots of the
// authenticator's passwordConfig (expiration, forceResetAtNextLogin), the autoLogoffSettings and
// allowConcurrentSessions, flagged password_never_expires and auto_logoff_off; every other
// authenticator slot is never requested and never returned.

import (
	"strings"
	"sync"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// Values planted beside the allowed slots that must never be requested or replied.
var upDecoys = []string{"DECOY-LAST-CHANGE", "DECOY-HISTORY-ENTRY", "AUTH-PW-HASH", "DEEP-HASH-VALUE"}

// upUser plants on user the slots a 4.14 station holds: the authenticator (a component) with its
// passwordConfig component (expiration, forceResetAtNextLogin and two slots nobody may read) and
// the autoLogoffSettings struct. expiration "" is the null default (a load omits it).
func upUser(r *Rig, user, expiration string, forceReset bool, logoff []*boxstation.Node, concurrent any) {
	r.Station.Do(func(st *boxstation.Station) {
		u := st.Root().Child("Services").Child("UserService").Child(user)
		auth := u.Child("authenticator")
		if auth == nil {
			auth = st.Component(u, "authenticator", "baja:PasswordAuthenticator", "")
		}
		auth.Children = append(auth.Children, &boxstation.Node{Name: "password", Type: "baja:Password", Value: "AUTH-PW-HASH"})
		cfg := st.Component(auth, "passwordConfig", "baja:UserPasswordConfiguration", "")
		exp := &boxstation.Node{Name: "expiration", Type: "baja:AbsTime", Value: expiration}
		exp.AtDefault = expiration == ""
		cfg.Children = append(cfg.Children, exp,
			&boxstation.Node{Name: "forceResetAtNextLogin", Type: "baja:Boolean", Value: forceReset, AtDefault: !forceReset},
			&boxstation.Node{Name: "lastPasswordChange", Type: "baja:String", Value: "DECOY-LAST-CHANGE"},
			&boxstation.Node{Name: "passwordHistory", Type: "baja:String", Value: "DECOY-HISTORY-ENTRY"})
		u.Children = append(u.Children, &boxstation.Node{Name: "autoLogoffSettings", Type: "baja:AutoLogoffSettings", Children: logoff})
		if concurrent != nil {
			u.Children = append(u.Children, &boxstation.Node{Name: "allowConcurrentSessions", Type: "baja:Boolean", Value: concurrent})
		}
	})
}

// upLoads records the ORD of every loadSlots the station is asked, in order.
func upLoads(r *Rig) func() []string {
	var mu sync.Mutex
	var ords []string
	r.Station.SetHook(func(frame map[string]any) (int, []byte) {
		for _, m := range objects(frame["m"]) {
			if b, _ := m["b"].(map[string]any); b["sck"] == "loadSlots" {
				arg, _ := b["scarg"].(map[string]any)
				mu.Lock()
				ords = append(ords, arg["o"].(string))
				mu.Unlock()
			}
		}
		return 0, nil
	})
	return func() []string { mu.Lock(); defer mu.Unlock(); return append([]string(nil), ords...) }
}

func upLogoff(enabled any, period string) []*boxstation.Node {
	out := []*boxstation.Node{{Name: "autoLogoffEnabled", Type: "baja:Boolean", Value: enabled, AtDefault: enabled == true},
		{Name: "useDefaultAutoLogoffPeriod", Type: "baja:Boolean", Value: true, AtDefault: true}}
	if period != "" {
		out[1].Value, out[1].AtDefault = false, false
		out = append(out, &boxstation.Node{Name: "autoLogoffPeriod", Type: "baja:RelTime", Value: period})
	}
	return out
}

func upRig(t *testing.T) *Rig {
	t.Helper()
	r, _ := uaRig(t, uaLogins())
	upUser(r, "admin", "", true, upLogoff(true, ""), nil)
	upUser(r, "old", "2031-05-06T00:00:00.000-06:00", false, upLogoff(true, ""), false)
	upUser(r, "off", "", false, upLogoff(false, "600000"), nil)
	return r
}

func TestUsersAuditFlagsAPasswordThatNeverExpires(t *testing.T) {
	t.Parallel()
	out := upRig(t).Srv.OK("n4_users_audit", nil)
	if f := uaFlags(t, out, "admin"); f != `["admin","password_never_expires"]` {
		t.Errorf("admin flags = %s", f)
	}
	admin := jsonOf(t, uaUser(t, out, "admin")["password_aging"])
	if admin != `{"expiration":null,"force_reset_at_next_login":true,"never_expires":true}` {
		t.Errorf("admin password_aging = %s", admin)
	}
	old := uaUser(t, out, "old")
	if f := uaFlags(t, out, "old"); f != `["expired"]` {
		t.Errorf("old flags = %s (a password with a date is not flagged)", f)
	}
	if got := jsonOf(t, old["password_aging"]); got != `{"expiration":"2031-05-06T00:00:00.000-06:00","force_reset_at_next_login":false,"never_expires":false}` {
		t.Errorf("old password_aging = %s", got)
	}
}

func TestUsersAuditFlagsAUserWhoseAutoLogoffIsOff(t *testing.T) {
	t.Parallel()
	out := upRig(t).Srv.OK("n4_users_audit", nil)
	if f := uaFlags(t, out, "off"); f != `["disabled","password_never_expires","auto_logoff_off"]` {
		t.Errorf("off flags = %s", f)
	}
	if got := jsonOf(t, uaUser(t, out, "off")["sessions"]); got != `{"allow_concurrent_sessions":true,"auto_logoff_enabled":false,`+
		`"auto_logoff_period_ms":600000,"use_default_auto_logoff_period":false}` {
		t.Errorf("off sessions = %s", got)
	}
	if got := jsonOf(t, uaUser(t, out, "old")["sessions"]); got != `{"allow_concurrent_sessions":false,"auto_logoff_enabled":true,`+
		`"auto_logoff_period_ms":900000,"use_default_auto_logoff_period":true}` {
		t.Errorf("old sessions = %s (an omitted slot is its type default)", got)
	}
	if c := jsonOf(t, out["counts"]); !strings.Contains(c, `"auto_logoff_off":1`) || !strings.Contains(c, `"password_never_expires":2`) {
		t.Errorf("counts = %s", c)
	}
}

func TestUsersAuditRequestsAndRepliesOnlyTheNamedAuthenticatorSlots(t *testing.T) {
	t.Parallel()
	r := upRig(t)
	loads := upLoads(r)
	out := r.Srv.OK("n4_users_audit", nil)
	raw := jsonOf(t, out)
	for _, decoy := range append(upDecoys, uaSecrets[:4]...) {
		if strings.Contains(raw, decoy) {
			t.Errorf("the reply holds %q: %s", decoy, raw)
		}
	}
	seen := map[string]bool{}
	for _, ord := range loads() {
		if _, tail, ok := strings.Cut(ord, "/authenticator"); ok {
			seen[tail] = true
		}
	}
	if len(seen) != 1 || !seen["/passwordConfig/expiration"] {
		t.Errorf("authenticator ORDs requested = %v, want only the passwordConfig slots named in the issue", seen)
	}
	masked := jsonOf(t, out["masked_slots"])
	for _, name := range []string{"authenticator", "password", "permissions"} {
		if !strings.Contains(masked, `"`+name+`"`) {
			t.Errorf("masked_slots %s lacks %s", masked, name)
		}
	}
	if strings.Contains(masked, "autoLogoffSettings") || strings.Contains(masked, "allowConcurrentSessions") {
		t.Errorf("masked_slots %s names slots the audit now reads", masked)
	}
}

func TestUsersAuditLeavesAgingNullWhenTheAuthenticatorHasNoPasswordConfig(t *testing.T) {
	t.Parallel()
	out := upRig(t).Srv.OK("n4_users_audit", nil)
	idle := uaUser(t, out, "idle")
	if idle["password_aging"] != nil || idle["sessions"] != nil || strings.Contains(uaFlags(t, out, "idle"), "never_expires") ||
		strings.Contains(uaFlags(t, out, "idle"), "auto_logoff") {
		t.Errorf("idle = %s", jsonOf(t, idle))
	}
	if notes := jsonOf(t, out["notes"]); !strings.Contains(notes, "password aging unavailable") ||
		!strings.Contains(notes, "idle") {
		t.Errorf("notes = %s", notes)
	}
}

func TestUsersAuditStaysReadOnly(t *testing.T) {
	t.Parallel()
	r := upRig(t)
	out := r.Srv.OK("n4_users_audit", nil)
	if _, ok := out["confirmation_token"]; ok || len(r.Lines("journal.jsonl")) != 0 {
		t.Errorf("a read left a token or a journal line: %s", jsonOf(t, out))
	}
}

// A passwordConfig that is not a component is answered with the user, whose own expiration (the
// account's) must never be read as the password's.
func TestUsersAuditNeverReadsTheAccountExpirationAsThePasswordOne(t *testing.T) {
	t.Parallel()
	r := upRig(t)
	r.Station.Do(func(st *boxstation.Station) {
		u := st.Root().Child("Services").Child("UserService").Child("old")
		cfg := u.Child("authenticator").Child("passwordConfig")
		cfg.Handle = ""
	})
	out := r.Srv.OK("n4_users_audit", nil)
	old := uaUser(t, out, "old")
	if old["password_aging"] != nil || strings.Contains(uaFlags(t, out, "old"), "password_never_expires") {
		t.Errorf("old = %s", jsonOf(t, old))
	}
	if notes := jsonOf(t, out["notes"]); !strings.Contains(notes, "password aging unavailable") || !strings.Contains(notes, "old") {
		t.Errorf("notes = %s", notes)
	}
}
