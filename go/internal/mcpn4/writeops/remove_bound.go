package writeops

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// hideRemovedConfigs hides what a removal holds of the config slots boundSecret holds for, as a
// copy does. nodes is the load of what is removed; holder that of its component, a templateConfig
// when the removed plain slot is one of its config slots.
func hideRemovedConfigs(c plan.Client, nodes, holder *pyjson.Object, plain bool, parentOrd, nm, childOrd string) error {
	if plain {
		if get(box.Node(holder, ""), "t") != templateConfigType {
			return nil
		}
		slot := pyjson.NewObject()
		slot.Set(nm, box.Node(nodes, ""))
		return hideInInstance(c, parentOrd, slot)
	}
	for _, path := range nodes.Keys() {
		if get(box.Node(nodes, path), "t") != templateConfigType {
			continue
		}
		cfgOrd := childOrd
		if path != "" {
			cfgOrd += "/" + path
		}
		if err := hideInInstance(c, cfgOrd, box.Children(nodes, path)); err != nil {
			return err
		}
	}
	return nil
}

// hideInInstance judges slots of the templateConfig at cfgOrd in the load of its instance: a
// binding's target can lie outside what is removed.
func hideInInstance(c plan.Client, cfgOrd string, slots *pyjson.Object) error {
	cut := strings.LastIndexByte(cfgOrd, '/')
	instance, err := c.LoadTree(cfgOrd[:cut], cfgInstanceDepth, box.LoadOptions{})
	if err != nil {
		return err
	}
	hideBound(contractsOf(c), slots, instance, cfgOrd[:cut], cfgOrd[cut+1:])
	return nil
}
