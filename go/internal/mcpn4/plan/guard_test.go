package plan_test

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

// Clearing a text tag named like a password: the op writes no secret, the inverse would write the old one back.
func TestAnInverseThatWouldSetASecretSlotIsRefused(t *testing.T) {
	set := func(v string) any {
		return node("nm", "s", "h", "11", "n", "x$3apassword", "b", node("nm", "p", "t", "baja:String", "v", v))
	}
	r := newRig(t)
	impl := writeops.SetSlot
	impl.PlanWith = nil
	impl.Plan = func(plan.Client, *pyjson.Object) (*plan.Planned, error) {
		return &plan.Planned{Ops: []any{set("")}, Inverse: []any{set("FAKE-old")}, Targets: node(sp, "11")}, nil
	}
	engine := &plan.Engine{Ctx: r.ctx, State: r.state}
	r.srv.Handlers["n4_set_slot"] = engine.Handler("n4_set_slot", impl)

	text, isErr, _ := r.call(t, "n4_set_slot", setArgs())

	if !isErr || !strings.Contains(text, "holds a secret") || strings.Contains(text, "FAKE-") {
		t.Fatalf("err %v: %s", isErr, text)
	}
	if len(r.st.sent) != 0 || len(r.lines(t, "journal.jsonl")) != 0 {
		t.Fatalf("sent %v journal %v", r.st.sent, r.lines(t, "journal.jsonl"))
	}
}
