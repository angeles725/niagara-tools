package writeops

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The steps of take over the children of one component.

// drivenInputs are the inputs (as dict keys) that a link among children drives.
func (s *snapshot) drivenInputs(children []*pyjson.Object, depth int) (map[string]bool, error) {
	driven := map[string]bool{}
	for _, c := range children {
		if !isLink(get(c, "t")) {
			continue
		}
		for _, k := range s.linkKids(c, depth) {
			if name(k) == "targetSlotName" {
				key, err := pyjson.DictKey(get(k, "v"))
				if err != nil {
					t := plan.TypeName(get(k, "v"))
					return nil, &plan.PyError{Type: "TypeError", Msg: "cannot use '" + t + "' as a set element (unhashable type: '" + t + "')"}
				}
				driven[key] = true
			}
		}
	}
	return driven, nil
}

// recordLink keeps apart a link held by the component at path.
func (s *snapshot) recordLink(link *pyjson.Object, path string, depth int) {
	slots := pyjson.NewObject()
	for _, k := range s.linkKids(link, depth) {
		slots.Set(name(k), get(k, "v"))
	}
	s.links = append(s.links, &linkRec{targetPath: path, sourceOrd: get(slots, "sourceOrd"),
		sourceSlot: get(slots, "sourceSlotName"), targetSlot: get(slots, "targetSlotName")})
}

// leftOut says that the body does not carry child of node: a secret, whose path is recorded,
// or an output that the station computes and no link reads.
func (s *snapshot) leftOut(node, child *pyjson.Object, childPath string, driven bool) bool {
	n := name(child)
	if isSecret(s.ct, node, n, child) {
		s.secrets = append(s.secrets, childPath)
		return true
	}
	return runtimeOutputSlots[n] && statusType(get(child, "t")) && !driven && !s.keepsOutput(node, child)
}

// takeKid is the body of child, a child of node, which was cut to depth.
func (s *snapshot) takeKid(node, child *pyjson.Object, childPath string, depth int) (*pyjson.Object, error) {
	kid, err := s.take(child, childPath, s.below(child, depth))
	if err != nil {
		return nil, err
	}
	if _, has := kid.Get("v"); has && (get(kid, "t") == "baja:Status" || name(child) == "status" && statusType(get(node, "t"))) {
		// keep the configured status bits (null, disabled...), drop runtime facets after ';'
		kid.Set("v", strings.SplitN(pyjson.Str(get(kid, "v")), ";", 2)[0])
	}
	if s.runtimeSlot(node, child) {
		if s.runtime == nil {
			s.runtime = map[*pyjson.Object]bool{}
		}
		s.runtime[kid] = true
	}
	return kid, nil
}
