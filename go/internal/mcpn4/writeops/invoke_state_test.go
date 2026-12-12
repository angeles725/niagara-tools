package writeops_test

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

// The encodings below are read from control-rt 4.15 (BNumericWritable.java:58, :80-84, :341-351;
// BBooleanWritable.java:62, :87-89, :385-395; util/BNumericOverride.java:23, :26; module.xml:31).

func statePlan(t *testing.T, typ string, kv ...any) (string, string, error) {
	t.Helper()
	c := &loads{nodes: withStation(obj(boolWritable, obj("", obj("h", "5", "t", typ))))}
	args := obj("ord", boolWritable)
	for i := 0; i < len(kv); i += 2 {
		args.Set(kv[i].(string), kv[i+1])
	}
	p, err := writeops.InvokeAction.Plan(c, args)
	if err != nil {
		return "", "", err
	}
	return js(t, p.Ops) + " " + js(t, p.Inverse), js(t, p.Notes), nil
}

func opWith(action, b string) string {
	if b != "" {
		b = `, "b": ` + b
	}
	return `[{"ssc": "invokeAction", "arg": {"h": "5", "a": "` + action + `"` + b + `}}] []`
}

func numOverride(ms, value string) string {
	return `{"nm": "p", "t": "control:NumericOverride", "s": [{"nm": "p", "n": "duration", "t": "baja:RelTime", "v": "` + ms +
		`"}, {"nm": "p", "n": "value", "t": "baja:Double", "v": "` + value + `"}]}`
}

func TestNumericOverrideSendsANumericOverrideOfDurationAndValue(t *testing.T) {
	got, notes, err := statePlan(t, "control:NumericWritable", "action", "override", "arg", pyjson.FloatNumber(21.5))
	if err != nil {
		t.Fatal(err)
	}
	if want := opWith("override", numOverride("0", "21.5")); got != want {
		t.Errorf("ops:\n got  %s\n want %s", got, want)
	}
	if !strings.Contains(notes, "no inverse: override") || !strings.Contains(notes, "no expiry") {
		t.Errorf("notes = %s", notes)
	}
	got, notes, err = statePlan(t, "control:NumericWritable", "action", "override", "arg", pyjson.FloatNumber(3.0), "arg_type", "baja:Double",
		"duration_ms", pyjson.IntLiteral("60000"))
	if want := opWith("override", numOverride("60000", "3.0")); err != nil || got != want {
		t.Errorf("with duration:\n got  %s (%v)\n want %s", got, err, want)
	}
	if strings.Contains(notes, "no expiry") || !strings.Contains(notes, "lasts 60000 ms") {
		t.Errorf("notes = %s", notes)
	}
}

func TestEmergencyActionsSendTheirArgumentOrNone(t *testing.T) {
	for _, tc := range []struct{ typ, action, b string }{
		{"control:NumericWritable", "emergencyOverride", `{"nm": "p", "t": "baja:Double", "v": "-4.25"}`},
		{"control:BooleanWritable", "emergencyActive", ""},
		{"control:BooleanWritable", "emergencyInactive", ""},
		{"control:BooleanWritable", "emergencyAuto", ""},
		{"control:NumericWritable", "emergencyAuto", ""},
		{"control:EnumWritable", "emergencyAuto", ""},
		{"control:StringWritable", "emergencyAuto", ""},
	} {
		kv := []any{"action", tc.action}
		if tc.action == "emergencyOverride" {
			kv = append(kv, "arg", pyjson.FloatNumber(-4.25))
		}
		got, notes, err := statePlan(t, tc.typ, kv...)
		if want := opWith(tc.action, tc.b); err != nil || got != want {
			t.Errorf("%s on %s:\n got  %s (%v)\n want %s", tc.action, tc.typ, got, err, want)
		}
		if !strings.Contains(notes, "no inverse: "+tc.action) || !strings.Contains(notes, "emergencyAuto") {
			t.Errorf("%s notes = %s", tc.action, notes)
		}
	}
}

// active and inactive take a duration_ms, in the control:Override duration.
func TestActiveTakesADurationInTheOverride(t *testing.T) {
	got, notes, err := statePlan(t, "control:BooleanWritable", "action", "active", "duration_ms", pyjson.IntLiteral("5000"))
	want := opWith("active", `{"nm": "p", "t": "control:Override", "s": [{"nm": "p", "n": "duration", "t": "baja:RelTime", "v": "5000"}]}`)
	if err != nil || got != want {
		t.Errorf("got %s (%v), want %s", got, err, want)
	}
	if strings.Contains(notes, "no expiry") || !strings.Contains(notes, "lasts 5000 ms") {
		t.Errorf("notes = %s", notes)
	}
}

