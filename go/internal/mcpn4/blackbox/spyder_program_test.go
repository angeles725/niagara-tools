package blackbox

// n4_spyder_program (#817, retro mcpn4-spyder-commissioning-over-box delta 2): the recipe proven live
// on three PUB1012S, set each BACnet object's objectName, compile, spyderDownload, as one dry run
// and one token. It never renames a BacnetNIFolder slot: live that made the compiler fail with its
// message lost. The copy and delete steps of the retro are not part of this tool.

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestSpyderProgramPlansTheRecipeUnderOneToken(t *testing.T) {
	t.Parallel()
	p := newProgRig(t, true)
	plan := p.Srv.Dry(programTool, progArgs)
	if tok, _ := plan["confirmation_token"].(string); tok == "" {
		t.Fatalf("no token: %v", plan)
	}
	ops := objects(Dig(plan, "plan", "ops"))
	if len(ops) != 3 {
		t.Fatalf("ops = %v", ops)
	}
	for i, slot := range []string{"COMP1_A", "RA_T"} {
		if ops[i]["nm"] != "s" || ops[i]["n"] != "objectName" || Dig(ops[i], "b", "t") != "baja:String" {
			t.Errorf("op %d = %v", i, ops[i])
		}
		if Dig(ops[i], "b", "v") != map[string]string{"COMP1_A": "COMP_A", "RA_T": "RA_TEMP"}[slot] {
			t.Errorf("op %d value = %v", i, ops[i])
		}
	}
	if Dig(ops[2], "arg", "a") != "compile" || Dig(ops[2], "arg", "h") != p.sp {
		t.Errorf("compile op = %v", ops[2])
	}
	steps := objects(Dig(plan, "plan", "follow_up"))
	if len(steps) != 1 || steps[0]["action"] != "spyderDownload" || steps[0]["arg"] != "full" {
		t.Errorf("follow_up = %v", steps)
	}
	inverse := objects(Dig(plan, "plan", "inverse"))
	if len(inverse) != 2 || inverse[0]["n"] != "objectName" || Dig(inverse[0], "b", "v") != "RA_T" || Dig(inverse[1], "b", "v") != "COMP1_A" {
		t.Errorf("inverse = %v", Dig(plan, "plan", "inverse"))
	}
	notes := pyjsonText(Dig(plan, "plan", "notes"))
	for _, want := range []string{"never renames a BacnetNIFolder slot", "restarts the controller", "no inverse"} {
		if !strings.Contains(notes, want) {
			t.Errorf("notes lack %q: %s", want, notes)
		}
	}
	for _, op := range ops { // only objectName sets and the compile: no rename op of any kind
		if op["nm"] != "s" && op["ssc"] != "invokeAction" {
			t.Errorf("unexpected op %v", op)
		}
	}
	if len(p.inv.get()) != 0 || len(p.Lines("journal.jsonl")) != 0 || p.objectName("COMP1_A") != "COMP1_A" {
		t.Errorf("the dry run changed the station or the journal")
	}
}

func TestSpyderProgramExecutesAndReadsEveryStepBack(t *testing.T) {
	t.Parallel()
	for _, nested := range []bool{true, false} {
		p := newProgRig(t, nested)
		out := p.Srv.RunWrite(programTool, progArgs)
		if out["verdict"] != "verified" {
			t.Fatalf("nested %v: out = %v", nested, out)
		}
		if p.objectName("COMP1_A") != "COMP_A" || p.objectName("RA_T") != "RA_TEMP" {
			t.Errorf("objectNames = %v %v", p.objectName("COMP1_A"), p.objectName("RA_T"))
		}
		if got := p.actions(); !reflect.DeepEqual(got, [][2]string{{"compile", p.sp}, {"spyderDownload", p.sp}}) {
			t.Errorf("invoked %v", got)
		}
		for path, want := range map[string]any{"compile.job_state": "success", "download.job_state": "success",
			"object_names.0.slot": "COMP1_A", "object_names.0.observed": "COMP_A", "object_names.1.observed": "RA_TEMP"} {
			if got := Dig(out["observed"], strings.Split(path, ".")...); got != want && !digIndex(out["observed"], path, want) {
				t.Errorf("observed %s = %v, want %v", path, got, want)
			}
		}
		if got := phases(p.Rig); !reflect.DeepEqual(got, []any{"intent", "component-intent", "result"}) {
			t.Errorf("journal phases = %v", got)
		}
	}
}

// A compile that fails stops the plan: the download is never sent, and the read-back says so.
func TestSpyderProgramSendsNoDownloadAfterAFailedCompile(t *testing.T) {
	t.Parallel()
	p := newProgRig(t, true)
	p.compile = "failed"
	out := p.Srv.RunWrite(programTool, progArgs)
	if out["verdict"] != "mismatch" {
		t.Fatalf("out = %v", out)
	}
	if got := p.actions(); !reflect.DeepEqual(got, [][2]string{{"compile", p.sp}}) {
		t.Errorf("invoked %v", got)
	}
	if Dig(out["observed"], "download", "sent") != false || !strings.Contains(pyjsonText(Dig(out["observed"], "download", "reason")), "compile") {
		t.Errorf("observed = %v", out["observed"])
	}
}

