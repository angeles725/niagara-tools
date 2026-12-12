package writeops_test

import (
	"strings"
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

// out of a point as the station sends it (live 4.15.6.20: "20;activeLevel=e:8@control:PriorityLevel" for
// a point an override drives, level 17 = control:PriorityLevel.fallback after auto).
func outNodes(typ, outType, value, status string) *pyjson.Object {
	n := obj("", obj("h", "5", "t", typ))
	if outType != "" {
		n.Set("out", obj("t", outType))
		n.Set("out/value", obj("v", value))
		n.Set("out/status", obj("v", status))
	}
	return n
}

const (
	atLevel8   = "20;activeLevel=e:8@control:PriorityLevel"
	atLevel1   = "20;activeLevel=e:1@control:PriorityLevel"
	atFallback = "0;activeLevel=e:17@control:PriorityLevel"
)

type stateCase struct {
	name, typ, outType, action string
	extra                      []any
	value, status              string
	verdict, requested         string
	observed                   string // JSON; "" is none
}

var stateCases = []stateCase{
	{"active holds true at 8", "control:BooleanWritable", "baja:StatusBoolean", "active", nil, "true", atLevel8,
		"verified", `{"action": "active", "value": true, "level": 8}`, `{"value": true, "level": 8}`},
	{"active, value false", "control:BooleanWritable", "baja:StatusBoolean", "active", nil, "false", atLevel8,
		"mismatch", `{"action": "active", "value": true, "level": 8}`, `{"value": false, "level": 8}`},
	{"active, back on the fallback", "control:BooleanWritable", "baja:StatusBoolean", "active", nil, "true", atFallback,
		"mismatch", `{"action": "active", "value": true, "level": 8}`, `{"value": true, "level": "def"}`},
	{"inactive holds false at 8", "control:BooleanWritable", "baja:StatusBoolean", "inactive", nil, "false", atLevel8,
		"verified", `{"action": "inactive", "value": false, "level": 8}`, `{"value": false, "level": 8}`},
	{"inactive, value true", "control:BooleanWritable", "baja:StatusBoolean", "inactive", nil, "true", atLevel8,
		"mismatch", `{"action": "inactive", "value": false, "level": 8}`, `{"value": true, "level": 8}`},
	{"override holds its value at 8", "control:NumericWritable", "baja:StatusNumeric", "override",
		[]any{"arg", pyjson.FloatNumber(21.5)}, "21.5", atLevel8,
		"verified", `{"action": "override", "value": 21.5, "level": 8}`, `{"value": 21.5, "level": 8}`},
	{"override, other value", "control:NumericWritable", "baja:StatusNumeric", "override",
		[]any{"arg", pyjson.FloatNumber(21.5)}, "20.0", atLevel8,
		"mismatch", `{"action": "override", "value": 21.5, "level": 8}`, `{"value": 20.0, "level": 8}`},
	{"override outranked by level 1", "control:NumericWritable", "baja:StatusNumeric", "override",
		[]any{"arg", pyjson.FloatNumber(21.5)}, "21.5", atLevel1,
		"mismatch", `{"action": "override", "value": 21.5, "level": 8}`, `{"value": 21.5, "level": 1}`},
	{"emergencyActive holds true at 1", "control:BooleanWritable", "baja:StatusBoolean", "emergencyActive", nil, "true", atLevel1,
		"verified", `{"action": "emergencyActive", "value": true, "level": 1}`, `{"value": true, "level": 1}`},
	{"emergencyActive still at 8", "control:BooleanWritable", "baja:StatusBoolean", "emergencyActive", nil, "true", atLevel8,
		"mismatch", `{"action": "emergencyActive", "value": true, "level": 1}`, `{"value": true, "level": 8}`},
	{"emergencyInactive holds false at 1", "control:BooleanWritable", "baja:StatusBoolean", "emergencyInactive", nil, "false", atLevel1,
		"verified", `{"action": "emergencyInactive", "value": false, "level": 1}`, `{"value": false, "level": 1}`},
	{"emergencyOverride holds its value at 1", "control:NumericWritable", "baja:StatusNumeric", "emergencyOverride",
		[]any{"arg", pyjson.FloatNumber(-4.25)}, "-4.25", atLevel1,
		"verified", `{"action": "emergencyOverride", "value": -4.25, "level": 1}`, `{"value": -4.25, "level": 1}`},
	{"emergencyOverride, other value", "control:NumericWritable", "baja:StatusNumeric", "emergencyOverride",
		[]any{"arg", pyjson.FloatNumber(-4.25)}, "0.0", atLevel1,
		"mismatch", `{"action": "emergencyOverride", "value": -4.25, "level": 1}`, `{"value": 0.0, "level": 1}`},
	{"override read back as a float32 (21.1 as 21.100000381)", "control:NumericWritable", "baja:StatusNumeric", "override",
		[]any{"arg", pyjson.FloatNumber(21.1)}, "21.100000381", atLevel8,
		"verified", `{"action": "override", "value": 21.1, "level": 8}`, `{"value": 21.100000381, "level": 8}`},
	{"override 21.1 read back as 21.2", "control:NumericWritable", "baja:StatusNumeric", "override",
		[]any{"arg", pyjson.FloatNumber(21.1)}, "21.2", atLevel8,
		"mismatch", `{"action": "override", "value": 21.1, "level": 8}`, `{"value": 21.2, "level": 8}`},
	{"emergencyOverride read back as a float32", "control:NumericWritable", "baja:StatusNumeric", "emergencyOverride",
		[]any{"arg", pyjson.FloatNumber(21.1)}, "21.100000381", atLevel1,
		"verified", `{"action": "emergencyOverride", "value": 21.1, "level": 1}`, `{"value": 21.100000381, "level": 1}`},
	{"a float32 value at the wrong level is still a mismatch", "control:NumericWritable", "baja:StatusNumeric", "override",
		[]any{"arg", pyjson.FloatNumber(21.1)}, "21.100000381", atLevel1,
		"mismatch", `{"action": "override", "value": 21.1, "level": 8}`, `{"value": 21.100000381, "level": 1}`},
	{"auto leaves level 8", "control:BooleanWritable", "baja:StatusBoolean", "auto", nil, "true", atFallback,
		"verified", `{"action": "auto", "level_not": 8}`, `{"value": true, "level": "def"}`},
	{"auto, still at 8", "control:BooleanWritable", "baja:StatusBoolean", "auto", nil, "true", atLevel8,
		"mismatch", `{"action": "auto", "level_not": 8}`, `{"value": true, "level": 8}`},
	{"emergencyAuto leaves level 1", "control:NumericWritable", "baja:StatusNumeric", "emergencyAuto", nil, "3.0", atLevel8,
		"verified", `{"action": "emergencyAuto", "level_not": 1}`, `{"value": 3.0, "level": 8}`},
	{"emergencyAuto, still at 1", "control:NumericWritable", "baja:StatusNumeric", "emergencyAuto", nil, "3.0", atLevel1,
		"mismatch", `{"action": "emergencyAuto", "level_not": 1}`, `{"value": 3.0, "level": 1}`},
	{"auto of an enum writable reads its level only", "control:EnumWritable", "baja:StatusEnum", "auto", nil, "alarm", atFallback,
		"verified", `{"action": "auto", "level_not": 8}`, `{"value": "alarm", "level": "def"}`},
	{"no activeLevel in the status", "control:BooleanWritable", "baja:StatusBoolean", "active", nil, "true", "20",
		"unverified", `{"action": "active", "value": true, "level": 8}`, `{"value": true, "level": null}`},
	{"the point has no out", "control:BooleanWritable", "", "active", nil, "", "", "unverified", `{"action": "active"}`, ""},
}

func TestStateActionReadBack(t *testing.T) {
	defer writeops.SetStateReadWait(0)()
	for _, tc := range stateCases {
		args := obj("ord", boolWritable, "action", tc.action)
		for i := 0; i < len(tc.extra); i += 2 {
			args.Set(tc.extra[i].(string), tc.extra[i+1])
		}
		c := &loads{nodes: withStation(obj(boolWritable, obj("", obj("h", "5", "t", tc.typ))))}
		p, err := writeops.InvokeAction.Plan(c, args)
		if err != nil {
			t.Fatalf("%s: plan: %v", tc.name, err)
		}
		c.nodes = obj(boolWritable, outNodes(tc.typ, tc.outType, tc.value, tc.status))
		requested, accepted, observed, verdict, err := writeops.InvokeAction.Readback(c, args, p, []any{"reply"}, p.Inverse)
		if err != nil {
			t.Fatalf("%s: readback: %v", tc.name, err)
		}
		gotObserved := "" // JSON null is a present observed, "" none
		if observed != nil {
			gotObserved = js(t, observed)
		}
		// #1186: the actions that set or clear the override timer also report expires (these points
		// send no overrideExpiration: null) and the effective duration of the dry run (no limit: 0).
		switch {
		case tc.observed == "":
		case tc.action == "active" || tc.action == "inactive" || tc.action == "override":
			tc.observed = strings.TrimSuffix(tc.observed, "}") + `, "effective_duration": 0, "expires": null, "audit_note": "` + noteText + `"}`
		case tc.action == "auto":
			tc.observed = strings.TrimSuffix(tc.observed, "}") + `, "expires": null}`
		}
		if verdict != tc.verdict || js(t, requested) != tc.requested || gotObserved != tc.observed || accepted != "reply" {
			t.Errorf("%s:\n got  %s %s %s\n want %s %s %s", tc.name, verdict, js(t, requested), gotObserved,
				tc.verdict, tc.requested, tc.observed)
		}
	}
}

// A point that cannot be loaded after the action is unverified, not a failed read-back (the action was sent).
func TestStateReadBackOfAnUnloadablePointIsUnverified(t *testing.T) {
	args := obj("ord", boolWritable, "action", "auto")
	c := &loads{nodes: obj(boolWritable, obj("", obj("h", "5", "t", "control:BooleanWritable")))}
	p, err := writeops.InvokeAction.Plan(c, args)
	if err != nil {
		t.Fatal(err)
	}
	c.nodes = obj()
	_, _, observed, verdict, err := writeops.InvokeAction.Readback(c, args, p, []any{"reply"}, p.Inverse)
	if err != nil || verdict != "unverified" || observed != nil {
		t.Errorf("verdict %q, observed %v, err %v", verdict, observed, err)
	}
}

// seq answers each load with the next nodes: out reaches the state on the second read.
type seq struct {
	loads
	next []*pyjson.Object
	n    int
}

func (s *seq) LoadTree(ord string, _ int, _ box.LoadOptions) (*pyjson.Object, error) {
	i := min(s.n, len(s.next)-1)
	s.n++
	return s.next[i], nil
}

// out is recomputed on the station's engine thread after the action returns: a read that still shows
// the old state is repeated before it counts as a mismatch.
func TestStateReadBackReadsAgainWhileOutHasNotCaughtUp(t *testing.T) {
	defer writeops.SetStateReadWait(time.Millisecond)()
	args := obj("ord", boolWritable, "action", "active")
	plan := &loads{nodes: withStation(obj(boolWritable, obj("", obj("h", "5", "t", "control:BooleanWritable"))))}
	p, err := writeops.InvokeAction.Plan(plan, args)
	if err != nil {
		t.Fatal(err)
	}
	c := &seq{next: []*pyjson.Object{outNodes("control:BooleanWritable", "baja:StatusBoolean", "false", atFallback),
		outNodes("control:BooleanWritable", "baja:StatusBoolean", "true", atLevel8)}}
	_, _, observed, verdict, err := writeops.InvokeAction.Readback(c, args, p, []any{"reply"}, p.Inverse)
	if err != nil || verdict != "verified" || js(t, observed) != `{"value": true, "level": 8, "effective_duration": 0, "expires": null, "audit_note": "`+noteText+`"}` || c.n != 2 {
		t.Errorf("verdict %q, observed %s, reads %d, err %v", verdict, js(t, observed), c.n, err)
	}
}
