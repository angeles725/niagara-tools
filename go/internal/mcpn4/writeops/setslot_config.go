package writeops

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/ord"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// A deployed template instance's templateConfig copies a changed exposed slot to the target of the
// ConfigBinding whose sourceSlot names it (BTemplateConfig.changed / changeBoundProperty, template-rt);
// a targetSlot "#Name" or "#DisplayName" renames the target instead (changeNameAttribute). #990 M3.
const (
	templateConfigType = "template:TemplateConfig"
	configBindingType  = "template:ConfigBinding"
	// cfgInstanceDepth is how deep below the instance root a binding's target handle is looked for.
	cfgInstanceDepth = 6
)

// configTarget is the slot a templateConfig slot propagates to; node is its component as loaded, nil
// when the binding's slot ORD names none.
type configTarget struct {
	ord, slot string
	node      *pyjson.Object
}

func (t *configTarget) object() *pyjson.Object { return obj("ord", t.ord, "slot", t.slot) }

// configTargetOf is the target the slot of the component at ordText propagates to: the first binding whose
// sourceSlot names it, as BTemplateConfig.changed returns after the first match; nil when the
// component is no templateConfig or no binding names the slot. A #Name/#DisplayName binding and a
// target handle not found inside the instance (the templateConfig's parent) are refused.
func configTargetOf(c plan.Client, ordText, slot string, nodes *pyjson.Object) (*configTarget, error) {
	// the plan's load (slotDepth 2 for a top-level slot) reaches each binding's own slots, as the
	// depth-2 load of n4_list_templates does
	if pyjson.Str(get(box.Node(nodes, ""), "t")) != templateConfigType || strings.Contains(slot, "/") {
		return nil, nil
	}
	kids := box.Children(nodes, "")
	for _, name := range kids.Keys() {
		if pyjson.Str(get(box.Node(kids, name), "t")) != configBindingType {
			continue
		}
		b := box.Children(nodes, name)
		if pyjson.Str(box.ChildValue(b, "sourceSlot", "")) != slot {
			continue
		}
		targetOrd, targetSlot := pyjson.Str(box.ChildValue(b, "targetOrd", "")), pyjson.Str(box.ChildValue(b, "targetSlot", ""))
		if strings.HasPrefix(targetSlot, "#") {
			return nil, plan.ToolError(fmt.Sprintf(msgConfigAttribute, pyjson.StrRepr(slot), targetSlot, targetOrd))
		}
		path, node, err := instanceTarget(c, ordText, targetOrd)
		if err != nil {
			return nil, err
		}
		return &configTarget{path, targetSlot, node}, nil
	}
	return nil, nil
}

// instanceTarget is the station ORD and the loaded node of the component the binding's target ORD
// names, looked for in the instance root (the templateConfig's parent) and below it. A slot ORD
// inside the instance is kept even when no component of the load has it.
func instanceTarget(c plan.Client, ordText, targetOrd string) (string, *pyjson.Object, error) {
	cut := strings.LastIndexByte(ordText, '/')
	bySlot, inside := slotOrdInside(targetOrd, ordText, cut)
	if bySlot != "" && !inside {
		return "", nil, plan.ToolError(fmt.Sprintf(msgConfigTarget, targetOrd, ordText[:cut], cfgInstanceDepth))
	}
	if !inside && (cut < 0 || !strings.HasPrefix(targetOrd[strings.LastIndex(targetOrd, "|")+1:], "h:")) {
		return "", nil, plan.ToolError(fmt.Sprintf(msgConfigTarget, targetOrd, ordText, cfgInstanceDepth))
	}
	root := ordText[:cut]
	nodes, err := c.LoadTree(root, cfgInstanceDepth, box.LoadOptions{})
	if err != nil {
		return "", nil, err
	}
	node, path := boundTarget(nodes, root, targetOrd)
	switch {
	case bySlot != "":
		return bySlot, node, nil
	case node == nil:
		return "", nil, plan.ToolError(fmt.Sprintf(msgConfigTarget, targetOrd, root, cfgInstanceDepth))
	case path == "":
		return root, node, nil
	}
	return root + "/" + path, node, nil
}

