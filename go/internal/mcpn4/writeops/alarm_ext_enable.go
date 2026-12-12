package writeops

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// AlarmExtEnable is n4_alarm_ext_enable: the AlarmService actions enableToOffnormal and
// disableToOffnormal on a list of alarm extensions [ev: retro lab-415-alarms-and-kit-module Δ8].
// Both are hidden actions (flags 4) of alarm-rt BAlarmService (BAlarmService.java:118-129, 163-164)
// taking a BVector whose properties are BOrds and returning the BOrd of a job (:252-258); the
// station runs BAlarmExtStatusJob on a thread (BAlarmService.java:666-672): for each ORD it
// resolves the extension (resolved against the AlarmService) and sets its alarmEnable to the old
// bits with the toOffnormal bit (1, BAlarmTransitionBits.java:72) set or cleared
// (BAlarmExtStatusJob.java:63-81); an ORD that fails is logged in the job and the others go on.
// The Workbench Alarm Extension Manager sends the vector as o0, o1, ... = "station:|slot:/path"
// (BAlarmExtManager.java:218-258), which this tool mirrors. Disabling also returns an extension in
// offnormal to normal (BAlarmSourceExt.java:761-763). The inverse is the opposite call on the
// extensions that changed; n4_rollback replays only sync ops, so it is run with this tool.
var AlarmExtEnable = plan.Impl{ScopeOrds: extOrds, PlanWith: extPlan, Readback: extReadback, Unapplied: extUnapplied}

const (
	alarmServiceOrd = "station:|slot:/Services/AlarmService"
	alarmSourceExt  = "alarm:AlarmSourceExt"
	maxExtOrds      = 50
	toOffnormalBit  = 1
	defaultEnable   = 0xf // BAlarmTransitionBits.DEFAULT, the default of alarmEnable (BAlarmSourceExt.java:191)
	actEnable       = "enableToOffnormal"
	actDisable      = "disableToOffnormal"

	msgExtOrds     = "ords must list 1 to %d alarm extension ORDs (station:|slot:/...), each once"
	msgExtEnabled  = "enabled must be true (enableToOffnormal) or false (disableToOffnormal)"
	msgExtType     = "not an alarm extension (%s): %s"
	msgExtBits     = "alarmEnable of %s reads %s, which is not a hex bit mask"
	noteExtNothing = "every extension already has toOffnormal %s: nothing to send"
	noteExtJob     = "the station runs the change as a background job (BAlarmExtStatusJob) and the reply is the job's ORD; the read-back " +
		"polls each extension's alarmEnable. An extension the job cannot resolve is logged in the job and skipped"
	noteExtUndo = "the inverse is the opposite call on the extensions that change; n4_rollback replays only sync ops, so undo it with " +
		"n4_alarm_ext_enable enabled=%t on the same ords"
	noteExtOff = "disabling toOffnormal also returns an extension that is in offnormal to normal (BAlarmSourceExt)"
)

// extData is what the read-back needs: the extensions that change, their bits before and the
// state whose clock the poll uses.
type extData struct {
	ords   []string
	want   bool
	before map[string]int
	w      *plan.State
}

func extOrds(args *pyjson.Object) []any {
	v, _ := args.Get("ords")
	list, _ := v.([]any)
	return list
}

// extArgs are the distinct ORDs and the wanted state.
func extArgs(args *pyjson.Object) ([]string, bool, error) {
	list := extOrds(args)
	want, isBool := get(args, "enabled").(bool)
	if !isBool {
		return nil, false, plan.ToolError(msgExtEnabled)
	}
	seen, out := map[string]bool{}, []string{}
	for _, v := range list {
		s, ok := v.(string)
		if !ok || s == "" || seen[s] {
			return nil, false, plan.ToolError(fmt.Sprintf(msgExtOrds, maxExtOrds))
		}
		seen[s], out = true, append(out, s)
	}
	if len(out) < 1 || len(out) > maxExtOrds {
		return nil, false, plan.ToolError(fmt.Sprintf(msgExtOrds, maxExtOrds))
	}
	return out, want, nil
}

