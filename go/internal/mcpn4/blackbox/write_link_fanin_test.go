package blackbox

// n4_create_link when the station refuses a second link into a slot (issue #1345): the reply
// names the Fan In flag and n4_set_flags, from the flags the target slot holds now.

import (
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const alreadyLinkedText = "Could not create link: Target property is already linked."

var alreadyLinked = []any{map[string]any{"v": false, "r": alreadyLinkedText, "s": nil}}

// fanInRig is linkRig whose target holds the dynamic slot in10 with the given flags; typ is the
// target's type ("" for a NumericConst).
func fanInRig(t *testing.T, typ, flags string) (r *Rig, tgt Component, args Args) {
	r, _, _, args = linkRig(t)
	tgt = r.Add("3", "Tgt2", typ)
	args["target_ord"] = Folder + "/" + tgt.Name
	r.Set(tgt.Handle, "in10", map[string]any{"nm": "p", "t": "baja:Double", "v": "1.0"})
	r.Station.Do(func(st *boxstation.Station) { st.ByHandle(tgt.Handle).Child("in10").Flags = flags })
	return r, tgt, args
}

func hintOf(out map[string]any) string {
	s, _ := Dig(out, "observed", "hint").(string)
	return s
}

func TestAnAlreadyLinkedRefusalWithoutFanInNamesTheFlagAndSetFlags(t *testing.T) {
	t.Parallel()
	r, tgt, args := fanInRig(t, "", "sL")
	r.Station.SetFaults(replyWith(alreadyLinked))
	out := r.Srv.RunWrite("n4_create_link", args)
	hint := hintOf(out)
	for _, want := range []string{`"sL"`, "no Fan In flag (f)", "set the Fan In flag (`f`) with `n4_set_flags`",
		"holds the value of the last source that changed", "removing one link resets it"} {
		if !strings.Contains(hint, want) {
			t.Errorf("hint lacks %q: %q", want, hint)
		}
	}
	if Dig(out, "observed", "target_flags") != "sL" || Dig(out, "observed", "fan_in") != false {
		t.Errorf("observed = %v", out["observed"])
	}
	if out["verdict"] != "failed" || Dig(out, "accepted", "r") != alreadyLinkedText ||
		!reflect.DeepEqual(out["inverse"], []any{}) || hasChild(r, tgt.Handle, "Link") {
		t.Errorf("out = %v", out)
	}
	if lines := r.Lines("journal.jsonl"); len(lines) != 2 || lines[1]["verdict"] != "failed" ||
		!reflect.DeepEqual(lines[1]["inverse"], []any{}) {
		t.Errorf("journal = %v", lines)
	}
}

func TestAnAlreadyLinkedRefusalWithFanInSaysAnotherCauseAndQuotesTheStation(t *testing.T) {
	t.Parallel()
	r, _, args := fanInRig(t, "", "sfL")
	r.Station.SetFaults(replyWith(alreadyLinked))
	out := r.Srv.RunWrite("n4_create_link", args)
	hint := hintOf(out)
	if !strings.Contains(hint, "already has the Fan In flag (f)") || !strings.Contains(hint, "another cause") ||
		!strings.Contains(hint, alreadyLinkedText) || strings.Contains(hint, "set the Fan In flag") {
		t.Errorf("hint = %q", hint)
	}
	if Dig(out, "observed", "target_flags") != "sfL" || Dig(out, "observed", "fan_in") != true ||
		out["verdict"] != "failed" || Dig(out, "accepted", "r") != alreadyLinkedText {
		t.Errorf("out = %v", out)
	}
}

// Whether f lifts the refusal on a writable's inN was not tried (issue #1345): the hint gives the
// flags and does not tell the caller to set f.
func TestAnAlreadyLinkedRefusalOnAWritableInputDoesNotPromiseFanIn(t *testing.T) {
	t.Parallel()
	r, _, args := fanInRig(t, "control:NumericWritable", "")
	r.Station.SetFaults(replyWith(alreadyLinked))
	out := r.Srv.RunWrite("n4_create_link", args)
	hint := hintOf(out)
	if !strings.Contains(hint, "not tried on a writable") || strings.Contains(hint, "set the Fan In flag") ||
		!strings.Contains(hint, alreadyLinkedText) || Dig(out, "observed", "target_flags") != "" {
		t.Errorf("hint = %q, out = %v", hint, out)
	}
	if out["verdict"] != "failed" || Dig(out, "accepted", "r") != alreadyLinkedText {
		t.Errorf("out = %v", out)
	}
}

func TestOtherRefusalsAndAcceptedLinksCarryNoFanInHint(t *testing.T) {
	t.Parallel()
	r, _, _, args := linkRig(t)
	r.Station.SetFaults(replyWith(refusedLink))
	out := r.Srv.RunWrite("n4_create_link", args)
	if _, has := out["observed"]; out["verdict"] != "failed" || (has && out["observed"] != nil) {
		t.Errorf("other refusal: out = %v", out)
	}
	r2, _, _, args2 := linkRig(t)
	ok := r2.Srv.RunWrite("n4_create_link", args2)
	if got := ok["observed"].(map[string]any); ok["verdict"] != "verified" || got["hint"] != nil {
		t.Errorf("accepted: out = %v", ok)
	}
}

func TestADryRunOfALinkIntoALinkedSlotIsUnchanged(t *testing.T) {
	t.Parallel()
	r, _, args := fanInRig(t, "", "sL")
	r.Station.SetFaults(replyWith(alreadyLinked))
	plan := r.Srv.Dry("n4_create_link", args)
	if got := strings.Join(notesOf(plan), "|"); strings.Contains(got, "Fan In") || strings.Contains(got, "n4_set_flags") {
		t.Errorf("plan = %v", plan)
	}
}

func notesOf(plan map[string]any) (out []string) {
	for _, n := range Dig(plan, "plan", "notes").([]any) {
		out = append(out, n.(string))
	}
	return out
}

func TestABatchEntryRefusedAsAlreadyLinkedCarriesTheHint(t *testing.T) {
	t.Parallel()
	r, _, args := fanInRig(t, "", "sL")
	r.Station.SetFaults(replyWith(alreadyLinked))
	out := r.Srv.RunWrite("n4_create_link", Args{"links": []any{map[string]any{
		"source_ord": args["source_ord"], "source_slot": "out", "target_ord": args["target_ord"], "target_slot": "in10"}}})
	entry := Dig(out, "observed").([]any)[0].(map[string]any)
	hint, _ := Dig(entry, "observed", "hint").(string)
	if entry["verdict"] != "failed" || !strings.Contains(hint, "set the Fan In flag (`f`) with `n4_set_flags`") {
		t.Errorf("out = %v", out)
	}
}
