package writeops

import (
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// GlobalDiscoverRun is n4_global_discover_run: mode discover of n4_global_discover (#1201), the write
// half of the tool because it puts traffic on the field networks. It goes network by network, never
// two at once, and only on the networks named in `networks` (no "all"): the dry run lists every
// network of the station with what would run and its traffic; the token is bound to the list. BACnet
// is n4_discover_devices (discoverPlan, discoverReadback), NiagaraNetwork the station discovery job,
// Modbus, SNMP and oBIX a ping, LonWorks and NRIO are refused, any other type is inventory only.
// Nothing is added to the station database and there is no inverse.
var GlobalDiscoverRun = plan.Impl{ScopeOrds: globalRunScope, PlanWith: globalRunPlan, Halt: globalRunHalt,
	Readback: globalRunReadback}

const globalRunBase = "station:|slot:/Drivers"

// globalNet is one network of the station as the plan sees it.
type globalNet struct {
	ord, typ, kind, handle, skip string
	selected                     bool
}

// globalStep is what executing needs of one planned op, in op order.
type globalStep struct {
	net      globalNet
	disc     discoverData
	pingFrom *pingRead
}

// globalRun is the private data of a plan: the steps, the networks left alone and the client and
// clock the batch waits with.
type globalRun struct {
	c        plan.Client
	w        *plan.State
	steps    []globalStep
	inventor []globalNet
	pingWait int
}

func globalRunScope(args *pyjson.Object) []any {
	list, _ := get(args, "networks").([]any)
	out := []any{}
	for _, v := range list {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func globalRunPlan(c plan.Client, args *pyjson.Object, w *plan.State, sess *session.Session) (*plan.Planned, error) {
	chosen, err := globalNetworksArg(args)
	if err != nil {
		return nil, err
	}
	pingWait, err := intArg(args, "ping_wait_seconds", 5, 1, 30)
	if err != nil {
		return nil, err
	}
	base := globalRunBase
	if b := str(args, "base"); b != "" {
		base = b
	}
	nets, err := listNetworks(c, base, chosen)
	if err != nil {
		return nil, err
	}
	run := &globalRun{c: c, w: w, pingWait: pingWait}
	p := &plan.Planned{Inverse: []any{}, Targets: pyjson.NewObject(), Data: run}
	byOrd := map[string]*globalNet{}
	for i := range nets {
		byOrd[nets[i].ord] = &nets[i]
	}
	for _, ord := range chosen {
		n := byOrd[ord]
		if n == nil {
			return nil, plan.ToolError(ord + " is not a driver network under " + base + " (its networks: " + networkNames(nets) + ")")
		}
		if n.kind == kindExcluded {
			module, _, _ := strings.Cut(n.typ, ":")
			return nil, plan.ToolError(ord + " is a " + n.typ + ": " + excludedReasons[module] + "; " + excludedNote)
		}
	}
	for _, ord := range chosen {
		if err := run.addStep(p, byOrd[ord], args, sess); err != nil {
			return nil, err
		}
	}
	listing := networksPlan(nets, run)
	p.Notes = append(p.Notes, globalNotes(listing)...)
	p.Preview = obj("networks_plan", listing)
	if len(p.Ops) == 0 {
		p.Nothing = obj("dry_run", true, "nothing_to_run", true, "networks_plan", listing,
			"message", "none of the named networks runs: each is skipped or inventory only, so nothing was sent and there is no token")
	}
	return p, nil
}

// addStep plans the op of one chosen network (none for a skipped or inventory-only one).
func (r *globalRun) addStep(p *plan.Planned, n *globalNet, args *pyjson.Object, sess *session.Session) error {
	if n.skip != "" {
		return nil
	}
	step := globalStep{net: *n}
	switch n.kind {
	case kindBacnet:
		sub := obj("network_ord", n.ord)
		for _, k := range []string{"wait_seconds", "low_instance", "high_instance"} {
			if v, ok := args.Get(k); ok {
				sub.Set(k, v)
			}
		}
		bp, err := discoverPlan(r.c, sub, r.w, sess)
		if err != nil {
			return err
		}
		step.disc = bp.Data.(discoverData)
		p.Ops = append(p.Ops, bp.Ops[0])
	case kindNiagara:
		step.disc = discoverData{network: n.ord, wait: niagaraWait, w: r.w}
		p.Ops = append(p.Ops, invokeOp(obj("h", n.handle, "a", niagaraDiscoverAction)))
	case kindPing:
		h, nodes, err := plan.Handle(r.c, n.ord, 2)
		if err != nil {
			return err
		}
		step.pingFrom = readPing(r.c, n.ord, nodes)
		p.Ops = append(p.Ops, invokeOp(obj("h", h, "a", "ping")))
	default:
		r.inventor = append(r.inventor, *n)
		return nil
	}
	p.Targets.Set(n.ord, n.handle)
	r.steps = append(r.steps, step)
	return nil
}

// listNetworks is every driver network below base (a child whose type ends in Network), with its
// kind and, for a chosen one that is disabled or in fault, why it is skipped.
func listNetworks(c plan.Client, base string, chosen []string) ([]globalNet, error) {
	nodes, err := c.LoadTree(base, 2, box.LoadOptions{})
	if err != nil {
		return nil, err
	}
	pick := map[string]bool{}
	for _, o := range chosen {
		pick[o] = true
	}
	var out []globalNet
	for _, name := range box.Children(nodes, "").Keys() {
		node := box.Node(nodes, name)
		typ, _ := get(node, "t").(string)
		if !strings.HasSuffix(typ, "Network") {
			continue
		}
		h, _ := get(node, "h").(string)
		n := globalNet{ord: base + "/" + name, typ: typ, kind: kindOf(typ), handle: h}
		n.selected = pick[n.ord]
		n.skip = skipReason(box.Children(nodes, name))
		out = append(out, n)
	}
	return out, nil
}

// skipReason is why a network is not run: it is disabled or in fault ("" when it is neither).
func skipReason(kids *pyjson.Object) string {
	if v := box.ChildValue(kids, "enabled", nil); v != nil && strings.EqualFold(pyjson.Str(v), "false") {
		return "the network is disabled (enabled is false): skipped, not run"
	}
	flags, _ := box.StatusFlags(box.ChildValue(kids, "status", "0"))
	switch {
	case slices.Contains(flags, "disabled"):
		return "the network is disabled: skipped, not run"
	case slices.Contains(flags, "fault"):
		return "the network is in fault: skipped, not run"
	}
	return ""
}

func networkNames(nets []globalNet) string {
	names := make([]string, len(nets))
	for i, n := range nets {
		names[i] = n.ord
	}
	return strings.Join(names, ", ")
}
