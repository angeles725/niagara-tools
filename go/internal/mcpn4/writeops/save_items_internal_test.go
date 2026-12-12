package writeops

// #1310: the items of the save job. A save can end with the job in state success while one of its
// steps (an encoding, the rename) failed: those failures are items of the job's log only.

import (
	"errors"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

const (
	logClean  = "Message|t|Saving the station|\nMessage|t|Renamed config.bog.working|\nSuccess|t|Job Success|\n"
	logFailed = "Message|t|Saving the station|\nFailed|t|Rename of config.bog.working failed|\nSuccess|t|Job Success|\n"
	jobTime   = "2026-11-17T09:00:00.000-06:00"
)

func (s *saveStation) readLog(h string) (any, error) {
	if s.logErr != nil {
		return nil, s.logErr
	}
	return obj("t", "baja:String", "v", s.logs[h]), nil
}

// newJob makes the station's save job appear on the save, in state with its log.
func (r *srig) newJob(state, log string) {
	js := r.jobService()
	r.st.logs = map[string]string{}
	r.st.onSave = func() { r.st.logs[r.saveJob(js, "StationSaveJob1", state, jobTime).h] = log }
}

func TestASuccessfulJobWithAFailedItemIsNotPersisted(t *testing.T) {
	r := newSRig(t, "")
	r.newJob("success", logFailed)
	out := r.save(t)
	ev := evidenceOf(t, out)
	want := "[{'title': 'Rename of config.bog.working failed', 'state': 'Failed'}]"
	if get(out, "persisted") != false || get(out, "verdict") != "mismatch" || pyjson.Repr(get(ev, "failed_steps")) != want {
		t.Fatal(pyjson.Repr(out))
	}
	if hint, _ := get(ev, "hint").(string); !strings.Contains(hint, "ended success but 1 of its steps failed") {
		t.Errorf("hint %q", hint)
	}
	if get(get(ev, "job").(*pyjson.Object), "jobState") != "success" {
		t.Errorf("evidence %s", pyjson.Repr(ev))
	}
}

func TestASuccessfulJobWithAllItemsFineIsUnchanged(t *testing.T) {
	r := newSRig(t, "")
	r.newJob("success", logClean)
	out := r.save(t)
	ev := evidenceOf(t, out)
	if get(out, "persisted") != true || get(out, "verdict") != "verified" ||
		strings.Join(ev.Keys(), ",") != "route,ord,jobs_before,job" {
		t.Fatal(pyjson.Repr(out))
	}
}

func TestAJobWhoseLogCannotBeReadIsUnknownWithTheReason(t *testing.T) {
	r := newSRig(t, "")
	r.newJob("success", logClean)
	r.st.logErr = errors.New("permission denied")
	out := r.save(t)
	hint, _ := get(evidenceOf(t, out), "hint").(string)
	if get(out, "persisted") != "unknown" || get(out, "verdict") != "unverified" ||
		!strings.Contains(hint, "its log could not be read (permission denied)") {
		t.Fatal(pyjson.Repr(out))
	}
}

// A job that ended failed keeps its verdict and names the steps that failed.
func TestAFailedJobNamesItsFailedSteps(t *testing.T) {
	r := newSRig(t, "")
	r.newJob("failed", logFailed)
	out := r.save(t)
	if get(out, "persisted") != false || get(out, "verdict") != "mismatch" ||
		pyjson.Repr(get(evidenceOf(t, out), "failed_steps")) != "[{'title': 'Rename of config.bog.working failed', 'state': 'Failed'}]" {
		t.Fatal(pyjson.Repr(out))
	}
}

// With a station home the file check stays and the job's items are read as well.
func TestAChangedConfigBogWithAFailedJobItemIsNotPersisted(t *testing.T) {
	r := newSRig(t, "bog")
	r.newJob("success", logFailed)
	out := r.save(t)
	ev := evidenceOf(t, out)
	if get(out, "persisted") != false || get(out, "verdict") != "mismatch" || get(ev, "failed_steps") == nil ||
		get(ev, "after") == nil || get(ev, "path") != r.st.bog {
		t.Fatal(pyjson.Repr(out))
	}
}

func TestAChangedConfigBogWithACleanJobIsUnchanged(t *testing.T) {
	r := newSRig(t, "bog")
	r.newJob("success", logClean)
	out := r.save(t)
	if get(out, "persisted") != true || get(out, "verdict") != "verified" || evidenceOf(t, out).Len() != 3 || r.sleeps != 0 {
		t.Fatal(pyjson.Repr(out))
	}
}

func TestAChangedConfigBogWithAnUnreadableJobLogIsUnknown(t *testing.T) {
	r := newSRig(t, "bog")
	r.newJob("success", logClean)
	r.st.logErr = errors.New("permission denied")
	out := r.save(t)
	hint, _ := get(evidenceOf(t, out), "hint").(string)
	if get(out, "persisted") != "unknown" || get(out, "verdict") != "unverified" || !strings.Contains(hint, "permission denied") {
		t.Fatal(pyjson.Repr(out))
	}
}
