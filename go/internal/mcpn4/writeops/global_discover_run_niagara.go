package writeops

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The read-back of the NiagaraNetwork branch: the rows of the station discovery job, BLearnStation
// with stationName, scheme and hostAddress (one row per scheme, so a station with fox and foxs shows
// twice), against the NiagaraStation children of the network (name and address). The match rule is the
// station name plus the host address; a registered station that did not announce is not_answering.
// The slot names are from the 4.14.0.162 sources; a live read has to confirm them.

// learnedStation is one announcing station, its scheme rows merged.
type learnedStation struct {
	name, host string
	schemes    []any
}

// niagaraEntry reads the job of the network's reply into entry and returns the verdict.
func niagaraEntry(c plan.Client, step globalStep, reply any, entry *pyjson.Object) (string, error) {
	job := jobOrd(reply)
	if job == "" {
		entry.Set("verdict", "unverified")
		entry.Set("hint", "the station returned no job ORD for the station discovery")
		return "unverified", nil
	}
	state, nodes, err := waitJob(c, job, step.disc)
	if err != nil {
		return "", err
	}
	entry.Set("job", job)
	entry.Set("job_state", state)
	if state != "success" {
		verdict := "mismatch"
		if !jobComplete(state) {
			verdict = "unverified"
			entry.Set("hint", "the discovery job is still "+pyjson.Str(state)+"; read it later under "+job)
		}
		entry.Set("verdict", verdict)
		return verdict, nil
	}
	known, err := knownStations(c, step.net.ord)
	if err != nil {
		return "", err
	}
	learned := learnedStations(nodes)
	rows, answered := []any{}, map[string]bool{}
	for _, s := range learned {
		row := obj("name", s.name, "host_address", s.host, "schemes", s.schemes, "in_database", nil, "status", "new")
		for _, k := range known {
			if unescapeSlot(k.name) != s.name {
				continue
			}
			answered[k.name] = true
			row.Set("in_database", k.name)
			row.Set("status", "registered")
			if s.host == "" || !strings.Contains(k.address, s.host) {
				row.Set("status", "address_differs")
				row.Set("database_address", k.address)
			}
		}
		rows = append(rows, row)
	}
	silent := []any{}
	for _, k := range known {
		if !answered[k.name] {
			silent = append(silent, obj("name", k.name, "address", k.address))
		}
	}
	entry.Set("verdict", "verified")
	entry.Set("found", len(learned))
	entry.Set("stations", rows)
	entry.Set("not_answering", silent)
	return "verified", nil
}

// learnedStations are the job's BLearnStation rows merged by station name and host address.
func learnedStations(nodes *pyjson.Object) []learnedStation {
	var out []learnedStation
	index := map[string]int{}
	for _, name := range box.Children(nodes, "").Keys() {
		if !strings.Contains(pyjson.Str(get(box.Node(nodes, name), "t")), "LearnStation") {
			continue
		}
		kids := box.Children(nodes, name)
		station, host := strOr(box.ChildValue(kids, "stationName", nil)), strOr(box.ChildValue(kids, "hostAddress", nil))
		scheme := strOr(box.ChildValue(kids, "scheme", nil))
		key := station + "\x00" + host
		i, seen := index[key]
		if !seen {
			i = len(out)
			index[key] = i
			out = append(out, learnedStation{name: station, host: host, schemes: []any{}})
		}
		if scheme != "" {
			out[i].schemes = append(out[i].schemes, scheme)
		}
	}
	return out
}

// knownStation is one NiagaraStation registered under the network.
type knownStation struct{ name, address string }

func knownStations(c plan.Client, network string) ([]knownStation, error) {
	nodes, err := c.LoadTree(network, 2, box.LoadOptions{})
	if err != nil {
		return nil, err
	}
	var out []knownStation
	for _, name := range box.Children(nodes, "").Keys() {
		if !strings.HasSuffix(pyjson.Str(get(box.Node(nodes, name), "t")), "NiagaraStation") {
			continue
		}
		addr := box.Node(nodes, name+"/address")
		if addr == nil { // a station leaves a slot at its default out of a load
			addr = pyjson.NewObject()
		}
		text := ""
		if v, ok := addr.Get("v"); ok {
			text = pyjson.Str(v)
		} else if d, ok := addr.Get("d"); ok {
			text = pyjson.Str(d)
		}
		out = append(out, knownStation{name: name, address: text})
	}
	return out, nil
}
