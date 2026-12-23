package writeops

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// Rollback is n4_rollback: the recorded inverse of a journaled batch, run as a new batch linked
// to it. A re-created subtree gets one add per nested component and its links back as ops of
// the same batch (Run); the read-back reports what the snapshot could not bring back.
var Rollback = plan.Impl{ScopeOrds: func(*pyjson.Object) []any { return nil }, PlanWith: rollbackPlan,
	Run: rollbackRuns, Inverse: rollbackInverse, Readback: rollbackReadbackCopies, Claim: claimRollback}

// rollbackData is the plan's private data; the runs fill created, the frozen checks, the
// skipped relinks and the relink report for the read-back.
type rollbackData struct {
	rollbackOf                    string
	targets                       *pyjson.Object
	relinks, unlinked, components []any
	outgoing                      []any             // the outgoing links a remove recorded (rollback_outgoing.go)
	outgoingSent, outgoingSkipped []any             // filled by the runs for the read-back
	ordOf                         map[string]string // handle (as a dict key) -> ORD
	unrecorded                    bool              // the batch recorded no secret: partial at best
	flags                         []any             // the slot flags a remove recorded (rollback_slot_flags.go)
	created, frozenChecks         []any             // created: an ORD per spec, nil when skipped
	frozenRefused                 map[string][]any  // frozen path -> the frozen-config sets refused
	hasCreated                    bool
	skipped                       []any
	report                        *pyjson.Object
	copies                        []any // per-copy verdicts of an in-doubt replication's rollback (rollback_replica.go)
}

// rollbackPlan is _rollback_plan: the journal checks, the station check of every recorded
// target under today's scope, the unchanged-since check of restored slots, then one add per
// nested component and the scope of every re-created component and relink end (no budget: a
// rollback is outside --max-writes, plan.spendsBudget).
func rollbackPlan(c plan.Client, args *pyjson.Object, w *plan.State, sess *session.Session) (*plan.Planned, error) {
	j, ok := w.Journal.(batchJournal)
	if !ok {
		return nil, &plan.PyError{Type: "AttributeError", Msg: "the journal cannot be read"}
	}
	bidArg, _ := args.Get("batch_id")
	view, err := j.RollbackTarget(bidArg)
	if err != nil {
		return inDoubtReplicaOr(c, w, sess, j, bidArg, err)
	}
	bid := bidArg.(string)
	d, ops, unrecorded, err := readRecord(j, sess, view, bid)
	if err != nil {
		return nil, err
	}
	if err := checkSameComponents(c, w.Scope, view, ops, d.targets); err != nil {
		return nil, err
	}
	ids, _ := get(view, "identities").([]any)
	unidentified, err := sameThings(c, d.targets, ops, ids)
	if err != nil {
		return nil, err
	}
	chain, _ := args.Get("chain")
	chained, err := laterWork(c, w, view, ops, d.targets, bid, chain == true)
	if err != nil {
		return nil, err
	}
	if err := roleRollbackGuard(c, view, ops, d.targets); err != nil {
		return nil, err
	}
	if err := userRollbackGuard(c, view, ops, d.targets); err != nil {
		return nil, err
	}
	chainText, err := chainPlanNote(view, ops, d, chained, chain == true)
	if err != nil {
		return nil, err
	}
	if err := unchangedSince(c, view, ops, d.targets); err != nil {
		return nil, err
	}
	if err := flagsUnchangedSince(c, view, ops, d.targets); err != nil {
		return nil, err
	}
	oracle := registryOracle(c, opBodies(ops)...)
	components, own, err := restoreOps(c, ops, oracle)
	if err != nil {
		return nil, err
	}
	d.components = components
	if err := checkRestoredEnds(w, d.targets, ops, own, components, d.relinks); err != nil {
		return nil, err
	}
	if err := checkOutgoingEnds(w.Scope, d.targets, own, d.outgoing); err != nil {
		return nil, err
	}
	if d.ordOf, err = targetOrds(d.targets); err != nil {
		return nil, err
	}
	planInverse := []any{}
	if len(own) == len(ops) {
		planInverse = own
	}
	keys := obj("rollback_of", bid, "relinks", list(d.relinks), "unlinked_inputs", list(d.unlinked), "components", list(components),
		plan.SecretsKey, get(view, plan.SecretsKey))
	notes := rollbackPlanNotes(view, ops, own, d, unrecorded)
	if note := oracle.FallbackNote(); note != "" {
		notes = append(notes, note)
	}
	if chainText != "" {
		notes = append(notes, chainText)
	}
	p := &plan.Planned{Ops: ops, Inverse: planInverse, Notes: notes, Targets: d.targets, Keys: keys, Data: d}
	sayUnidentified(p, unidentified)
	return p, nil
}
