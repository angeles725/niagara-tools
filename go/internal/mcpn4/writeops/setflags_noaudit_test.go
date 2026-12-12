package writeops_test

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

// The no-audit flag (A) takes a slot out of the station's audit trail: n4_set_flags refuses to add
// it unless the call passes allow_no_audit=true (#1187).

// noAuditRefusal is what a dry run says when it refuses to add A to note (flags "h").
const noAuditRefusal = "refusing to add the no-audit flag (A) to slot 'note' on " + ext + ": a slot with that flag " +
	"leaves the station's audit trail, so writes to it and invocations of it are not recorded in AuditHistory, " +
	"whoever the user is; pass allow_no_audit=true to accept that"

// noAuditNote is the plan note of a call that is allowed to add A.
const noAuditNote = "slot 'note' on " + ext + " leaves the audit trail (flag A, no-audit): writes to it and " +
	"invocations of it will not be recorded in AuditHistory"

func noAuditRig(t *testing.T, current string) *typed {
	return newTyped(t, extNodes("note", obj("nm", "p", "t", "baja:String", "v", "x", "f", current)))
}

func noAuditArgs(edit ...any) *pyjson.Object {
	return obj(append([]any{"ord", ext, "slot", "note"}, edit...)...)
}

func noAuditPlan(t *testing.T, c plan.Client, args *pyjson.Object) (*plan.Planned, error) {
	t.Helper()
	return writeops.SetFlags.Plan(c, args)
}

func TestSetFlagsRefusesToAddNoAuditWithoutAllowNoAudit(t *testing.T) {
	for _, tc := range []struct {
		name string
		args *pyjson.Object
	}{
		{"flags gains A", noAuditArgs("flags", "hA")},
		{"add A", noAuditArgs("add", "A")},
		{"add A, remove another letter", noAuditArgs("add", "A", "remove", "h")},
		{"allow_no_audit false", noAuditArgs("add", "A", "allow_no_audit", false)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := noAuditPlan(t, noAuditRig(t, "h"), tc.args)
			if err == nil {
				t.Fatalf("planned %s, want a refusal", js(t, p.Ops))
			}
			if err.Error() != noAuditRefusal {
				t.Errorf("refusal\n got  %s\n want %s", err.Error(), noAuditRefusal)
			}
		})
	}
}

func TestSetFlagsPlansTheNoAuditFlagWithAllowNoAuditAndNotesIt(t *testing.T) {
	for _, tc := range []struct {
		name string
		args *pyjson.Object
		op   string
	}{
		{"flags", noAuditArgs("flags", "hA", "allow_no_audit", true), `{"nm": "f", "h": "42", "n": "note", "f": "hA"}`},
		{"add", noAuditArgs("add", "A", "allow_no_audit", true), `{"nm": "f", "h": "42", "n": "note", "f": "hA"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := noAuditPlan(t, noAuditRig(t, "h"), tc.args)
			if err != nil {
				t.Fatalf("plan: %v", err)
			}
			if got := js(t, p.Ops[0]); got != tc.op {
				t.Errorf("op = %s", got)
			}
			if got := js(t, p.Inverse[0]); got != `{"nm": "f", "h": "42", "n": "note", "f": "h"}` {
				t.Errorf("inverse = %s", got)
			}
			want := js(t, []any{flagsRigNote("note", `"h" (h hidden)`, `"hA" (h hidden, A no-audit)`), noAuditNote})
			if got := js(t, p.Notes); got != want {
				t.Errorf("notes\n got  %s\n want %s", got, want)
			}
		})
	}
}

// Removing A is never gated, and a set that already holds A and keeps it needs no flag: neither
// leaves the audit trail by this call, so no note either.
func TestSetFlagsDoesNotGateRemovingNoAuditOrKeepingIt(t *testing.T) {
	for _, tc := range []struct {
		name, current string
		args          *pyjson.Object
		op            string
	}{
		{"remove A", "hA", noAuditArgs("remove", "A"), "h"},
		{"flags without A", "hA", noAuditArgs("flags", "h"), "h"},
		{"flags keeps A", "hA", noAuditArgs("flags", "A"), "A"},
		{"add another letter, A kept", "hA", noAuditArgs("add", "o"), "hoA"},
		{"add A on a slot that has it, with another letter", "hA", noAuditArgs("add", "Ao"), "hoA"},
		{"an unrelated edit", "h", noAuditArgs("add", "o"), "ho"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := noAuditPlan(t, noAuditRig(t, tc.current), tc.args)
			if err != nil {
				t.Fatalf("plan: %v", err)
			}
			if got := js(t, p.Ops[0]); got != `{"nm": "f", "h": "42", "n": "note", "f": "`+tc.op+`"}` {
				t.Errorf("op = %s", got)
			}
			if len(p.Notes) != 1 {
				t.Errorf("notes = %s", js(t, p.Notes))
			}
		})
	}
}

// allow_no_audit is read as a flag the way the other allow_* arguments are: any truthy value.
func TestSetFlagsReadsAnyTruthyAllowNoAudit(t *testing.T) {
	p, err := noAuditPlan(t, noAuditRig(t, "h"), noAuditArgs("add", "A", "allow_no_audit", "true"))
	if err != nil || len(p.Notes) != 2 {
		t.Errorf("a truthy allow_no_audit: err %v", err)
	}
}
