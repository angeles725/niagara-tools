package writeops_test

// n4_alarm_ext_enable through the write engine [ev: retro lab-415-alarms-and-kit-module Δ8]: the
// AlarmService action it sends, its baja:Vector argument, the read-back of each alarmEnable and
// its refusals.

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// vector is the repr of the baja:Vector of ords o0, o1, ... (BAlarmExtManager.java:251-255).
func vector(h, action string, ords ...string) string {
	slots := make([]string, len(ords))
	for i, o := range ords {
		slots[i] = "{'nm': 'p', 'n': 'o" + string(rune('0'+i)) + "', 't': 'baja:Ord', 'v': '" + o + "'}"
	}
	return "{'h': '" + h + "', 'a': '" + action + "', 'b': {'nm': 'p', 't': 'baja:Vector', 's': [" + strings.Join(slots, ", ") + "]}}"
}

// extRig is a write server on st with a fake clock, so a poll that never succeeds is instant.
func extRig(t *testing.T, st interface {
	Close()
}, version string) *opsRig {
	t.Helper()
	r := newOpsRig(t, st, version, "station:|slot:/Drivers")
	clock := 0.0
	r.state.Monotonic = func() float64 { return clock }
	r.state.Sleep = func(s float64) { clock += s }
	return r
}

func TestAlarmExtEnablePlansTheServiceActionWithItsInverseAndLeavesOutWhatIsAlreadySet(t *testing.T) {
	st := newExtStation()
	text, isErr, dry := extRig(t, st, tierA).call(t, "n4_alarm_ext_enable", "ords", []any{extA, extB, extC}, "enabled", false)
	if isErr {
		t.Fatal(text)
	}
	p := get(dry, "plan").(*pyjson.Object)
	if got, want := pyjson.Repr(get(p, "ops")), "[{'ssc': 'invokeAction', 'arg': "+vector("svc", "disableToOffnormal", extA)+"}]"; got != want {
		t.Errorf("ops %s", got)
	}
	if got, want := pyjson.Repr(get(p, "inverse")), "[{'ssc': 'invokeAction', 'arg': "+vector("svc", "enableToOffnormal", extA)+"}]"; got != want {
		t.Errorf("inverse %s", got)
	}
	// extB (0xe) and extC (0x4) already have the bit off: they are named, not sent.
	if notes := pyjson.Repr(get(p, "notes")); !strings.Contains(notes, extB+", "+extC) || !strings.Contains(notes, "enabled=true") ||
		!strings.Contains(notes, "returns an extension that is in offnormal to normal") {
		t.Errorf("notes %s", notes)
	}
	if len(st.calls) != 0 {
		t.Errorf("a dry run sent %q", st.calls)
	}
}