// boundTarget is the component a ConfigBinding's targetOrd names in nodes, the load of rootOrd by
// path, and its path there ("" is the root): a deployed instance names it by handle, an n4_apply
// copy by slot ORD (#934). nil when the load does not hold it.
func boundTarget(nodes *pyjson.Object, rootOrd, targetOrd string) (*pyjson.Object, string) {
	tail := targetOrd[strings.LastIndex(targetOrd, "|")+1:]
	if handle, ok := strings.CutPrefix(tail, "h:"); ok {
		for _, path := range nodes.Keys() {
			if n := box.Node(nodes, path); get(n, "h") == handle {
				return n, path
			}
		}
		return nil, ""
	}
	path, below := strings.CutPrefix("station:|"+tail, rootOrd+"/")
	if !below && "station:|"+tail != rootOrd {
		return nil, ""
	} else if !below {
		path = ""
	}
	return box.Node(nodes, path), path
}

// boundSecret says whether slot of target, the component a ConfigBinding writes, holds a secret: by
// its loaded or declared type, by its name when neither is known or the target was not resolved.
func boundSecret(ct *plan.Contracts, target *pyjson.Object, slot string) bool {
	typ := get(kidNamed(target, slot), "t")
	if typ == nil {
		typ = declaredType(ct, get(target, "t"), slot)
	}
	return box.SecretSlot(slot, typ)
}

// configReadback is the verdict of a templateConfig write: the propagated target must hold the
// value too.
func configReadback(c plan.Client, t *configTarget, valueType, wireType string, requested any, v string) (string, error) {
	if t == nil || v != "verified" {
		return v, nil
	}
	_, nodes, err := plan.Handle(c, t.ord, slotDepth(t.slot))
	if err != nil {
		return "", err
	}
	observed, err := plan.Observe(nodes, t.slot, valueType)
	if err != nil {
		return "", err
	}
	if wireType == facetsType {
		_, v = facetsReadback(observed, requested)
		return v, nil
	}
	return verdict(observed, requested), nil
}

// setSlotAnyPlanWith plans either form, then checks every propagated target against the write
// scope: the station writes it although the call names only the templateConfig.
func setSlotAnyPlanWith(c plan.Client, args *pyjson.Object, w *plan.State, _ *session.Session) (*plan.Planned, error) {
	p, err := setSlotAnyPlan(c, args)
	if err != nil || w == nil || w.Scope == nil {
		return p, err
	}
	plans := []*plan.Planned{p}
	if d, ok := p.Data.(*setSlotBatch); ok {
		plans = d.plans
	}
	for _, q := range plans {
		if t := q.Data.(setSlotData).config; t != nil {
			if err := w.Scope.Check(t.ord); err != nil {
				return nil, plan.ToolError(fmt.Sprintf(msgConfigScope, t.ord, t.slot, err.Error()))
			}
		}
	}
	return p, nil
}

// withKeys is base with the keys of extra added after its own.
func withKeys(base, extra *pyjson.Object) *pyjson.Object {
	for _, k := range extra.Keys() {
		v, _ := extra.Get(k)
		base.Set(k, v)
	}
	return base
}

// slotOrdInside reads a binding target given as a slot ORD (n4_apply re-points a copy's bindings
// so, #934): path is its station ORD ("" when the target is no slot ORD) and ok says it lies in the
// instance root (the templateConfig's parent) or below it.
func slotOrdInside(targetOrd, ordText string, cut int) (path string, ok bool) {
	tail := targetOrd[strings.LastIndex(targetOrd, "|")+1:]
	if cut < 0 || !strings.HasPrefix(tail, "slot:/") {
		return "", false
	}
	path, root := "station:|"+tail, ordText[:cut]
	return path, ord.PlainSlotOrd(path) && (path == root || strings.HasPrefix(path, root+"/"))
}
