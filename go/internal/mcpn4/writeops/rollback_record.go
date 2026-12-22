package writeops

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/ord"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// readRecord checks the journaled batch bid and reads what a rollback of it does: the recorded
// data, the inverse ops and the notes of what the batch did not record. It asks the station nothing.
func readRecord(j batchJournal, sess *session.Session, view *pyjson.Object,
	bid string) (d *rollbackData, ops, unrecorded []any, err error) {
	if st := get(view, "station_name"); !box.PyEqual(st, sess.StationName) {
		return nil, nil, nil, plan.ToolError(fmt.Sprintf("batch %s was recorded on station %s, this session is on %s",
			bid, pyjson.Repr(st), pyjson.Repr(sess.StationName)))
	}
	if err := j.EarlierRollbacks(bid); err != nil {
		return nil, nil, nil, err
	}
	inverse, err := items(orEmpty(get(view, "inverse")))
	if err != nil {
		return nil, nil, nil, err
	}
	if unrecorded, err = rollbackSecrets(bid, view, inverse); err != nil {
		return nil, nil, nil, err
	}
	ops, relinks, unlinked, err := inverseParts(inverse)
	if err != nil {
		return nil, nil, nil, err
	}
	outgoing, err := outgoingParts(inverse)
	if err != nil {
		return nil, nil, nil, err
	}
	flags, err := flagParts(get(view, "slot_flags"))
	if err != nil {
		return nil, nil, nil, err
	}
	if len(ops) == 0 {
		return nil, nil, nil, plan.ToolError("batch " + bid + " has no inverse recorded (verdict " +
			pyjson.Str(get(view, "verdict")) + "): nothing to roll back" + leftOut(unrecorded))
	}
	targets, err := recordedTargets(view, ops, bid)
	if err != nil {
		return nil, nil, nil, err
	}
	return &rollbackData{rollbackOf: bid, targets: targets, relinks: relinks, unlinked: unlinked,
		outgoing: outgoing, flags: flags, unrecorded: len(unrecorded) > 0}, ops, unrecorded, nil
}

// checkSameComponents checks, target by target, that it is inside today's scope (not the batch's)
// and still has the recorded handle.
func checkSameComponents(c plan.Client, scope *ord.Scope, view *pyjson.Object, ops []any, targets *pyjson.Object) error {
	for _, o := range targets.Keys() {
		if err := checkTargetScope(scope, o, get(targets, o), ops, get(view, "tool")); err != nil {
			return err
		}
		current, _, err := plan.Handle(c, o, 1)
		if err != nil {
			return err
		}
		if recorded := get(targets, o); !box.PyEqual(current, recorded) {
			return plan.ToolError(o + " now has handle " + pyjson.Str(current) + " but the batch recorded " +
				pyjson.Str(recorded) + ": the component was replaced, refusing")
		}
	}
	return nil
}

// targetOrds is the recorded targets read backwards: handle (as a dict key) -> ORD.
func targetOrds(targets *pyjson.Object) (map[string]string, error) {
	ordOf := map[string]string{}
	for _, o := range targets.Keys() {
		k, err := pyjson.DictKey(get(targets, o))
		if err != nil {
			return nil, unhashable(get(targets, o))
		}
		ordOf[k] = o
	}
	return ordOf, nil
}