func TestAlarmExtEnableSendsTheActionAndPollsEachAlarmEnable(t *testing.T) {
	st := newExtStation()
	st.lag = 3 // the job answers after the call: the first reads still see the old masks
	_, out := extRig(t, st, tierA).both(t, "n4_alarm_ext_enable", "ords", []any{extB, extC}, "enabled", true)
	if got, want := strings.Join(st.calls, "\n"), "invokeAction "+vector("svc", "enableToOffnormal", extB, extC); got != want {
		t.Errorf("calls %q", got)
	}
	want := "{'extensions': [{'ord': '" + extB + "', 'alarm_enable': 'f', 'to_offnormal': True}, " +
		"{'ord': '" + extC + "', 'alarm_enable': '5', 'to_offnormal': True}], 'not_as_requested': []}"
	if get(out, "verdict") != "verified" || pyjson.Repr(get(out, "observed")) != want {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
	if got := pyjson.Repr(get(out, "requested")); got != "{'action': 'enableToOffnormal', 'ords': ['"+extB+"', '"+extC+"'], 'to_offnormal': True}" {
		t.Errorf("requested %s", got)
	}
	if got := pyjson.Repr(get(out, "inverse")); got != "[{'ssc': 'invokeAction', 'arg': "+vector("svc", "disableToOffnormal", extB, extC)+"}]" {
		t.Errorf("inverse %s", got)
	}
	// The inverse is the opposite call: sending it puts every mask back but the bits the job left.
	r := extRig(t, st, tierA)
	_, back := r.both(t, "n4_alarm_ext_enable", "ords", []any{extB, extC}, "enabled", false)
	if st.bits[extB] != 0xe || st.bits[extC] != 0x4 || get(back, "verdict") != "verified" {
		t.Errorf("masks after the opposite call: %x %x, %s", st.bits[extB], st.bits[extC], pyjson.Repr(get(back, "verdict")))
	}
}

func TestAlarmExtEnableIsAMismatchWhenAnExtensionKeepsItsBit(t *testing.T) {
	st := newExtStation()
	st.noApply = true
	_, out := extRig(t, st, tierA).both(t, "n4_alarm_ext_enable", "ords", []any{extA}, "enabled", false)
	obs := get(out, "observed").(*pyjson.Object)
	if get(out, "verdict") != "mismatch" || pyjson.Repr(get(obs, "not_as_requested")) != "['"+extA+"']" {
		t.Errorf("reply %s", pyjson.Repr(out))
	}
}

func TestAlarmExtEnableWithNothingToChangeIsADryRunWithNoToken(t *testing.T) {
	st := newExtStation()
	_, isErr, out := extRig(t, st, tierA).call(t, "n4_alarm_ext_enable", "ords", []any{extA}, "enabled", true)
	if _, hasToken := out.Get("confirmation_token"); isErr || hasToken || len(st.calls) != 0 ||
		!strings.Contains(pyjson.Repr(get(out, "note")), "already has toOffnormal enabled") {
		t.Errorf("reply %s (calls %q)", pyjson.Repr(out), st.calls)
	}
}

func TestAlarmExtEnableRefusesBeforeAnyCall(t *testing.T) {
	many := make([]any, 51)
	for i := range many {
		many[i] = extA
	}
	st := newExtStation()
	st.types[extC] = "control:NumericPoint"
	for _, c := range []struct {
		args []any
		want string
	}{
		{[]any{"ords", []any{}, "enabled", true}, "ords must list 1 to 50 alarm extension ORDs"},
		{[]any{"ords", many, "enabled", true}, "ords must list 1 to 50 alarm extension ORDs"},
		{[]any{"ords", []any{extA, extA}, "enabled", true}, "each once"},
		{[]any{"ords", []any{extA, extOut}, "enabled", false}, "scope"},
		{[]any{"ords", []any{"station:|slot:/Drivers/Missing/AlarmExt"}, "enabled", false}, "no such component"},
		{[]any{"ords", []any{extA, extC}, "enabled", false}, "not an alarm extension (control:NumericPoint): " + extC},
	} {
		text, isErr, _ := extRig(t, extTyped{st}, tierA).call(t, "n4_alarm_ext_enable", c.args...)
		if !isErr || !strings.Contains(text, c.want) || len(st.calls) != 0 {
			t.Errorf("%v: %v %s (calls %q)", c.args, isErr, text, st.calls)
		}
	}
}

// A 4.15 station is tier B: the dry run still plans, the execution is refused before any call.
func TestAlarmExtEnableIsGatedByTheVersionTier(t *testing.T) {
	st := newExtStation()
	r := extRig(t, st, "4.15.3.28")
	_, isErr, dry := r.call(t, "n4_alarm_ext_enable", "ords", []any{extA}, "enabled", false)
	text, isErr2, _ := r.call(t, "n4_alarm_ext_enable", "ords", []any{extA}, "enabled", false, "dry_run", false, "confirmation_token", get(dry, "confirmation_token"))
	if isErr || !isErr2 || !strings.Contains(text, "version tier refuses writes") || len(st.calls) != 0 {
		t.Errorf("execute: %v %s (calls %q)", isErr2, text, st.calls)
	}
}
