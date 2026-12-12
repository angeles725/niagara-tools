package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The writable state actions beyond active, inactive and auto (#1419, retro lab-415-bench-session-2
// Δ9). Encodings are read from control-rt 4.15 (niagara-research organized/control/control-rt/
// decompiled/javax/baja/control/, line numbers of that tree):
//   - BNumericWritable.java:58, :80-84 declares emergencyOverride (parameterType BDouble), emergencyAuto
//     (none), override (BNumericOverride), auto (none) and set (BDouble); doEmergencyOverride(BDouble),
//     doEmergencyAuto() and doOverride(BNumericOverride) are :341-351.
//   - BBooleanWritable.java:62, :87-89 declares emergencyActive, emergencyInactive and emergencyAuto with
//     no parameter; doEmergencyActive/Inactive/Auto are :385-395 (WritableSupport.emergencyOverride with
//     BBoolean.TRUE or FALSE).
//   - util/BNumericOverride.java:23, :26 is a BOverride (duration, util/BOverride.java:30-33) plus
//     value (double); META-INF/module.xml:31 names the type control:NumericOverride.
//   - WritableSupport.java:213-224 emergencyOverride/emergencyAuto drive in1 (level 1) and start no
//     timer; :226-248 override drives in8 (level 8) from override.get("value") and arms the expiry;
//     :250-259 auto relinquishes in8.
//
// BEnumWritable.java:61 (BEnumOverride, BDynamicEnum) and BStringWritable.java:56 (BStringOverride)
// declare the same actions, but the kit has no proven BOX encoding for an enum or a string value: they are
// refused at the dry run instead of guessed.
const (
	numericWritable = "control:NumericWritable"
	enumWritable    = "control:EnumWritable"
	stringWritable  = "control:StringWritable"
	numericOverride = "control:NumericOverride"

	overrideLevel  = 8 // WritableSupport.java:229, :252 in8
	emergencyLevel = 1 // WritableSupport.java:215, :222 in1

	msgEmergency = "the emergency level (in1, priority 1) outranks the level 8 override and starts no timer: it holds until " +
		"emergencyAuto (n4_invoke_action emergencyAuto); WritableSupport.emergencyOverride has no expiry"
	msgEmergencyAuto = "emergencyAuto relinquishes only the emergency level (in1); a level 8 override stays until auto"
)

var writableTypes = []string{booleanWritable, numericWritable, enumWritable, stringWritable}

// unproven names the argument an enum or string writable's override takes, which has no proven encoding.
var unproven = map[string]string{enumWritable: "a BEnumOverride (BDynamicEnum value)", stringWritable: "a BStringOverride"}

// needs is the writable type each action belongs to; emergencyAuto belongs to all four.
var needs = map[string]string{"override": numericWritable, "emergencyOverride": numericWritable,
	"emergencyActive": booleanWritable, "emergencyInactive": booleanWritable}

// writableOf is the writable type typ is: itself, or a subtype the type registry names; "" when
// the registry does not say (no registry, an unreadable one, another type).
func writableOf(c plan.Client, typ string) string {
	for _, w := range writableTypes {
		if typ == w {
			return w
		}
	}
	tl, ok := c.(plan.TypeLoader)
	if !ok || typ == "" {
		return ""
	}
	cs := plan.NewContracts(tl)
	for _, w := range writableTypes {
		if is, _, err := cs.IsKnown(typ, w); err == nil && is {
			return w
		}
	}
	return ""
}

// writableRefusal is the dry-run refusal of an action on a component that is not the writable it belongs to.
func writableRefusal(c plan.Client, action, ordText, typ string) error {
	q, got := pyjson.StrRepr(action), " (got "+pyjson.StrRepr(typ)+" at "+ordText+")"
	kind, need := writableOf(c, typ), needs[action]
	switch {
	case need == "" && kind == "":
		return plan.ToolError("action " + q + " needs a control writable (" + booleanWritable + ", " + numericWritable +
			", " + enumWritable + " or " + stringWritable + ")" + got)
	case need == "" || kind == need:
		return nil
	case unproven[kind] != "" && need == numericWritable:
		return plan.ToolError("action " + q + " on a " + kind + " is refused: it takes " + unproven[kind] +
			" whose BOX encoding is not proven; only " + numericWritable + " takes override and emergencyOverride here" + got)
	}
	return plan.ToolError("action " + q + " needs a " + need + got)
}

// numberArg is the number override and emergencyOverride hold.
func numberArg(args *pyjson.Object, action string) (float64, error) {
	raw, has := args.Get("arg")
	if !has {
		return 0, plan.ToolError("action " + pyjson.StrRepr(action) + " needs arg: the value to hold, a number")
	}
	if t, given := args.Get("arg_type"); given && t != "baja:Double" {
		return 0, plan.ToolError("action " + pyjson.StrRepr(action) + " takes arg_type baja:Double or none")
	}
	v, err := plan.Coerce("baja:Double", raw, "0")
	if err != nil {
		return 0, err
	}
	return v.(float64), nil
}

// durationArg is duration_ms as the RelTime millisecond string; "" when not given. Only active, inactive
// and override take one (BOverride.duration).
func durationArg(args *pyjson.Object, action string) (string, error) {
	raw, has := args.Get("duration_ms")
	if !has {
		return "", nil
	}
	if action != "active" && action != "inactive" && action != "override" {
		return "", plan.ToolError("action " + pyjson.StrRepr(action) + " takes no duration_ms")
	}
	ms, err := plan.Coerce("baja:RelTime", raw, nil)
	if err != nil {
		return "", plan.ToolError("duration_ms must be a whole number of milliseconds (0 or more)")
	}
	return ms.(string), nil
}

// expiryNotes says how long an override holds: duration 0 (the default) takes the point's
// maxOverrideDuration (WritableSupport.java:236-247), so it has no expiry when that is 0 too.
func expiryNotes(nodes *pyjson.Object, ms string) []any {
	if ms == "" || ms == "0" {
		if overrideNeverExpires(nodes) {
			return []any{msgOverrideNoExpiry}
		}
		return nil
	}
	return []any{"the override lasts " + ms + " ms and then the point returns to auto (WritableSupport.override cuts " +
		"a longer duration to the point's maxOverrideDuration facet when that is set)"}
}

// writableStatePlan plans override, emergencyOverride, emergencyActive, emergencyInactive and emergencyAuto.
func writableStatePlan(c plan.Client, ordText string, h any, nodes, args *pyjson.Object, ms string) (*plan.Planned, error) {
	action := str(args, "action")
	if err := writableRefusal(c, action, ordText, rootType(nodes)); err != nil {
		return nil, err
	}
	arg := obj("h", h, "a", action)
	notes := []any{"no inverse: " + action + " changes the control state and is not restored automatically"}
	var value any
	if need := needs[action]; need == numericWritable {
		v, err := numberArg(args, action)
		if err != nil {
			return nil, err
		}
		value = v
		if action == "override" {
			arg.Set("b", overrideArg(numericOverride, ms0(ms), obj("nm", "p", "n", "value", "t", "baja:Double", "v", pyjson.FloatRepr(v))))
			notes = append(notes, expiryNotes(nodes, ms)...)
		} else {
			arg.Set("b", plan.ToBSON("baja:Double", v))
		}
	} else {
		_, hasArg := args.Get("arg")
		_, hasArgType := args.Get("arg_type")
		if hasArg || hasArgType {
			return nil, plan.ToolError("action " + pyjson.StrRepr(action) + " takes no arg")
		}
	}
	switch action {
	case "emergencyAuto":
		notes = append(notes, msgEmergencyAuto)
	case "override":
	default:
		notes = append(notes, msgEmergency)
	}
	targets := pyjson.NewObject()
	targets.Set(ordText, h)
	return &plan.Planned{Ops: []any{invokeOp(arg)}, Inverse: []any{}, Targets: targets, Notes: notes,
		Data: expectFor(action, value)}, nil
}

func ms0(ms string) string {
	if ms == "" {
		return "0"
	}
	return ms
}

// overrideFor is the argument and notes of active and inactive: the control:Override of the duration
// asked (0 by default) when typ is a control:BooleanWritable; none for another component.
func overrideFor(c plan.Client, nodes *pyjson.Object, action, ms string) (*pyjson.Object, []any, error) {
	if !takesOverride(action) {
		return nil, nil, nil
	}
	if !overrideTarget(c, rootType(nodes)) {
		if ms != "" {
			return nil, nil, plan.ToolError("duration_ms needs a " + booleanWritable + ", got " + pyjson.StrRepr(rootType(nodes)))
		}
		return nil, nil, nil
	}
	return overrideArg("control:Override", ms0(ms)), expiryNotes(nodes, ms), nil
}
