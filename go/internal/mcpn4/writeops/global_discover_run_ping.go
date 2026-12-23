package writeops

import (
	"slices"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The read-back of a ping network (Modbus, SNMP, oBIX): these drivers have no discovery, so the
// answer is the status of each registered device after the driver pinged it: registered when it is
// no longer down or in fault, not_answering when it still is. A new device cannot be found.

// pingEntry reads the network's health after the ping into entry and returns the verdict.
func pingEntry(c plan.Client, step globalStep, entry *pyjson.Object) (string, error) {
	_, nodes, err := plan.Handle(c, step.net.ord, 2)
	if err != nil {
		return "", err
	}
	after := readPing(c, step.net.ord, nodes)
	if step.pingFrom.err != "" || after.err != "" {
		entry.Set("verdict", "unverified")
		entry.Set("hint", "the health could not be read, so the state after the ping is unknown (before: "+orNone(step.pingFrom.err)+
			"; after: "+orNone(after.err)+")")
		return "unverified", nil
	}
	rows, counts := []any{}, map[string]int{}
	for _, r := range after.rows {
		status := "registered"
		switch {
		case slices.Contains(r.status, "disabled"):
			status = "disabled"
		case slices.Contains(r.status, "down"), slices.Contains(r.status, "fault"):
			status = "not_answering"
		}
		counts[status]++
		flags := make([]any, len(r.status))
		for i, f := range r.status {
			flags[i] = f
		}
		rows = append(rows, obj("device", r.path, "status", status, "flags", flags, "last_ok", r.lastOk, "last_fail", r.lastFail))
	}
	entry.Set("verdict", "verified")
	entry.Set("devices", rows)
	entry.Set("registered", counts["registered"])
	entry.Set("not_answering", counts["not_answering"])
	return "verified", nil
}
