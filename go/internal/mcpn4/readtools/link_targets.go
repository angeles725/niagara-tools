package readtools

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// linkTargets says what a scanned link writes into: the type of its target component and, from the type
// registry, whether its target slot is an action (a load carries no actions). It reads each type once.
type linkTargets struct {
	nodes     *pyjson.Object
	contracts *plan.Contracts // nil when the client cannot read the type registry
}

// newLinkTargets is the judge of the links of one scan whose nodes are given.
func (t *Tools) newLinkTargets(nodes *pyjson.Object) *linkTargets {
	lt := &linkTargets{nodes: nodes}
	if tl, ok := t.Ctx.Session.Client.(plan.TypeLoader); ok {
		lt.contracts = plan.NewContracts(tl)
	}
	return lt
}

// targetType is the type of the component l writes into ("" when the load does not give it).
func (lt *linkTargets) targetType(l link) string {
	spec, _ := lookup(box.Node(lt.nodes, l.targetRel), "t").(string)
	return spec
}

// isAction says whether the target slot of l is an action; known is false when the registry cannot say (no
// registry, a type it does not describe, or a slot no type declares: a dynamic property looks the same).
func (lt *linkTargets) isAction(l link) (action, known bool) {
	slot, _ := l.targetSlot.(string)
	if lt.contracts == nil || lt.targetType(l) == "" || slot == "" {
		return false, false
	}
	declared, err := lt.contracts.AnySlot(lt.targetType(l), slot)
	if err != nil || declared == nil {
		return false, false
	}
	return lookup(declared, "st") == "a", true
}
