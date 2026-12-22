package writeops

import (
	"strconv"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// ReplicatePoints is n4_replicate_points: M points of one parent (e.g. a Modbus device's points)
// copied onto N target parents (other devices' points), N x M adds in one batch under one
// confirmation token (field retro 2026-11-16, row U10). Each copy is n4_copy_component's
// configured body (address and dataType included), with a per-target copies[] name or
// proxyExt/dataAddress override. Every add spends one write of --max-writes (its n4_rollback is
// outside the budget): the dry run shows the count, and a plan larger than the remaining budget is
// refused before any token.
var ReplicatePoints = plan.Impl{ScopeOrds: replicaScope, PlanWith: replicaPlan, Inverse: replicaInverse,
	Readback: replicaReadback}

// replica is one planned copy: its target, the target's handle, the requested name, the source
// type and the body the read-back compares.
type replica struct {
	target, name string
	parent, typ  any
	body         *pyjson.Object
}

type replicaData struct {
	copies []replica
	shared map[int]string // the writable register a copy would share, by op index
}

// replicaScope is every target parent: the source is only read.
func replicaScope(args *pyjson.Object) []any {
	raw, _ := args.Get("targets")
	list, _ := raw.([]any)
	out := []any{}
	for _, e := range list {
		out = append(out, get(asObj(e), "parent_ord"))
	}
	return out
}

func replicaPlan(c plan.Client, args *pyjson.Object, w *plan.State, sess *session.Session) (*plan.Planned, error) {
	points, targets, err := replicaArgs(args)
	if err != nil {
		return nil, err
	}
	srcOrd := str(args, "source_parent_ord")
	_, srcNodes, err := plan.Handle(c, srcOrd, 1)
	if err != nil {
		return nil, err
	}
	sources, notes, left := map[string]*copySource{}, []any{}, []any{}
	hist, exts := newHistoryCheck(c, sess), map[string][]copiedExt{}
	for _, p := range points {
		src, err := loadCopySource(c, srcOrd, p, srcNodes)
		if err != nil {
			return nil, err
		}
		sources[p] = src
		notes = append(notes, prefixed(p, strippedNotes(src.stripped))...)
		notes = append(notes, src.leftOutNotes()...)
		for _, s := range src.secrets {
			left = append(left, joinPath(p, s))
		}
		notes = append(notes, fallbackNotes(p, src.body)...)
		exts[p] = hist.find(src)
		notes = append(notes, prefixed(p, hist.arrival(exts[p]))...)
	}
	d := replicaData{shared: map[int]string{}}
	ops, inverse, handles := []any{}, []any{}, pyjson.NewObject()
	for _, t := range targets {
		copies, held, err := replicaTargetCopies(c, t, points, sources, srcOrd)
		if err != nil {
			return nil, err
		}
		handles.Set(t.ord, copies[0].parent)
		dupNotes, shared := targetRegisters(t, points, sources, srcOrd, held)
		notes = append(notes, dupNotes...)
		for i, r := range copies {
			notes = append(notes, prefixed(points[i], hist.collisions(exts[points[i]], t.ord, r.name))...)
			if text, ok := shared[points[i]]; ok {
				d.shared[len(d.copies)] = text
			}
			d.copies = append(d.copies, r)
			ops = append(ops, obj("nm", "a", "h", r.parent, "n", r.name, "b", r.body))
			inverse = append(inverse, obj("nm", "v", "h", r.parent, "n", r.name))
		}
	}
	if err := w.CheckRoom(len(ops), "this replication"); err != nil {
		return nil, err
	}
	licenceNotes, err := withinLicence(c, "this replication", func(a capacityAdd) error {
		for _, p := range points {
			if err := a.addTree(kinds{}, sources[p].ct, sources[p].root, len(targets)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	notes = append(notes, hist.closing()...)
	notes = append(notes, licenceNotes...)
	head := "replicates " + strconv.Itoa(len(points)) + " point(s) onto " + strconv.Itoa(len(targets)) +
		" target(s): " + strconv.Itoa(len(ops)) + " add(s) in one batch under one confirmation token, " +
		strconv.Itoa(len(ops)) + " write(s) of the budget (one per add; write_budget.remaining shows what is left); " +
		"its n4_rollback is outside the budget"
	notes = append([]any{head, "The station may rename on collision; the real inverse uses the assigned name."}, notes...)
	return &plan.Planned{Ops: ops, Inverse: inverse, Notes: notes, Targets: handles, Data: d, Writes: len(ops), LeftOut: left}, nil
}

// replicaTargetCopies is the copy of each point under target t, in points order: t's own name and address
// for the point when its copies[] gives them. A name that already exists under t, or that two
// points would share, is refused. t is read once, deep enough to see the register each writable
// Modbus point already on it holds (held, retro 2026-11-17 Δ6).
func replicaTargetCopies(c plan.Client, t replicaTarget, points []string, sources map[string]*copySource, srcOrd string) ([]replica, map[string]string, error) {
	h, nodes, err := plan.Handle(c, t.ord, registerDepth)
	if err != nil {
		return nil, nil, err
	}
	out, taken := []replica{}, map[string]bool{}
	for _, p := range points {
		n := t.newName(p)
		if _, err := plan.Name("new_name", n); err != nil {
			return nil, nil, plan.ToolError("point " + pyjson.StrRepr(p) + " has a station-escaped name: give its copy " +
				"a plain new_name in copies[] of target " + t.ord)
		}
		if box.Node(nodes, n) != nil || taken[n] {
			return nil, nil, plan.ToolError("a child named " + pyjson.StrRepr(n) + " already exists under " + t.ord +
				" (or two points would share it): give the copy its own new_name in copies[]")
		}
		taken[n] = true
		src, body := sources[p], sources[p].body
		if ov, ok := t.addrOf[p]; ok {
			addrType, err := declaredAddressType(src.ct, src.root)
			if err == nil && addrType == "" {
				err = plan.ToolError("copies[].data_address needs a source with a proxyExt that declares " +
					"dataAddress; " + pyjson.StrRepr(p) + " has none")
			}
			if err != nil {
				return nil, nil, err
			}
			body = withAddress(body, ov, addrType)
		}
		out = append(out, replica{t.ord, n, h, get(src.root, "t"), body})
	}
	return out, heldRegisters(nodes, t.ord == srcOrd, points), nil
}

// prefixed is each note led by the point it is about.
func prefixed(point string, notes []any) []any {
	out := make([]any, len(notes))
	for i, n := range notes {
		out[i] = pyjson.StrRepr(point) + ": " + pyjson.Str(n)
	}
	return out
}
