package writeops_test

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

// #1220: the dry run says whether the station writes an audit record for the call, from the flags of the
// action slot in the type registry (CoSM:1365-1367: a synchronous invoke writes Invoked unless the slot is
// flagged no-audit; an async one is posted and returns before that line, CoSM:1328-1335).

// auditTypes is the registry reply: each action slot of a type with its declared flags (a slot with no
// flags has no "f", box-rt ContractEncoderVisitor).
func auditTypes(typ string, slots ...any) *pyjson.Object {
	var c []any
	for i := 0; i < len(slots); i += 2 {
		s := obj("st", "a", "n", slots[i])
		if f := slots[i+1].(string); f != "" {
			s.Set("f", f)
		}
		c = append(c, s)
	}
	return obj(typ, obj("c", c, "p", "baja:Component"), "baja:Component", obj())
}

func auditPlan(t *testing.T, typ, action string, types *pyjson.Object, args ...any) (*plan.Planned, error) {
	t.Helper()
	const target = "station:|slot:/Folder/X"
	c := &typed{loads: loads{nodes: obj(target, obj("", obj("h", "5", "t", typ)))}, types: types}
	in := obj("ord", target, "action", action)
	for i := 0; i < len(args); i += 2 {
		in.Set(args[i].(string), args[i+1])
	}
	return writeops.InvokeAction.Plan(c, in)
}

func TestTheDryRunSaysWhetherTheStationWritesAnAuditRecord(t *testing.T) {
	const bw = "control:BooleanWritable"
	for _, tc := range []struct {
		name, typ, action string
		types             *pyjson.Object
		args              []any
		want, note        string
	}{
		{"a synchronous action", bw, "auto", auditTypes(bw, "auto", ""), nil, "yes", "records this call as Invoked under the user the server logs in with"},
		{"a slot flagged no-audit", bw, "auto", auditTypes(bw, "auto", "A"), nil, "no", "flagged no-audit: the station records nothing"},
		{"a slot flagged no-audit and async", bw, "auto", auditTypes(bw, "auto", "aA"), nil, "no", "flagged no-audit"},
		{"flags that are not async or no-audit", bw, "auto", auditTypes(bw, "auto", "co"), nil, "yes", "records this call as Invoked"},
		{"ping, async", "modbusAsync:ModbusAsyncDevice", "ping", auditTypes("modbusAsync:ModbusAsyncDevice", "ping", "a"), nil, "no",
			"async action: the record depends on the type; ping: the station records nothing"},
		{"an async action not in the table", "honeywellBacnetSpyder:BacnetSpyder", "compile",
			auditTypes("honeywellBacnetSpyder:BacnetSpyder", "compile", "a"), nil, "unknown", "no case is known for compile"},
		{"the slot is not in the contract", bw, "auto", auditTypes(bw, "active", ""), nil, "unknown", "could not be read"},
		{"the registry describes nothing", bw, "auto", obj(), nil, "unknown", "could not be read"},
	} {
		p, err := auditPlan(t, tc.typ, tc.action, tc.types)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		notes := js(t, p.Notes)
		if !strings.Contains(notes, "station audit: ") || !strings.Contains(notes, tc.note) {
			t.Errorf("%s: notes = %s, want %q", tc.name, notes, tc.note)
		}
		var got any
		if p.ReplyKeys != nil {
			got = get(p.ReplyKeys, "station_audit_expected")
		}
		if got != tc.want {
			t.Errorf("%s: station_audit_expected = %v, want %s", tc.name, got, tc.want)
		}
	}
}

// The note never blocks the call: the plan keeps its ops, inverse and its own note.
func TestTheAuditNoteLeavesTheRestOfThePlanAlone(t *testing.T) {
	p, err := auditPlan(t, "control:BooleanWritable", "auto", auditTypes("control:BooleanWritable", "auto", ""))
	if err != nil {
		t.Fatal(err)
	}
	if got := js(t, p.Ops); got != `[{"ssc": "invokeAction", "arg": {"h": "5", "a": "auto"}}]` {
		t.Errorf("ops = %s", got)
	}
	if n := js(t, p.Notes); !strings.HasPrefix(n, `["no inverse: auto changes the control state and is not restored automatically", "station audit: `) {
		t.Errorf("notes = %s", n)
	}
}

// A client with no registry channel cannot read the flags: unknown, never a guess.
func TestTheAuditExpectationIsUnknownWithoutARegistryChannel(t *testing.T) {
	c := &loads{nodes: obj(boolWritable, obj("", obj("h", "5", "t", "control:BooleanWritable")))}
	p, err := writeops.InvokeAction.Plan(c, obj("ord", boolWritable, "action", "auto"))
	if err != nil {
		t.Fatal(err)
	}
	if got := get(p.ReplyKeys, "station_audit_expected"); got != "unknown" {
		t.Errorf("station_audit_expected = %v", got)
	}
}
