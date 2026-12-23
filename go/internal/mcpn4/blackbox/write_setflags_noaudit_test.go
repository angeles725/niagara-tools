package blackbox

// n4_set_flags and the no-audit flag (A): refused at the dry run, before any token, unless the call
// passes allow_no_audit=true (#1187).

import (
	"fmt"
	"strings"
	"testing"
)

const noAuditNeedles = "refusing to add the no-audit flag (A)"

func TestSetFlagsRefusesNoAuditBeforeAnyTokenAndTouchesNothing(t *testing.T) {
	t.Parallel()
	for _, args := range []Args{{"flags": "hA"}, {"add": "A"}} {
		f := newFlagsRig(t, "h")
		text := f.Srv.Err("n4_set_flags", f.edit(args))
		for _, needle := range []string{noAuditNeedles, "allow_no_audit=true", "audit trail", "AuditHistory"} {
			if !strings.Contains(text, needle) {
				t.Errorf("%v: refusal lacks %q: %s", args, needle, text)
			}
		}
		f.untouched(t, "h")
	}
}

func TestSetFlagsAddsNoAuditWithAllowNoAuditAndRollbackRestoresIt(t *testing.T) {
	t.Parallel()
	f := newFlagsRig(t, "h")
	plan := planOf(f.Srv.Dry("n4_set_flags", f.edit(Args{"add": "A", "allow_no_audit": true})))
	if !same(plan["ops"], []any{f.op("hA")}) || !same(plan["inverse"], []any{f.op("h")}) {
		t.Errorf("plan = %v", plan)
	}
	if notes := fmt.Sprint(plan["notes"]); !strings.Contains(notes, "not be recorded in AuditHistory") {
		t.Errorf("notes lack the audit note: %s", notes)
	}
	out := f.Srv.RunWrite("n4_set_flags", f.edit(Args{"add": "A", "allow_no_audit": true}))
	if out["verdict"] != "verified" || f.flags() != "hA" {
		t.Errorf("out = %v, flags %q", out, f.flags())
	}
	// remove A is never gated
	rm := f.Srv.RunWrite("n4_set_flags", f.edit(Args{"remove": "A"}))
	if rm["verdict"] != "verified" || f.flags() != "h" {
		t.Errorf("remove: %v, flags %q", rm, f.flags())
	}
}

// The rollback that puts back an A the slot had is allowed, and its plan carries the same note.
func TestRollbackThatRestoresNoAuditIsAllowedAndNotesIt(t *testing.T) {
	t.Parallel()
	f := newFlagsRig(t, "hA")
	out := f.Srv.RunWrite("n4_set_flags", f.edit(Args{"remove": "A"}))
	reply := f.Srv.Dry("n4_rollback", Args{"batch_id": out["batch_id"]})
	p := planOf(reply)
	if !same(p["ops"], []any{f.op("hA")}) {
		t.Errorf("rollback ops = %v", p["ops"])
	}
	if notes := fmt.Sprint(p["notes"]); !strings.Contains(notes, "not be recorded in AuditHistory") {
		t.Errorf("rollback notes lack the audit note: %s", notes)
	}
	back := f.Srv.OK("n4_rollback", Execute(Args{"batch_id": out["batch_id"]}, reply["confirmation_token"]))
	if back["verdict"] != "verified" || f.flags() != "hA" {
		t.Errorf("back = %v, flags %q", back, f.flags())
	}
}