func TestStateActionsRefuseTheWrongTypeAndBadArguments(t *testing.T) {
	const at = " at " + boolWritable
	for name, tc := range map[string]struct {
		typ  string
		kv   []any
		want string
	}{
		"override on a boolean":       {"control:BooleanWritable", []any{"action", "override", "arg", pyjson.FloatNumber(1.0)}, "action 'override' needs a control:NumericWritable (got 'control:BooleanWritable'" + at + ")"},
		"emergencyOverride boolean":   {"control:BooleanWritable", []any{"action", "emergencyOverride", "arg", pyjson.FloatNumber(1.0)}, "action 'emergencyOverride' needs a control:NumericWritable (got 'control:BooleanWritable'" + at + ")"},
		"emergencyActive on numeric":  {"control:NumericWritable", []any{"action", "emergencyActive"}, "action 'emergencyActive' needs a control:BooleanWritable (got 'control:NumericWritable'" + at + ")"},
		"emergencyInactive on string": {"control:StringWritable", []any{"action", "emergencyInactive"}, "action 'emergencyInactive' needs a control:BooleanWritable (got 'control:StringWritable'" + at + ")"},
		"emergencyAuto on a const":    {"kitControl:NumericConst", []any{"action", "emergencyAuto"}, "action 'emergencyAuto' needs a control writable (control:BooleanWritable, control:NumericWritable, control:EnumWritable or control:StringWritable) (got 'kitControl:NumericConst'" + at + ")"},
		"override on an enum":         {"control:EnumWritable", []any{"action", "override", "arg", pyjson.FloatNumber(1.0)}, "action 'override' on a control:EnumWritable is refused: it takes a BEnumOverride (BDynamicEnum value) whose BOX encoding is not proven; only control:NumericWritable takes override and emergencyOverride here (got 'control:EnumWritable'" + at + ")"},
		"emergencyOverride a string":  {"control:StringWritable", []any{"action", "emergencyOverride", "arg", pyjson.FloatNumber(1.0)}, "action 'emergencyOverride' on a control:StringWritable is refused: it takes a BStringOverride whose BOX encoding is not proven; only control:NumericWritable takes override and emergencyOverride here (got 'control:StringWritable'" + at + ")"},
		"override without arg":        {"control:NumericWritable", []any{"action", "override"}, "action 'override' needs arg: the value to hold, a number"},
		"override text arg":           {"control:NumericWritable", []any{"action", "override", "arg", "7"}, "value must be a finite number for baja:Double"},
		"override bad arg_type":       {"control:NumericWritable", []any{"action", "override", "arg", pyjson.FloatNumber(7.0), "arg_type", "baja:Boolean"}, "action 'override' takes arg_type baja:Double or none"},
		"emergencyActive with arg":    {"control:BooleanWritable", []any{"action", "emergencyActive", "arg", true}, "action 'emergencyActive' takes no arg"},
		"emergencyAuto with arg_type": {"control:BooleanWritable", []any{"action", "emergencyAuto", "arg_type", "baja:Boolean"}, "action 'emergencyAuto' takes no arg"},
		"duration on emergencyActive": {"control:BooleanWritable", []any{"action", "emergencyActive", "duration_ms", pyjson.IntLiteral("5")}, "action 'emergencyActive' takes no duration_ms"},
		"duration on auto":            {"control:BooleanWritable", []any{"action", "auto", "duration_ms", pyjson.IntLiteral("5")}, "action 'auto' takes no duration_ms"},
		"negative duration":           {"control:NumericWritable", []any{"action", "override", "arg", pyjson.FloatNumber(1.0), "duration_ms", pyjson.IntLiteral("-1")}, "duration_ms must be a whole number of milliseconds (0 or more)"},
	} {
		_, _, err := statePlan(t, tc.typ, tc.kv...)
		if err == nil || err.Error() != tc.want {
			t.Errorf("%s: err = %v\n want %s", name, err, tc.want)
		}
	}
}

// A subtype the type registry names (acme:Num is a control:NumericWritable) takes override; a type
// the registry says is no writable is refused.
func TestOverrideGoesToASubtypeTheRegistryNames(t *testing.T) {
	types := obj("acme:Num", obj("c", []any{}, "p", "control:NumericWritable"),
		"control:NumericWritable", obj("c", []any{}, "p", "control:NumericPoint"),
		"control:NumericPoint", obj("c", []any{}, "p", "baja:Component"),
		"acme:Pulse", obj("c", []any{}, "p", "baja:Component"),
		"baja:Component", obj("c", []any{}))
	for typ, wantErr := range map[string]bool{"acme:Num": false, "acme:Pulse": true} {
		c := &typed{loads: loads{nodes: obj(boolWritable, obj("", obj("h", "5", "t", typ)))}, types: types}
		_, err := writeops.InvokeAction.Plan(c, obj("ord", boolWritable, "action", "override", "arg", pyjson.FloatNumber(2.0)))
		if (err != nil) != wantErr {
			t.Errorf("%s: err = %v, want error %v", typ, err, wantErr)
		}
	}
}

// A duration has nowhere to go on a component the registry says is no BooleanWritable: its active
// stays argument-less and duration_ms is refused instead of dropped.
func TestActiveDurationIsRefusedOnAComponentThatIsNoBooleanWritable(t *testing.T) {
	types := obj("acme:Pulse", obj("c", []any{}, "p", "baja:Component"), "baja:Component", obj("c", []any{}))
	c := &typed{loads: loads{nodes: obj(boolWritable, obj("", obj("h", "5", "t", "acme:Pulse")))}, types: types}
	_, err := writeops.InvokeAction.Plan(c, obj("ord", boolWritable, "action", "active", "duration_ms", pyjson.IntLiteral("5")))
	if want := "duration_ms needs a control:BooleanWritable, got 'acme:Pulse'"; err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}
