package plan_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

// refusedUnjournaled checks a call that stopped before its intent: the reply, one audit error
// line with reason, no journal and nothing sent.
func refusedUnjournaled(t *testing.T, r *rig, reply, reason string) {
	t.Helper()
	text, isErr, _ := r.call(t, "n4_set_slot", setArgs())
	audit := r.lines(t, "audit.jsonl")
	if !isErr || text != reply ||
		len(audit) != 1 || get(audit[0], "outcome") != "error" || get(audit[0], "reason") != reason {
		t.Fatalf("%s %v %s", text, isErr, pyjson.Repr(audit))
	}
	if _, err := os.Stat(filepath.Join(r.dir, "journal.jsonl")); !os.IsNotExist(err) || len(r.st.sent) != 0 {
		t.Fatalf("journal %v, sent %d", err, len(r.st.sent))
	}
}

func TestAStationClientThatCannotWriteIsRefusedBeforeThePlan(t *testing.T) {
	r := newRig(t)
	r.ctx.Session = session.NewSession(struct{ session.Client }{r.st}, "FakeStation", "http://fake.invalid", "2", "4.14.0.162", "")
	refusedUnjournaled(t, r, "internal error (AttributeError)", "AttributeError: the station client cannot write")
}

func TestAPlanThatCannotBeHashedIsRefusedUnjournaled(t *testing.T) {
	r := newRig(t)
	impl := writeops.SetSlot
	impl.PlanWith = nil
	impl.Plan = func(plan.Client, *pyjson.Object) (*plan.Planned, error) {
		return &plan.Planned{Inverse: []any{struct{}{}}}, nil
	}
	panicked(r, impl)
	_, _, hashErr := plan.Hashed("n4_set_slot", &plan.Planned{Inverse: []any{struct{}{}}}, r.ctx.Session)
	if hashErr == nil {
		t.Fatal("the plan hashes")
	}
	refusedUnjournaled(t, r, "internal error (Exception)", plan.PyType(hashErr)+": "+plan.PyStr(hashErr))
}
