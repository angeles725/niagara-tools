package blackbox

// n4_histories_audit when the station starts to refuse the login in the middle of the call
// (#1780): every request sent with a rejected password counts toward the station lock-out
// (5 failures in 30 s), so only those already in flight may arrive, and the call fails.

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// auditWorkers is how many history reads the audit runs at once: the most that can be in flight.
const auditWorkers = 4

// authAuditRig is a connected rig with 60 recording histories capped at 1000 records, so the
// audit reads a count of each (and with flat its window too). The station's password changes as
// the first ORD holding changeAt is served.
func authAuditRig(t *testing.T, changeAt string, extra ...boxstation.OrdRoute) (*Rig, *boxstation.Servlets) {
	t.Helper()
	var points, exts []string
	for i := 1; i <= 60; i++ {
		p := fmt.Sprintf("slot:/Unit/H%02d", i)
		points = append(points, p)
		exts = append(exts, fmt.Sprintf("%s/hist,history:NumericIntervalHistoryExt,true,/FakeStation/H%02d,"+
			"1:1000,roll,false:300000,%s,%%parent.name%%", p, i, haAgo(time.Minute)))
	}
	r, sv := servletRig(t, nil)
	routeOrds(sv, append(extra,
		boxstation.OrdRoute{Needle: "control:ControlPoint", Body: []byte("Slot Path\n" + strings.Join(points, "\n") + "\n")},
		boxstation.OrdRoute{Needle: "history:HistoryExt", Body: []byte("Slot Path,Type,Enabled,Id,Encode To String," +
			"Encode To String,Encode To String,Encode To String,Encode To String\n" + strings.Join(exts, "\n") + "\n")},
		boxstation.OrdRoute{Needle: "?start=", Body: []byte("min(value),max(value)\n0.0,0.0\n")},
		boxstation.OrdRoute{Needle: "bql:select count(*)", Body: []byte("count(toString)\n600\n")})...)
	var once sync.Once
	sv.Do(func(sv *boxstation.Servlets) {
		sv.OnOrd = func(ord string) {
			if changeAt != "" && strings.Contains(ord, changeAt) {
				once.Do(func() { sv.SetPassword("changed-at-the-station") })
			}
		}
	})
	return r, sv
}

func rejectedLogins(sv *boxstation.Servlets) (n int) {
	sv.Do(func(sv *boxstation.Servlets) { n = sv.Rejected })
	return n
}

func TestARejectedLoginStopsTheHistoriesAudit(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, changeAt string
		args           Args
	}{
		{"flat reads", "?start=", Args{"flat": true}},
		{"record counts", "bql:select count(*)", Args{}},
		{"first table read", "control:ControlPoint", Args{"flat": true}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, sv := authAuditRig(t, c.changeAt)
			res := r.Srv.Call("n4_histories_audit", c.args)
			if n := rejectedLogins(sv); n < 1 || n > auditWorkers {
				t.Errorf("%d rejected logins reached the station, want 1 to %d (those in flight)", n, auditWorkers)
			}
			if !res.IsError || !strings.Contains(res.Text, "HTTP 401 from station") {
				t.Fatalf("want the call to fail naming the rejected login, got isError %v: %.300s", res.IsError, res.Text)
			}
			// the pause that already exists refuses the next call, and nothing more is sent
			before := rejectedLogins(sv)
			if text := r.Srv.Err("n4_histories_audit", c.args); !strings.Contains(text, "paused after an authentication failure") {
				t.Errorf("next call = %s", text)
			}
			if after := rejectedLogins(sv); after != before {
				t.Errorf("a paused call sent %d requests", after-before)
			}
		})
	}
}

// The reads of the audit that are not in the table above: each one rejected alone fails the call.
func TestARejectedLoginAtEveryOtherReadFailsTheHistoriesAudit(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, changeAt string
		args           Args
		reject         func(r *Rig, sv *boxstation.Servlets)
	}{
		{name: "flat status select", changeAt: "status.bits, facets", args: Args{"flat": true, "flat_down": true}},
		{name: "SystemService load", args: Args{}, reject: func(r *Rig, _ *boxstation.Servlets) {
			r.Station.SetHook(func(frame map[string]any) (int, []byte) {
				if strings.Contains(jsonText(frame), "SystemService") {
					return 401, nil
				}
				return 0, nil
			})
		}},
		{name: "spy page", args: Args{}, reject: func(_ *Rig, sv *boxstation.Servlets) {
			sv.Do(func(sv *boxstation.Servlets) { sv.SpyPages["localHistory"] = boxstation.SpyPage{Status: 401} })
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, sv := authAuditRig(t, c.changeAt)
			if c.reject != nil {
				c.reject(r, sv)
			}
			res := r.Srv.Call("n4_histories_audit", c.args)
			if !res.IsError || !strings.Contains(res.Text, "401") {
				t.Fatalf("want the call to fail naming the rejected login, got isError %v: %.600s", res.IsError, res.Text)
			}
			before := rejectedLogins(sv)
			if text := r.Srv.Err("n4_histories_audit", c.args); !strings.Contains(text, "paused after an authentication failure") {
				t.Errorf("next call = %s", text)
			}
			if after := rejectedLogins(sv); after != before {
				t.Errorf("a paused call sent %d requests", after-before)
			}
		})
	}
}

func TestA403OnOneHistoryDoesNotStopTheAudit(t *testing.T) {
	t.Parallel()
	r, sv := authAuditRig(t, "", boxstation.OrdRoute{Needle: "H07|bql:select count(*)", Status: 403})
	out := r.Srv.OK("n4_histories_audit", Args{})
	if out["count_reads"] != 60.0 || !strings.Contains(fmt.Sprint(out["notes"]), "1 record count read(s) failed") {
		t.Errorf("count_reads %v notes %v", out["count_reads"], out["notes"])
	}
	if n := len(ordRequests(sv)); n < 62 {
		t.Errorf("%d reads reached the station, want every history read", n)
	}
}