// Without download the plan stops after the compile: nothing reaches the controller.
func TestSpyderProgramWithoutDownloadStopsAfterTheCompile(t *testing.T) {
	t.Parallel()
	p := newProgRig(t, true)
	args := withArgs(progArgs, Args{})
	delete(args, "download")
	plan := p.Srv.Dry(programTool, args)
	if len(objects(Dig(plan, "plan", "follow_up"))) != 0 {
		t.Errorf("plan = %v", plan["plan"])
	}
	if out := p.Srv.RunWrite(programTool, args); out["verdict"] != "verified" || !slices.Equal(invokedNames(p), []string{"compile"}) {
		t.Errorf("out = %v invoked %v", out, p.inv.get())
	}
}

func invokedNames(p *progRig) (out []string) {
	for _, i := range p.actions() {
		out = append(out, i[0])
	}
	return out
}

// digIndex reads a path whose segments may be list indexes ("object_names.0.slot").
func digIndex(v any, path string, want any) bool {
	for _, seg := range strings.Split(path, ".") {
		switch x := v.(type) {
		case map[string]any:
			v = x[seg]
		case []any:
			i := int(seg[0] - '0')
			if i >= len(x) {
				return false
			}
			v = x[i]
		default:
			return false
		}
	}
	return v == want
}

// Every refusal comes at the dry run, before a token: nothing is sent or journaled.
func TestSpyderProgramRefusalsComeBeforeAnyToken(t *testing.T) {
	t.Parallel()
	p := newProgRig(t, true)
	pair := func(slot, name string) map[string]any { return map[string]any{"slot": slot, "name": name} }
	for _, tc := range []struct {
		name string
		args Args
		want string
	}{
		{"an unknown slot", withArgs(progArgs, Args{"object_names": []any{pair("NOPE", "X")}}), "NOPE"},
		{"an unchanged name", withArgs(progArgs, Args{"object_names": []any{pair("COMP1_A", "COMP1_A")}}), "already"},
		{"a name another object holds", withArgs(progArgs, Args{"object_names": []any{pair("COMP1_A", "RA_T")}}), "RA_T"},
		{"the same slot twice", withArgs(progArgs, Args{"object_names": []any{pair("COMP1_A", "A"), pair("COMP1_A", "B")}}), "twice"},
		{"an empty name", withArgs(progArgs, Args{"object_names": []any{pair("COMP1_A", "")}}), "name"},
		{"nothing to do", Args{"ord": progOrd}, "nothing to do"},
		{"a non-Spyder", withArgs(progArgs, Args{"ord": Folder}), "honeywellBacnetSpyder:BacnetSpyder"},
	} {
		if text := p.Srv.Err(programTool, tc.args); !strings.Contains(text, tc.want) {
			t.Errorf("%s: refusal = %s, want %q", tc.name, text, tc.want)
		}
	}
	if len(p.inv.get()) != 0 || len(p.Lines("journal.jsonl")) != 0 || p.objectName("COMP1_A") != "COMP1_A" {
		t.Errorf("a refusal sent something: %v", p.inv.get())
	}
}

// The schema has no key to rename a slot: an item that tries one is refused by the server before
// the tool runs (the tool's own check of the same is in writeops).
func TestSpyderProgramHasNoWayToRenameASlot(t *testing.T) {
	t.Parallel()
	p := newProgRig(t, true)
	item := map[string]any{"slot": "COMP1_A", "name": "COMP_A", "new_slot": "COMP_A"}
	if code := p.Srv.CallError(programTool, withArgs(progArgs, Args{"object_names": []any{item}})); code != -32602 {
		t.Errorf("code = %d", code)
	}
	if len(p.inv.get()) != 0 || len(p.Lines("journal.jsonl")) != 0 || p.objectName("COMP1_A") != "COMP1_A" {
		t.Errorf("a refusal sent something: %v", p.inv.get())
	}
}

// A Spyder whose ControlProgram is not loaded is refused with the way to load it.
func TestSpyderProgramNeedsALoadedProgram(t *testing.T) {
	t.Parallel()
	r := verifiedRig(t)
	r.Add("3", "Sp", spyderType)
	text := r.Srv.Err(programTool, progArgs)
	if !strings.Contains(text, "loadControlProgram") {
		t.Errorf("refusal = %s", text)
	}
}

// n4_rollback of a program batch restores the previous objectNames in the station (the inverse);
// the compile and the download are not undone.
func TestSpyderProgramRollbackRestoresTheObjectNames(t *testing.T) {
	t.Parallel()
	p := newProgRig(t, true)
	out := p.Srv.RunWrite(programTool, progArgs)
	back := p.Srv.RunWrite("n4_rollback", Args{"batch_id": out["batch_id"]})
	if back["verdict"] != "verified" || p.objectName("COMP1_A") != "COMP1_A" || p.objectName("RA_T") != "RA_T" {
		t.Errorf("back = %v, names %v %v", back, p.objectName("COMP1_A"), p.objectName("RA_T"))
	}
}
