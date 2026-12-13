package writeops

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// globalRunHalt keeps the networks one after the other: after the op of a discovery network the
// batch waits for its job, and a job that does not end (or cannot be read) stops the batch before
// the next network is touched.
func globalRunHalt(p *plan.Planned, replies []any) string {
	run := p.Data.(*globalRun)
	i := len(replies) - 1
	step := run.steps[i]
	switch step.net.kind {
	case kindBacnet, kindNiagara:
		job := jobOrd(replies[i])
		if job == "" {
			return "" // a network in fatal fault returns no job: nothing is running
		}
		state, _, err := waitJob(run.c, job, step.disc)
		if err != nil {
			return fmt.Sprintf("the discovery job on %s could not be read (%s): no later network was started", step.net.ord, plan.PyStr(err))
		}
		if !jobComplete(state) {
			return fmt.Sprintf("the discovery job on %s is still %s after %d s plus %d s: no later network was started",
				step.net.ord, pyjson.Str(state), step.disc.wait, int(discoverSlack))
		}
	case kindPing:
		run.w.Sleep(float64(run.pingWait))
	}
	return ""
}

// globalRunReadback reads each network's outcome in op order: BACnet through the n4_discover_devices
// read-back, Niagara through its job rows, Modbus, SNMP and oBIX through the health after the ping.
// The verdict is the worst of the networks'.
func globalRunReadback(c plan.Client, args *pyjson.Object, p *plan.Planned, replies, _ []any) (any, any, any, string, error) {
	run := p.Data.(*globalRun)
	entries, ords, verdict, pinged := []any{}, []any{}, "verified", false
	for i, step := range run.steps {
		entry := obj("network", step.net.ord, "type", step.net.typ, "action", kindInfos[step.net.kind].action)
		var (
			v   string
			err error
		)
		switch step.net.kind {
		case kindBacnet:
			v, err = bacnetEntry(c, args, step, replies[i], entry)
		case kindNiagara:
			v, err = niagaraEntry(c, step, replies[i], entry)
		default:
			if !pinged {
				run.w.Sleep(float64(run.pingWait)) // the driver pings in its own thread
				pinged = true
			}
			v, err = pingEntry(c, step, entry)
		}
		if err != nil {
			return nil, nil, nil, "", err
		}
		entry.Set("coverage", kindInfos[step.net.kind].coverage)
		entries, ords, verdict = append(entries, entry), append(ords, step.net.ord), worseVerdict(verdict, v)
	}
	notRun := []any{}
	for _, n := range run.inventor {
		notRun = append(notRun, obj("network", n.ord, "type", n.typ, "reason", kindInfos[kindInventory].coverage))
	}
	requested := obj("networks", ords)
	return requested, replies, obj("networks", entries, "not_run", notRun), verdict, nil
}

// bacnetEntry adds the n4_discover_devices read-back of one network to entry.
func bacnetEntry(c plan.Client, args *pyjson.Object, step globalStep, reply any, entry *pyjson.Object) (string, error) {
	_, _, observed, verdict, err := discoverReadback(c, args, &plan.Planned{Data: step.disc}, []any{reply}, nil)
	if err != nil {
		return "", err
	}
	entry.Set("verdict", verdict)
	if o, ok := observed.(*pyjson.Object); ok {
		for _, k := range o.Keys() {
			entry.Set(k, get(o, k))
		}
	}
	return verdict, nil
}

// worseVerdict is the worse of two verdicts: verified < unverified < mismatch.
func worseVerdict(a, b string) string {
	rank := map[string]int{"verified": 0, "unverified": 1, "mismatch": 2}
	if rank[b] > rank[a] {
		return b
	}
	return a
}
