package writeops

import (
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The items of the save job (#1310). A station can end its StationSaveJob in state success while
// one step failed: an encoding or the rename of config.bog.working is an item of the job's log
// and nothing more (baja Station.java:489-502, JobLog.java:87-117 on 4.14.0.162; the same logic on
// 4.15.6.20). The job's readLog gives one "State|timestamp|title|" line per item; an item in state
// Failed is a failed step.

const itemFailed = "Failed"

// jobSteps is the failed items of the job as [{title, state}], or why the log could not be read.
func jobSteps(c plan.Client, job *pyjson.Object) ([]any, string) {
	ord, _ := get(job, "ord").(string)
	nodes, err := c.LoadTree(ord, 1, box.LoadOptions{})
	if err != nil {
		return nil, err.Error()
	}
	root := box.Node(nodes, "")
	if root == nil {
		return nil, "the job is not in the station any more"
	}
	r, err := c.SSC("invokeAction", obj("h", get(root, "h"), "a", "readLog"))
	if err != nil {
		return nil, err.Error()
	}
	text := r
	if o, ok := r.(*pyjson.Object); ok {
		text = get(o, "v")
	}
	failed := []any{}
	for _, line := range strings.Split(pyjson.Str(text), "\n") {
		parts := strings.Split(line, "|")
		if len(parts) >= 3 && strings.EqualFold(parts[0], itemFailed) {
			failed = append(failed, obj("title", parts[2], "state", parts[0]))
		}
	}
	return failed, ""
}

// withSteps folds the job's items into the proof: a failed step makes persisted false (mismatch)
// whatever state the job ended in; a log that cannot be read turns a proof of true into unknown,
// with why; a clean log leaves the proof as it was.
func withSteps(c plan.Client, job *pyjson.Object, evidence *pyjson.Object, persisted any, verdict string) (any, string) {
	failed, why := jobSteps(c, job)
	switch {
	case why != "":
		if persisted != true {
			return persisted, verdict
		}
		evidence.Set("hint", "the station's save job ended "+pyjson.Str(get(job, "jobState"))+" but its log could not be read ("+
			why+"): whether every step of the save worked is not known")
		return "unknown", "unverified"
	case len(failed) == 0:
		return persisted, verdict
	}
	evidence.Set("failed_steps", failed)
	if persisted == true {
		evidence.Set("hint", "the station's save job ended "+pyjson.Str(get(job, "jobState"))+" but "+strconv.Itoa(len(failed))+
			" of its steps failed (see failed_steps): the new config.bog is not known to be complete")
	}
	return false, "mismatch"
}
