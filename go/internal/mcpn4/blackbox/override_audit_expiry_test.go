package blackbox

// n4_override_audit expiry_state (#1286): each override's expiry read against the station's own
// clock and the point's maxOverrideDuration.

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const oaNow = "2026-11-20T10:00:00.000-06:00"

// oaExpiryRig is the audit rig whose station says it is oaNow and whose writables Fan, Pump, Valve
// and Lamp hold the overrides: expires gives each one's overrideExpiration (the encoded time) by
// name, facets its facets; a name left out is a permanent override.
func oaExpiryRig(t *testing.T, expires, facets map[string]string) *Rig {
	t.Helper()
	return oaExpiryRigAt(t, oaNow, expires, facets)
}

// oaExpiryRigAt is oaExpiryRig for a station whose systemTime reads clock.
func oaExpiryRigAt(t *testing.T, clock string, expires, facets map[string]string) *Rig {
	t.Helper()
	numeric := oaHeader
	for _, name := range []string{"Fan", "Pump", "Valve"} {
		text := "null" // the BQL column shows the expiry as the station prints it; the slot load holds the encoded time
		if expires[name] != "" {
			text = "24-Nov-26 6:00 PM CST"
		}
		numeric += "slot:/Folder/" + name + ",1.0 {ok} @ 8," + text + "\n"
	}
	r, _, _ := oaRig(t, numeric, oaNoRows)
	shxSystemService(r.Station, map[string][2]string{"systemTime": {"baja:AbsTime", clock}})
	for _, name := range []string{"Fan", "Pump", "Valve"} {
		var h string
		r.Station.Do(func(st *boxstation.Station) { h = st.ByHandle("3").Child(name).Handle })
		if f := facets[name]; f != "" {
			r.addProp(h, "facets", "baja:Facets", f, "")
		}
		if e := expires[name]; e != "" {
			r.addProp(h, "overrideExpiration", "baja:AbsTime", e, "")
		}
	}
	return r
}

func oaAt(d time.Duration) string {
	now, _ := time.Parse(time.RFC3339Nano, oaNow)
	return now.Add(d).Format("2006-01-02T15:04:05.000-07:00")
}

func oaState(t *testing.T, r *Rig, name string, args Args) map[string]any {
	t.Helper()
	return oaEntry(t, r.Srv.OK("n4_override_audit", args), name)
}

func TestOverrideAuditExpiryStateNamesPastBeyondMaxOkAndNone(t *testing.T) {
	t.Parallel()
	const day = 24 * time.Hour
	r := oaExpiryRig(t,
		map[string]string{"Fan": oaAt(-3 * day), "Pump": oaAt(50 * 365 * day), "Valve": oaAt(20 * time.Minute)},
		map[string]string{"Valve": "maxOverrideDuration=r:3600000", "Pump": "maxOverrideDuration=r:3600000", "Fan": "maxOverrideDuration=r:3600000"})
	out := r.Srv.OK("n4_override_audit", Args{"levels": []any{8}})
	for name, want := range map[string]string{"Fan": "past", "Pump": "beyond_max", "Valve": "ok"} {
		if got := oaEntry(t, out, name)["expiry_state"]; got != want {
			t.Errorf("%s: expiry_state = %v, want %s", name, got, want)
		}
	}
	if lamp := oaState(t, oaExpiryRig(t, nil, nil), "Fan", Args{}); lamp["expiry_state"] != "none" || lamp["permanent"] != true {
		t.Errorf("a permanent override = %v", lamp)
	}
	if got := fmt.Sprint(Dig(out, "counts", "expiry_states")); got != "map[beyond_max:1 none:0 ok:1 past:1 unread:0]" {
		t.Errorf("counts.expiry_states = %s", got)
	}
	if note, _ := out["expiry_note"].(string); !strings.Contains(note, "wrong date") || !strings.Contains(note, "clock step") {
		t.Errorf("expiry_note = %v", out["expiry_note"])
	}
}

func TestOverrideAuditPastMarginMovesTheBoundary(t *testing.T) {
	t.Parallel()
	r := oaExpiryRig(t, map[string]string{"Fan": oaAt(-30 * time.Minute)}, nil)
	for margin, want := range map[string]string{"": "past", "5m": "past", "1h": "ok", "1d": "ok"} {
		args := Args{}
		if margin != "" {
			args["past_margin"] = margin
		}
		if got := oaState(t, r, "Fan", args)["expiry_state"]; got != want {
			t.Errorf("past_margin %q: %v, want %s", margin, got, want)
		}
	}
	if text := r.Srv.Err("n4_override_audit", Args{"past_margin": "soon"}); !strings.Contains(text, "past_margin") {
		t.Errorf("refusal = %s", text)
	}
}

func TestOverrideAuditWithNoMaximumUsesTheThreeSixtySixDayFigureAndSaysSo(t *testing.T) {
	t.Parallel()
	const day = 24 * time.Hour
	r := oaExpiryRig(t, map[string]string{"Fan": oaAt(365 * day), "Pump": oaAt(400 * day), "Valve": oaAt(time.Hour)},
		map[string]string{"Valve": "maxOverrideDuration=r:0"})
	for name, want := range map[string]string{"Fan": "ok", "Pump": "beyond_max", "Valve": "ok"} {
		e := oaState(t, r, name, Args{})
		src, _ := e["expiry_limit_source"].(string)
		if e["expiry_state"] != want || e["expiry_limit_ms"] != float64(366*day/time.Millisecond) || !strings.Contains(src, "366 days") ||
			!strings.Contains(src, "not the platform's") {
			t.Errorf("%s = %v", name, e)
		}
	}
}

func TestOverrideAuditExpiryUsesThePointsMaximumWhenSet(t *testing.T) {
	t.Parallel()
	r := oaExpiryRig(t, map[string]string{"Fan": oaAt(2 * time.Hour)}, map[string]string{"Fan": "maxOverrideDuration=r:3600000"})
	e := oaState(t, r, "Fan", Args{})
	if e["expiry_state"] != "beyond_max" || e["expiry_limit_ms"] != 3600000.0 || e["expiry_limit_source"] != "the point's maxOverrideDuration facet" {
		t.Errorf("Fan = %v", e)
	}
}

// A clock that cannot be read is never guessed: the state is null and the count says unread.
func TestOverrideAuditExpiryStateIsNullWhenTheStationClockCannotBeRead(t *testing.T) {
	t.Parallel()
	r := oaExpiryRigAt(t, "not a time", map[string]string{"Fan": oaAt(time.Hour)}, nil)
	out := r.Srv.OK("n4_override_audit", Args{"levels": []any{8}})
	e := oaEntry(t, out, "Fan")
	if st, ok := e["expiry_state"]; !ok || st != nil || !strings.Contains(fmt.Sprint(e["expiry_note"]), "systemTime") ||
		Dig(out, "counts", "expiry_states", "unread") != 1.0 {
		t.Errorf("Fan = %v, counts %v", e, out["counts"])
	}
}
