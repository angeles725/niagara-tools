package writeops

import (
	"strconv"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The read-back of n4_alarm_ext_enable: the station changes alarmEnable on a job thread after the
// call answers (BAlarmExtStatusJob.doRun), so each extension's alarmEnable is read until every
// toOffnormal bit is as wanted or the poll timeout of the write state (the save's) passes.

// readExtBits is each ord's alarmEnable mask as the station stores it now.
func readExtBits(c plan.Client, ords []string) (map[string]int, error) {
	out := map[string]int{}
	for _, o := range ords {
		nodes, err := c.LoadTree(o, 1, box.LoadOptions{})
		if err != nil {
			return nil, err
		}
		if out[o], err = extBits(nodes, o); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// extReadback verifies every extension that changes has the toOffnormal bit wanted.
func extReadback(c plan.Client, _ *pyjson.Object, p *plan.Planned, replies, _ []any) (any, any, any, string, error) {
	d := p.Data.(extData)
	deadline := d.w.Monotonic() + d.w.SaveTimeout
	var now map[string]int
	var wrong []any
	for {
		var err error
		if now, err = readExtBits(c, d.ords); err != nil {
			return nil, nil, nil, "", err
		}
		if wrong = extWrong(d, now); len(wrong) == 0 || d.w.Monotonic() >= deadline {
			break
		}
		d.w.Sleep(d.w.SaveInterval)
	}
	exts := []any{}
	for _, o := range d.ords {
		exts = append(exts, obj("ord", o, "alarm_enable", strconv.FormatInt(int64(now[o]), 16),
			"to_offnormal", now[o]&toOffnormalBit != 0))
	}
	verdict := "verified"
	if len(wrong) > 0 {
		verdict = "mismatch"
	}
	act, _ := actions(d.want)
	requested := obj("action", act, "ords", anyStrs(d.ords), "to_offnormal", d.want)
	return requested, replies[0], obj("extensions", exts, "not_as_requested", wrong), verdict, nil
}

// extWrong are the ords whose toOffnormal bit is not the wanted one.
func extWrong(d extData, now map[string]int) []any {
	wrong := []any{}
	for _, o := range d.ords {
		if (now[o]&toOffnormalBit != 0) != d.want {
			wrong = append(wrong, o)
		}
	}
	return wrong
}

// extUnapplied is true when the station refused the call and every extension still has its bits.
func extUnapplied(c plan.Client, _ *pyjson.Object, p *plan.Planned) (bool, error) {
	d := p.Data.(extData)
	now, err := readExtBits(c, d.ords)
	if err != nil {
		return false, err
	}
	for _, o := range d.ords {
		if now[o] != d.before[o] {
			return false, nil
		}
	}
	return true, nil
}
