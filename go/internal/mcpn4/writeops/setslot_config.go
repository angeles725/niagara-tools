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

// configTarget is the slot a templateConfig slot propagates to; secret says boundSecret holds for it.
type configTarget struct {
	ord, slot string
	secret    bool
}

func (t *configTarget) object() *pyjson.Object { return obj("ord", t.ord, "slot", t.slot) }

// bindingsOf are the targetOrd and targetSlot of each ConfigBinding that copies slot source of the
// templateConfig at cfg in nodes, in slot order; none when cfg is no templateConfig.
func bindingsOf(nodes *pyjson.Object, cfg, source string) (out [][2]string) {
	if pyjson.Str(get(box.Node(nodes, cfg), "t")) != templateConfigType {
		return nil
	}
	kids := box.Children(nodes, cfg)
	for _, name := range kids.Keys() {
		b := box.Children(nodes, joinPath(cfg, name))
		if pyjson.Str(get(box.Node(kids, name), "t")) == configBindingType &&
			pyjson.Str(box.ChildValue(b, "sourceSlot", "")) == source {
			out = append(out, [2]string{pyjson.Str(box.ChildValue(b, "targetOrd", "")),
				pyjson.Str(box.ChildValue(b, "targetSlot", ""))})
		}
	}
	return out
}

// configTargetOf is the target the slot (a path below the component at ordText) propagates to: the
// first binding of its templateConfig whose sourceSlot names it, as BTemplateConfig.changed returns
// after the first match; nil when no templateConfig holds the slot or no binding names it. A
// #Name/#DisplayName binding and a target handle not found inside the instance (the
// templateConfig's parent) are refused.
func configTargetOf(c plan.Client, ordText, slot string, nodes *pyjson.Object) (*configTarget, error) {
	// the plan's load (slotDepth) reaches each binding's own slots, as the depth-2 load of
	// n4_list_templates does
	holder, name := "", slot
	if i := strings.LastIndexByte(slot, '/'); i >= 0 {
		holder, name = slot[:i], slot[i+1:]
	}
	bindings := bindingsOf(nodes, holder, name)
	if len(bindings) == 0 {
		return nil, nil
	}
	if holder != "" {
		ordText += "/" + holder
	}
	targetOrd, targetSlot := bindings[0][0], bindings[0][1]
	if strings.HasPrefix(targetSlot, "#") {
		return nil, plan.ToolError(fmt.Sprintf(msgConfigAttribute, pyjson.StrRepr(slot), targetSlot, targetOrd))
	}
	path, instance, err := instanceTarget(c, ordText, targetOrd)
	if err != nil {
		return nil, err
	}
	cut := strings.LastIndexByte(ordText, '/')
	return &configTarget{path, targetSlot,
		boundSecret(contractsOf(c), instance, ordText[:cut], ordText[cut+1:], name)}, nil
}

// instanceTarget is the station ORD of the component the binding's target ORD names and the load of
// the instance, looked for in the instance root (the templateConfig's parent) and below it. A slot ORD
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
		return bySlot, nodes, nil
	case node == nil:
		return "", nil, plan.ToolError(fmt.Sprintf(msgConfigTarget, targetOrd, root, cfgInstanceDepth))
	case path == "":
		return root, nodes, nil
	}
	return root + "/" + path, nodes, nil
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
