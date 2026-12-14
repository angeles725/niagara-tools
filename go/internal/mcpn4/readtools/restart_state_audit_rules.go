package readtools

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The four checks of n4_restart_state_audit, each finding {check, path, type, fact}; the fact is one sentence
// on what the restart does with the block section it comes from. The order is the check, then the path.

const (
	rsaFactEdge   = "its input is true now and its edge memory restarts at false, so after a restart it counts or fires again and writes to %s (%s, %s)"
	rsaFactLatch  = "its out is transient and restarts at its starting value, and it feeds %s (%s, K/util/BBooleanLatch.java:70)"
	rsaFactMinOff = "minInactiveTime is %s and setMinInactiveTimeOnStart is false, so a restart does not apply the minimum off time (%s, C/BBooleanWritable.java:837, :1016-1036)"
	rsaFactLead   = "out%s is in use while %s has no link, and the outputs and feedback inputs are transient, so a restart starts it without them (%s, K/hvac/BLeadLagRuntime.java:388, :618, :912-916)"
)

var (
	rsaOutRe    = regexp.MustCompile(`^out(\d+|[A-J])$`)
	rsaEdgeCode = map[string]string{"counter": "K/util/BCounter.java:294-297", "one_shot": "K/timer/BOneShot.java:266-285", "latch": "K/util/BLatch.java:191-192"}
)

// fromOut are the links that leave the out slot of the object at path.
func (r *rsaRun) fromOut(path string) []link {
	var out []link
	for _, l := range r.links {
		if p, _ := l.sourcePath.(string); p == path && l.sourceSlot == "out" {
			out = append(out, l)
		}
	}
	return out
}

// edgeTarget names what l writes into when that is an action, a writable input or a counter ("" otherwise).
func (r *rsaRun) edgeTarget(l link) string {
	typ, slot := r.targets.targetType(l), fmt.Sprint(l.targetSlot)
	switch action, _ := r.targets.isAction(l); {
	case action:
		return "the action " + slot + " of " + l.targetPath
	case strings.Contains(typ, "Writable") && priorityInputRe.MatchString(slot):
		return "the input " + slot + " of the writable " + l.targetPath
	case typ == "kitControl:Counter":
		return "the counter " + l.targetPath
	}
	return ""
}

// alarmTarget names what l writes into when that is an alarm extension or an action (a command).
func (r *rsaRun) alarmTarget(l link) string {
	typ := r.targets.targetType(l)
	if strings.HasPrefix(typ, "alarm:") && strings.HasSuffix(typ, "AlarmExt") {
		return "the alarm extension " + l.targetPath
	}
	if action, _ := r.targets.isAction(l); action {
		return "the command " + fmt.Sprint(l.targetSlot) + " of " + l.targetPath
	}
	return ""
}

func (r *rsaRun) add(check, path, typ, fact string) {
	r.findings = append(r.findings, obj("check", check, "path", "station:|slot:"+path, "type", typ, "fact", fact))
}

// judge runs the checks over what was read and orders the findings.
func (r *rsaRun) judge() {
	if r.linksErr == "" {
		for _, c := range rsaClasses {
			for _, row := range r.objects[c.name] {
				r.edgeAndLatch(c, row)
			}
		}
		for _, row := range r.objects["lead_lag"] {
			r.leadLag(row)
		}
	}
	for _, row := range r.objects["boolean_writable"] {
		off, ok := parseDuration(cellText(row, "minInactiveTime"))
		if flag, known := rsaBool(cellText(row, "setMinInactiveTimeOnStart")); ok && known && off > 0 && !flag {
			r.add("c", strings.TrimPrefix(cellText(row, "slotPath"), "slot:"), cellText(row, "type"),
				fmt.Sprintf(rsaFactMinOff, cellText(row, "minInactiveTime"), rsaBlock))
		}
	}
	sort.SliceStable(r.findings, func(i, j int) bool {
		a, b := r.findings[i], r.findings[j]
		if ca, cb := lookup(a, "check").(string), lookup(b, "check").(string); ca != cb {
			return ca < cb
		}
		return pyjson.Str(lookup(a, "path")) < pyjson.Str(lookup(b, "path"))
	})
}

// edgeAndLatch is checks a and b of one object of an edge class.
func (r *rsaRun) edgeAndLatch(c rsaClass, row *pyjson.Object) {
	if len(c.edge) == 0 {
		return
	}
	path := strings.TrimPrefix(cellText(row, "slotPath"), "slot:")
	typ, lit := cellText(row, "type"), false
	for _, slot := range c.edge {
		if v, _ := rsaBool(cellText(row, slot)); v {
			lit = true
		}
	}
	for _, l := range r.fromOut(path) {
		if what := r.edgeTarget(l); lit && what != "" {
			r.add("a", path, typ, fmt.Sprintf(rsaFactEdge, what, rsaBlock, rsaEdgeCode[c.name]))
			break
		}
	}
	if c.name != "latch" {
		return
	}
	for _, l := range r.fromOut(path) {
		if what := r.alarmTarget(l); what != "" {
			r.add("b", path, typ, fmt.Sprintf(rsaFactLatch, what, rsaBlock))
			break
		}
	}
}

// rsaFeedbackOf is the feedback input that goes with the output out<id>: a 4.15.6.20 station has the outputs outA to
// outJ and one input, feedback, for all of them; a number names the output of a layout with feedback<N> (#1222).
func rsaFeedbackOf(id string) string {
	if id[0] >= 'A' && id[0] <= 'J' {
		return "feedback"
	}
	return "feedback" + id
}

// leadLag is check d of one lead-lag: an output with a link out and no link into the feedback input of its number.
func (r *rsaRun) leadLag(row *pyjson.Object) {
	path := strings.TrimPrefix(cellText(row, "slotPath"), "slot:")
	fed := map[string]bool{}
	for _, l := range r.links {
		if l.targetPath == path {
			fed[fmt.Sprint(l.targetSlot)] = true
		}
	}
	var nums []string
	for _, l := range r.links {
		if p, _ := l.sourcePath.(string); p == path {
			if m := rsaOutRe.FindStringSubmatch(fmt.Sprint(l.sourceSlot)); m != nil && !fed[rsaFeedbackOf(m[1])] {
				nums = append(nums, m[1])
			}
		}
	}
	if len(nums) > 0 {
		sort.Strings(nums)
		r.add("d", path, cellText(row, "type"), fmt.Sprintf(rsaFactLead, nums[0], rsaFeedbackOf(nums[0]), rsaBlock))
	}
}
