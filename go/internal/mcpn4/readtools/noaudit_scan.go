package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The walk of n4_no_audit_slots: the components of the load down to depth, the slots each holds
// and the slots its type declares.

const noContractsNote = "the type contracts could not be read%s: a slot the station sends no flags for is left " +
	"undecided (counted in unknown_flags), and the declared flags of slots the load omits, actions and topics are not " +
	"listed; only the flags the station sent on a slot are reported"

// scanNoAudit loads base (properties of the components down to depth) and lists the slots flagged A.
func (t *Tools) scanNoAudit(base string, depth, maxComponents int) (*noAuditScan, error) {
	nodes, _, err := t.timedLoad(base, depth+1)
	if err != nil {
		return nil, err
	}
	s := &noAuditScan{r: &invReader{nodes: nodes}, notes: []string{}}
	why := s.r.loadContracts(t, depth)
	if s.r.ct == nil {
		reason := ""
		if why != "" {
			reason = " (the registry read failed)"
		}
		s.notes = append(s.notes, strings.Replace(noContractsNote, "%s", reason, 1))
	}
	kept := map[string]bool{}
	for _, path := range nodes.Keys() {
		node := box.Node(nodes, path)
		if path != "" && (!kept[parentPath(path)] || strings.Count(path, "/") >= depth) {
			continue
		}
		if yes, err := isComponent(node); path != "" && (err != nil || !yes) {
			continue
		}
		if s.components == maxComponents {
			s.cut = true
			break
		}
		kept[path] = true
		s.components++
		s.component(invSlotPath(base, path), path, node)
	}
	return s, nil
}

// component lists the flagged slots of the component at path: the slots the load holds, then the
// declared slots it omits (at their default) and the actions and topics.
func (s *noAuditScan) component(ord, path string, node *pyjson.Object) {
	kids := box.Children(s.r.nodes, path)
	held := map[string]bool{}
	for _, name := range kids.Keys() {
		held[name] = true
		s.slots++
		kid := box.Node(kids, name)
		if f, ok := lookup(kid, "f").(string); ok {
			s.check(ord, name, "property", f, "instance")
		} else if f, ok := s.r.declaredFlags(node, kid); ok {
			s.check(ord, name, "property", f, "contract")
		} else if s.r.ct == nil {
			s.unknown++ // no flags sent and no contract to say: never a guess
		}
	}
	if s.r.ct == nil {
		return
	}
	typ, _ := lookup(node, "t").(string)
	declared, err := s.r.ct.AllSlots(typ)
	if err != nil {
		return
	}
	for _, slot := range declared {
		name, _ := lookup(slot, "n").(string)
		if held[name] {
			continue
		}
		f, _ := lookup(slot, "f").(string)
		kind := map[string]string{"p": "property", "a": "action", "t": "topic"}[valueText(lookup(slot, "st"))]
		s.slots++
		s.check(ord, name, kind, f, "contract")
	}
}

// check records slot when flags holds the no-audit flag.
func (s *noAuditScan) check(ord, name, kind, flags, source string) {
	if strings.Contains(flags, noAuditFlag) {
		s.flag(ord, name, kind, flags, source)
	}
}