// extBits is the alarmEnable mask of the loaded extension; a slot the station leaves out is at its default.
func extBits(nodes *pyjson.Object, ord string) (int, error) {
	n := box.Node(nodes, "alarmEnable")
	if n == nil || box.ByNameOnly(n) {
		return defaultEnable, nil
	}
	v, _ := n.Get("v")
	bits, err := strconv.ParseInt(pyjson.Str(v), 16, 32)
	if err != nil {
		return 0, plan.ToolError(fmt.Sprintf(msgExtBits, ord, pyjson.Repr(v)))
	}
	return int(bits), nil
}

func extPlan(c plan.Client, args *pyjson.Object, w *plan.State, _ *session.Session) (*plan.Planned, error) {
	ords, want, err := extArgs(args)
	if err != nil {
		return nil, err
	}
	d, targets, change, same := extData{want: want, before: map[string]int{}, w: w}, pyjson.NewObject(), []string{}, []string{}
	var notExt []string
	for _, o := range ords {
		h, nodes, err := plan.Handle(c, o, 1)
		if err != nil {
			return nil, err
		}
		if t := rootType(nodes); !extIsAlarmExt(c, t) {
			notExt = append(notExt, fmt.Sprintf(msgExtType, t, o))
			continue
		}
		bits, err := extBits(nodes, o)
		if err != nil {
			return nil, err
		}
		targets.Set(o, h)
		d.before[o] = bits
		if (bits&toOffnormalBit != 0) == want {
			same = append(same, o)
		} else {
			change = append(change, o)
		}
	}
	if notExt != nil {
		return nil, plan.ToolError("n4_alarm_ext_enable refused, nothing was planned: " + strings.Join(notExt, "; "))
	}
	if len(change) == 0 {
		return &plan.Planned{Nothing: obj("dry_run", isDryRun(args), "note", fmt.Sprintf(noteExtNothing, enabledWord(want)),
			"unchanged", anyStrs(same))}, nil
	}
	h, _, err := plan.Handle(c, alarmServiceOrd, 1)
	if err != nil {
		return nil, err
	}
	targets.Set(alarmServiceOrd, h)
	d.ords = change
	notes := []any{noteExtJob, fmt.Sprintf(noteExtUndo, !want)}
	if !want {
		notes = append(notes, noteExtOff)
	}
	if len(same) > 0 {
		notes = append(notes, fmt.Sprintf("%d extension(s) already have toOffnormal %s and are left out of the call: %s",
			len(same), enabledWord(want), strings.Join(same, ", ")))
	}
	act, back := actions(want)
	return &plan.Planned{Ops: []any{invokeOp(extArg(h, act, change))}, Inverse: []any{invokeOp(extArg(h, back, change))},
		Notes: notes, Targets: targets, Data: d}, nil
}

// extIsAlarmExt is false only when the type registry says t has no alarm:AlarmSourceExt among its
// supertypes, read to the end; a client without the registry or a chain it leaves undescribed
// admits the type (the read-back then tells).
func extIsAlarmExt(c plan.Client, t string) bool {
	tl, ok := c.(plan.TypeLoader)
	if !ok || t == "" {
		return true
	}
	is, complete, err := plan.NewContracts(tl).IsKnown(t, alarmSourceExt)
	return is || err != nil || !complete
}

func enabledWord(on bool) string {
	if on {
		return "enabled"
	}
	return "disabled"
}

// actions are the action to send and the one that undoes it.
func actions(enable bool) (string, string) {
	if enable {
		return actEnable, actDisable
	}
	return actDisable, actEnable
}

// extArg is the invokeAction argument: the AlarmService handle, the action and a baja:Vector of
// baja:Ord properties o0, o1, ... (the Workbench's extOrds.add("o" + j, ord)).
func extArg(h any, action string, ords []string) *pyjson.Object {
	slots := make([]any, len(ords))
	for i, o := range ords {
		slots[i] = obj("nm", "p", "n", "o"+strconv.Itoa(i), "t", "baja:Ord", "v", o)
	}
	return obj("h", h, "a", action, "b", obj("nm", "p", "t", "baja:Vector", "s", slots))
}

func anyStrs(list []string) []any {
	out := make([]any, len(list))
	for i, s := range list {
		out[i] = s
	}
	return out
}
