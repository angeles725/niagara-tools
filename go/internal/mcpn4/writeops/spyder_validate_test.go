package writeops_test

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

// vStation is a Spyder 2012 with its error slots and a validation job in state; readLog answers log.
func vStation(state, log, validate string) *asks {
	spyder := bacnetNet + "/$32012"
	return &asks{loads: loads{nodes: obj(
		spyder, obj("", obj("h", "3e50d", "t", "honeywellBacnetSpyder:BacnetSpyder"),
			"validateStatus", obj("t", "baja:Integer", "v", validate),
			"compileStatusFlag", obj("t", "baja:Integer", "v", "0"),
			"deviceStatus", obj("t", "baja:Integer", "v", "1")),
		dlJob, obj("", obj("h", "j4", "t", "honeywellSpyderTool:ValidationJob"), "jobState", obj("t", "baja:JobState", "v", state)),
	)}, online: obj("t", "baja:String", "v", log)}
}

// Retro R4 delta R5 (#886): validate is BBacnetSpyder.validate(BSpyderValidationParameters), whose
// struct has generateWarnings (default true) and updateLogger (default false), and returns the
// ORD of a BValidationJob (BSpyderValidateUtility.doValidate). Nothing reaches the controller.
func TestSpyderValidatePlansTheValidationJob(t *testing.T) {
	c := vStation("success", "", "0")
	args := obj("ord", bacnetNet+"/$32012", "action", "validate")
	p, err := writeops.InvokeAction.PlanWith(c, args, clock(), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"ssc": "invokeAction", "arg": {"h": "3e50d", "a": "validate", "b": {"nm": "p", "t": "honeywellSpyderTool:SpyderValidationParameters", "s": [{"nm": "p", "n": "generateWarnings", "t": "baja:Boolean", "v": "true"}, {"nm": "p", "n": "updateLogger", "t": "baja:Boolean", "v": "false"}]}}}`
	if got := js(t, p.Ops[0]); got != want {
		t.Errorf("op = %s", got)
	}
	if got := js(t, p.Inverse); got != "[]" {
		t.Errorf("inverse = %s", got)
	}
	if notes := js(t, p.Notes); !strings.Contains(notes, "no inverse") || !strings.Contains(notes, "nothing reaches the controller") {
		t.Errorf("notes = %s", notes)
	}
}

// validate takes no arg and needs a Spyder; any other action name stays refused.
func TestSpyderValidateRefusals(t *testing.T) {
	c := vStation("success", "", "0")
	if _, err := writeops.InvokeAction.PlanWith(c, obj("ord", bacnetNet+"/$32012", "action", "validate", "arg", "x"), clock(), nil); err == nil ||
		err.Error() != "action 'validate' takes no arg" {
		t.Errorf("arg: err = %v", err)
	}
	other := &loads{nodes: obj(bacnetNet+"/Dev", obj("", obj("h", "d", "t", "bacnet:BacnetDevice")))}
	if _, err := writeops.InvokeAction.PlanWith(other, obj("ord", bacnetNet+"/Dev", "action", "validate"), clock(), nil); err == nil ||
		!strings.Contains(err.Error(), "honeywellBacnetSpyder:BacnetSpyder") {
		t.Errorf("non-Spyder: err = %v", err)
	}
}

// batchDownload (void, no job ORD, and no in-progress or pre-download check, BBacnetSpyder.java:1539)
// stays refused, and the refusal says why and names spyderDownload.
func TestBatchDownloadStaysRefusedAndSaysWhy(t *testing.T) {
	c := vStation("success", "", "0")
	_, err := writeops.InvokeAction.PlanWith(c, obj("ord", bacnetNet+"/$32012", "action", "batchDownload", "arg", "full"), clock(), nil)
	if err == nil || !strings.Contains(err.Error(), "is not allowed in this version") || !strings.Contains(err.Error(), "returns no job") ||
		!strings.Contains(err.Error(), "use spyderDownload") {
		t.Errorf("err = %v", err)
	}
}

// The read-back waits for the job, returns its log and reads validateStatus, compileStatusFlag and
// deviceStatus (the slots the issue names) as the station gives them.
func TestSpyderValidateReadsTheJobAndTheSlotsBack(t *testing.T) {
	log := "Message|t|Validation started|\nSuccess|t|Job Success|\n"
	args := obj("ord", bacnetNet+"/$32012", "action", "validate")
	reply := obj("t", "baja:Ord", "v", "slot:/Services/JobService/SpyderDownloadJob4")
	for state, verdict := range map[string]string{"success": "verified", "failed": "mismatch", "running": "unverified"} {
		c := vStation(state, log, "1")
		p, err := writeops.InvokeAction.PlanWith(c, args, clock(), nil)
		if err != nil {
			t.Fatal(err)
		}
		requested, _, observed, v, err := writeops.InvokeAction.Readback(c, args, p, []any{reply}, nil)
		if err != nil || v != verdict {
			t.Errorf("%s: verdict %q err %v", state, v, err)
			continue
		}
		if got := js(t, requested); got != `{"action": "validate"}` {
			t.Errorf("%s: requested = %s", state, got)
		}
		got := js(t, observed)
		for _, want := range []string{`"job_state": "` + state + `"`, `"Validation started"`,
			`"spyder_state": {"validateStatus": "1", "compileStatusFlag": "0", "deviceStatus": "1"}`} {
			if !strings.Contains(got, want) {
				t.Errorf("%s: missing %s in %s", state, want, got)
			}
		}
	}
}

// A validation that failed with hasErrors says the validation lines are in the job log.
func TestAFailedValidationPointsAtItsLog(t *testing.T) {
	c := vStation("failed", "Failed|t|Validation failed|\n", "2")
	c.loads.nodes.Set(dlJob, obj("", obj("h", "j4", "t", "honeywellSpyderTool:ValidationJob"),
		"jobState", obj("t", "baja:JobState", "v", "failed"), "hasErrors", obj("t", "baja:Boolean", "v", "true")))
	args := obj("ord", bacnetNet+"/$32012", "action", "validate")
	p, _ := writeops.InvokeAction.PlanWith(c, args, clock(), nil)
	_, _, observed, v, _ := writeops.InvokeAction.Readback(c, args, p, []any{obj("v", "slot:/Services/JobService/SpyderDownloadJob4")}, nil)
	if got := js(t, observed); v != "mismatch" || !strings.Contains(got, `"cause": "validation failed`) {
		t.Errorf("verdict %q observed %s", v, got)
	}
}
