package writeops

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// programRun is the plan's follow_up: after the sets and the compile were sent, wait for the compile
// job and, only when it ended in success, journal and send spyderDownload. Any other end sends
// nothing more and the read-back says why.
func programRun(b *plan.Batch, p *plan.Planned, replies []any) (*plan.Runs, error) {
	d := p.Data.(*programData)
	d.compileReply = replies[len(replies)-1]
	d.w = b.State
	runs := &plan.Runs{}
	if d.download == "" {
		return runs, nil
	}
	job := jobOrd(d.compileReply)
	if job == "" {
		d.stopped = "the compile returned no job to wait for, so the download was not sent"
		return runs, nil
	}
	state, _, err := waitJob(b.Client, job, discoverData{wait: downloadMaxWait, w: b.State})
	if err != nil {
		d.stopped = "the compile job could not be read (" + plan.PyStr(err) + "), so the download was not sent"
		return runs, nil
	}
	if state != "success" {
		d.stopped = fmt.Sprintf("the compile job ended %s, so the download was not sent", pyjson.Str(state))
		return runs, nil
	}
	handle, _ := p.Targets.Get(d.spyder)
	op := invokeOp(obj("h", handle, "a", spyderDownload, "b", downloadBody(d.download == "full")))
	if b.State.Journal.Append(obj("batch_id", b.ID, "ts", session.Now(), "phase", "component-intent", "ops", []any{op})) != nil {
		d.stopped = "the download intent could not be written to the journal, so the download was not sent"
		runs.Doubt = true
		return runs, nil
	}
	reply, err := sendStep(b.Client, op)
	if err != nil {
		d.stopped, runs.Doubt = stepFailure(len(p.Ops)+1, len(p.Ops)+1, obj("action", spyderDownload), err)
		return runs, nil
	}
	d.sent, d.downloadReply = true, reply
	return runs, nil
}

// programReadback reads each objectName back and the compile and download jobs through the
// n4_invoke_action read-backs; the verdict is the worst of them.
func programReadback(c plan.Client, _ *pyjson.Object, p *plan.Planned, replies, _ []any) (any, any, any, string, error) {
	d := p.Data.(*programData)
	if d.compileReply == nil {
		d.compileReply = replies[len(replies)-1]
	}
	requested := obj("compile", true, "download", nil)
	if d.download != "" {
		requested.Set("download", d.download)
	}
	names, verdict, err := d.readNames(c)
	if err != nil {
		return nil, nil, nil, "", err
	}
	observed := obj("object_names", names)
	jobs := []struct {
		key, action string
		reply       any
		sent        bool
	}{{"compile", spyderCompile, d.compileReply, true}, {"download", spyderDownload, d.downloadReply, d.sent}}
	for _, j := range jobs {
		if j.action == spyderDownload && d.download == "" {
			break
		}
		if !j.sent {
			observed.Set(j.key, obj("sent", false, "reason", d.stopped))
			verdict = worse(verdict, "unverified")
			continue
		}
		jp := &plan.Planned{Targets: p.Targets, Data: downloadData{action: j.action, full: d.download == "full", w: d.w}}
		_, _, o, v, err := spyderDownloadReadback(c, jp, j.reply)
		if err != nil {
			return nil, nil, nil, "", err
		}
		observed.Set(j.key, o)
		verdict = worse(verdict, v)
	}
	return requested, d.compileReply, observed, verdict, nil
}

// readNames reads each objectName set back from the folder: the slot, what was asked, what the
// station holds now; verified when all agree, mismatch otherwise.
func (d *programData) readNames(c plan.Client) ([]any, string, error) {
	out, verdict := []any{}, "verified"
	if len(d.sets) == 0 {
		return out, verdict, nil
	}
	tree, err := c.LoadTree(d.folder, 2, box.LoadOptions{})
	if err != nil {
		return nil, "", err
	}
	for _, s := range d.sets {
		got := box.ChildValue(box.Children(tree, s.slot), "objectName", nil)
		out = append(out, obj("slot", s.slot, "requested", s.to, "observed", got, "previous", s.from))
		if pyjson.Str(got) != s.to {
			verdict = "mismatch"
		}
	}
	return out, verdict, nil
}

// worse is the weaker of two verdicts: mismatch, then unverified, then verified.
func worse(a, b string) string {
	for _, v := range []string{"mismatch", "unverified"} {
		if a == v || b == v {
			return v
		}
	}
	return "verified"
}
