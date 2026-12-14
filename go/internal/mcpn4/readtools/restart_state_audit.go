package readtools

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_restart_state_audit (#1222): the stock kitControl and control objects that do not come back from a
// station restart in the state they had (block 1478, Niagara 4.14.0.162, from the Tridium source): a latch
// forgets its output, a counter, a one-shot and a latch clock restart their edge memory at false so an input
// that is true at start counts or fires again, a BooleanWritable skips its minimum off time at start unless
// a flag is set, a lead-lag loses its outputs and feedback inputs. Read-only: one BQL per type, one link scan;
// a type that answers no rows is count 0, a read that fails is not_checked. Nothing is called a fault: the
// summary says how many objects to review before a restart. No plan, no token, nothing journaled.

const (
	rsaDefaultLimit = 50
	rsaLinkDepth    = 3
	rsaBlock        = "block 1478 §1478.1"
	rsaNote         = "Nothing here is a fault: these are objects whose state a restart does not keep. Links are read %d level(s) below " +
		"the base, and a link whose source the scan did not load is not followed, so a finding can be missing (%d such link(s))."
	rsaLiveCheck = "Read on a 4.15.6.20 station (#1222): the types exist (kitControl:Sequence is the abstract parent of SequenceBinary and " +
		"the like, which a BQL on it returns), and countUp, countDown, clock, in, minInactiveTime and setMinInactiveTimeOnStart are " +
		"slots; `in` is a word of BQL and is sent quoted; a lead-lag has outA to outJ and one feedback input. Not seen: a one-shot, " +
		"counter or latch whose input was true (check a on a real object)."
)

// rsaClass is one kind of stateful object: its types (one BQL each), the edge inputs it remembers, the other
// slots read, and what a restart does to it.
type rsaClass struct {
	name    string
	types   []string
	edge    []string
	slots   []string
	restart string
}

var rsaClasses = []rsaClass{
	{"latch", []string{"kitControl:BooleanLatch", "kitControl:Latch"}, []string{"clock"}, nil,
		"out and clock are transient: the output restarts at its starting value and the edge memory at false"},
	{"counter", []string{"kitControl:Counter"}, []string{"countUp", "countDown"}, nil,
		"out is saved but the edge memory restarts at false and start does nothing: an input true at start counts again"},
	{"one_shot", []string{"kitControl:OneShot"}, []string{"in"}, nil,
		"out is transient and the edge memory restarts at false: an input true at start fires again"},
	{"lead_lag", []string{"kitControl:LeadLagRuntime"}, nil, nil, "outputs and feedback inputs are transient"},
	{"sequence", []string{"kitControl:Sequence"}, nil, nil, "outputs are set to zero at start"},
	{"boolean_writable", []string{"control:BooleanWritable"}, nil, []string{"minInactiveTime", "setMinInactiveTimeOnStart"},
		"the minimum off time is not applied at start unless setMinInactiveTimeOnStart is true (false unless set)"},
}

// RestartStateAudit is n4_restart_state_audit.
func (t *Tools) RestartStateAudit(args *pyjson.Object) (*pyjson.Object, error) {
	base := strArg(args, "base", RootOrd)
	slot, err := bql.BaseSlot(base)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	limit, scope := intArg(args, "limit", rsaDefaultLimit), bql.StationSlot+slot
	r := &rsaRun{t: t, objects: map[string][]*pyjson.Object{}}
	classes, unchecked := pyjson.NewObject(), []any{}
	for _, c := range rsaClasses {
		view, err := r.read(scope, c)
		if err != nil {
			return nil, err
		}
		classes.Set(c.name, view)
		if lookup(view, "status") == notChecked {
			unchecked = append(unchecked, c.name)
		}
	}
	if err := r.scan(scope); err != nil {
		return nil, err
	}
	if r.linksErr != "" {
		unchecked = append(unchecked, "link_scan")
	}
	r.judge()
	t.recordRead("n4_restart_state_audit", "base", args, len(r.findings))
	return obj("base", base, "status", "ok", "summary", fmt.Sprintf("%d object(s) to review before a restart", len(r.findings)),
		"classes", classes, "findings", itemGroup(r.findings, limit, false), "not_checked", unchecked,
		"link_scan", r.linkView(), "note", fmt.Sprintf(rsaNote, rsaLinkDepth, r.outside), "live_check", rsaLiveCheck), nil
}
