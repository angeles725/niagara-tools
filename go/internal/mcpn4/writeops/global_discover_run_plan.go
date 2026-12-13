package writeops

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The arguments and the statement of the plan of n4_global_discover_run.

// globalNetworksArg is the networks argument: a non-empty list of network ORDs, none twice. There
// is no "all" and no wildcard: every network is a consent of its own.
func globalNetworksArg(args *pyjson.Object) ([]string, error) {
	raw, _ := args.Get("networks")
	list, ok := raw.([]any)
	if !ok || len(list) == 0 {
		return nil, plan.ToolError("networks must be a non-empty list of network ORDs (each network is a consent of its own: " +
			"no \"all\" and no wildcard), got " + pyjson.Repr(raw))
	}
	seen, out := map[string]bool{}, []string{}
	for _, v := range list {
		s, ok := v.(string)
		if !ok || s == "" {
			return nil, plan.ToolError("networks holds " + pyjson.Repr(v) + "; each entry is the ORD of a driver network")
		}
		if seen[s] {
			return nil, plan.ToolError("networks names " + s + " twice")
		}
		seen[s] = true
		out = append(out, s)
	}
	return out, nil
}

// networksPlan is the statement of every network of the station: what runs on it, its traffic and
// why it does not run. A network that is not named shows what would run on it.
func networksPlan(nets []globalNet, run *globalRun) []any {
	out := []any{}
	for _, n := range nets {
		info := kindInfos[n.kind]
		var action, reason any
		if info.action != "" {
			action = info.action
		}
		entry := obj("network", n.ord, "type", n.typ, "action", action, "traffic", info.traffic)
		switch {
		case n.kind == kindExcluded:
			module, _, _ := strings.Cut(n.typ, ":")
			entry.Set("action", nil)
			entry.Set("traffic", "none")
			entry.Set("status", "excluded")
			reason = excludedReasons[module] + "; " + excludedNote
		case !n.selected:
			entry.Set("status", "not_selected")
			reason = "not named in networks: nothing runs on it"
		case n.skip != "":
			entry.Set("action", nil)
			entry.Set("traffic", "none")
			entry.Set("status", "skipped")
			reason = n.skip
		case n.kind == kindInventory:
			entry.Set("status", "inventory_only")
			reason = info.coverage
		default:
			entry.Set("status", "will_run")
			reason = info.coverage
		}
		entry.Set("reason", reason)
		out = append(out, entry)
	}
	return out
}

// globalNotes are the plan notes (hashed): one line per network that runs, then what holds for all.
func globalNotes(listing []any) []any {
	notes := []any{}
	for _, e := range listing {
		o := e.(*pyjson.Object)
		if get(o, "status") == "will_run" {
			notes = append(notes, pyjson.Str(get(o, "network"))+": "+pyjson.Str(get(o, "action"))+"; traffic: "+pyjson.Str(get(o, "traffic")))
		}
	}
	return append(notes,
		"the networks run one after the other: each discovery job ends before the next network starts",
		"a network that does not discover is reported as not discoverable, inventory only, never as no new devices",
		"no device is added to the station database; the rows of a job are children of a transient job under Services/JobService",
		"the actions need admin invoke rights on each network",
		"no inverse: field traffic cannot be undone")
}
