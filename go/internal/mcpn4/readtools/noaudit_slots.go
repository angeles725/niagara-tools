package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_no_audit_slots (#1187 part b): the slots that carry the no-audit flag A below a base. A slot
// with that flag leaves the station's audit trail (neither a write to it nor an invocation of it is
// recorded), and n4_set_flags can add it behind allow_no_audit. Read-only: no plan, no token,
// nothing journaled. One BOX load of the subtree; no BQL: no slot-flags column of a BQL select is
// known, so the load is the route that is known to carry them.

// Bounds of n4_no_audit_slots.
const (
	NoAuditDefaultDepth      = 6
	NoAuditDefaultComponents = 20000
	noAuditFlag              = "A"
)

// noAuditHow says how the flags were read, as the reply gives it.
const noAuditHow = "one BOX load of base (not BQL: no slot-flags column is known): the flags the station sends on a " +
	"slot (flags_source instance); for a slot it sends none for, the flags its type contract declares (flags_source " +
	"contract), read from the station's type registry; actions and topics are not in the load, so only their " +
	"declared flags are known"

// NoAuditSlots is n4_no_audit_slots.
func (t *Tools) NoAuditSlots(args *pyjson.Object) (*pyjson.Object, error) {
	base := strArg(args, "base", RootOrd)
	if !strings.HasPrefix(base, "station:") {
		return nil, toolError("base must be a station ORD such as %s, got %s", pyjson.StrRepr(RootOrd), pyjson.StrRepr(base))
	}
	depth := intArg(args, "depth", NoAuditDefaultDepth)
	scan, err := t.scanNoAudit(base, depth, intArg(args, "max_components", NoAuditDefaultComponents))
	if err != nil {
		return nil, err
	}
	return obj("base", base, "depth", depth, "slots", scan.found, "counts", scan.counts(), "truncated", scan.cut,
		"how_read", noAuditHow, "notes", strs(scan.notes)), nil
}

// noAuditScan is one read: the flagged slots and what the read could and could not decide.
type noAuditScan struct {
	r          *invReader
	found      []any
	components int
	slots      int
	unknown    int
	cut        bool
	notes      []string
}

func (s *noAuditScan) counts() *pyjson.Object {
	return obj("components_scanned", s.components, "slots_scanned", s.slots, "flagged", len(s.found),
		"unknown_flags", s.unknown)
}

// flag adds one flagged slot to the reply.
func (s *noAuditScan) flag(component, slot, kind, flags, source string) {
	s.found = append(s.found, obj("component", component, "slot", slot, "kind", kind, "flags", flags,
		"flags_source", source))
}
