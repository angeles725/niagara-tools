package writeops

import (
	"strconv"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// stateExpect is what the read-back of a state action holds the point's out to: its value (nil when
// the action sets none), the priority level out must show, or the one it must no longer show.
type stateExpect struct {
	value    any // bool or float64
	level    int
	notLevel int
	expiry   int           // what overrideExpiration must hold (expiryNone, expiryAbsent, expiryPlanned)
	dur      *durationPlan // the dry run's effective duration, for expiryPlanned
}

// expectFor is the state out must reach after action (WritableSupport.java:213-259): the manual
// override drives in8, the emergency one in1, and auto/emergencyAuto relinquish theirs.
func expectFor(action string, value any) stateExpect {
	switch action {
	case "active":
		return stateExpect{true, overrideLevel, 0, expiryPlanned, nil}
	case "inactive":
		return stateExpect{false, overrideLevel, 0, expiryPlanned, nil}
	case "override":
		return stateExpect{value, overrideLevel, 0, expiryPlanned, nil}
	case "emergencyActive":
		return stateExpect{value: true, level: emergencyLevel}
	case "emergencyInactive":
		return stateExpect{value: false, level: emergencyLevel}
	case "emergencyOverride":
		return stateExpect{value: value, level: emergencyLevel}
	case "emergencyAuto":
		return stateExpect{notLevel: emergencyLevel}
	}
	return stateExpect{notLevel: overrideLevel, expiry: expiryAbsent} // auto
}

// stateReadWait is the pause between reads while out has not reached the state (the station
// recomputes out on its engine thread after the action returns); stateReadBudget bounds the time they
// go on (#1461: one live run in three read the point before the override applied, within a second).
var stateReadWait = 250 * time.Millisecond

var stateReadBudget = 2 * time.Second

// stateReadback reads out and its activeLevel after a state action and compares them with the state
// the action sets: verified, mismatch, or unverified when out or its level cannot be read.
func stateReadback(c plan.Client, args *pyjson.Object, d stateExpect, reply any) (any, any, any, string, error) {
	requested := pyjson.NewObject()
	requested.Set("action", str(args, "action"))
	var observed any
	var exp expiryReading
	verdict := "unverified"
	deadline := time.Now().Add(stateReadBudget)
	for {
		_, nodes, err := plan.Handle(c, str(args, "ord"), 2)
		if err != nil {
			break
		}
		out, ok := readOut(nodes)
		if !ok {
			break
		}
		exp = readExpiry(nodes)
		observed, verdict = out, expiryVerdict(d, stateVerdict(d, out), exp)
		if verdict != "mismatch" || stateReadWait <= 0 || !time.Now().Add(stateReadWait).Before(deadline) {
			break
		}
		time.Sleep(stateReadWait)
	}
	d.annotate(observed, exp)
	if observed != nil {
		if d.value != nil {
			requested.Set("value", d.value)
		}
		if d.level > 0 {
			requested.Set("level", d.level)
		} else {
			requested.Set("level_not", d.notLevel)
		}
	}
	return requested, reply, observed, verdict, nil
}

// readOut is {value, level} of the loaded point's out: value is a bool or a number (the raw text for
// another status type), level the activeLevel of its status (1 to 16, "def" for the fallback, "none",
// or nil when the status holds none). ok is false when the point has no out.
func readOut(nodes *pyjson.Object) (*pyjson.Object, bool) {
	n := box.Node(nodes, "out")
	if n == nil {
		return nil, false
	}
	var value, status any
	if v, st, err := box.StatusValue(nodes, "out"); err == nil {
		status = st
		if t, _ := n.Get("t"); t == "baja:StatusNumeric" {
			if f, err := plan.Float(v); err == nil {
				value = f
			}
		} else {
			value = box.PyEqual(v, "true")
		}
	} else {
		kids := box.Children(nodes, "out")
		value, status = box.ChildValue(kids, "value", nil), box.ChildValue(kids, "status", "0")
	}
	s, _ := status.(string)
	out := pyjson.NewObject()
	out.Set("value", value)
	out.Set("level", activeLevel(s))
	return out, true
}

// activeLevel is the priority level of a status string such as "20;activeLevel=e:8@control:PriorityLevel":
// the ordinal of control:PriorityLevel (BPriorityLevel: 0 none, 1 to 16, 17 fallback), nil when absent.
func activeLevel(status string) any {
	_, facets, _ := strings.Cut(status, ";")
	for _, f := range strings.Split(facets, "|") {
		key, v, ok := strings.Cut(f, "=")
		if !ok || key != "activeLevel" {
			continue
		}
		v, _, _ = strings.Cut(strings.TrimPrefix(v, "e:"), "@")
		switch n, err := strconv.Atoi(v); {
		case err != nil || n < 0 || n > 17:
			return nil
		case n == 0:
			return "none"
		case n == 17:
			return "def"
		default:
			return n
		}
	}
	return nil
}

// stateVerdict compares an out reading with what the action sets.
func stateVerdict(d stateExpect, out *pyjson.Object) string {
	value, _ := out.Get("value")
	level, _ := out.Get("level")
	switch want := d.value.(type) {
	case bool:
		if got, ok := value.(bool); !ok {
			return "unverified"
		} else if got != want {
			return "mismatch"
		}
	case float64:
		if got, ok := value.(float64); !ok {
			return "unverified"
		} else if !closeNumbers(got, want) {
			return "mismatch"
		}
	}
	if level == nil {
		return "unverified"
	}
	n, isLevel := level.(int)
	if d.level > 0 && (!isLevel || n != d.level) || d.notLevel > 0 && isLevel && n == d.notLevel {
		return "mismatch"
	}
	return "verified"
}
