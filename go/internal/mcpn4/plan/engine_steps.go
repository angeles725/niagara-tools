package plan

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/safety"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// The steps of process, in the order it takes them.

// preconditions is what must hold before anything is planned. tierBlock is why this station
// takes no write, "" when it does: a dry run goes on and reports it.
func (e *Engine) preconditions(name string, impl Impl, args *pyjson.Object, dry bool) (client Client, tierBlock string, err error) {
	w, sess := e.State, e.Ctx.Session
	if sess == nil {
		return nil, "", ToolError(safety.ReasonNotConnected + ": call n4_connect first")
	}
	if !sess.IdentityVerified {
		return nil, "", ToolError(safety.ReasonIdentity + ": reconnect with n4_connect and pass " +
			"expected_station=<the station's stationName> before any write")
	}
	tierBlock = e.Ctx.TierBlock(sess) // METHODOLOGY section 5: a dry run is still allowed
	if tierBlock != "" && !dry {
		return nil, "", ToolError(tierBlock)
	}
	if spendsBudget(name) && w.WritesExecuted >= w.MaxWrites {
		return nil, "", budgetRefusal(w.MaxWrites)
	}
	if err := checkScope(impl, w.Scope, args); err != nil {
		return nil, "", err
	}
	client, ok := sess.Client.(Client)
	if !ok {
		return nil, "", &PyError{Type: "AttributeError", Msg: "the station client cannot write"}
	}
	return client, tierBlock, nil
}

// planAndGuard is the tool's plan and the checks on it, before the token, the journal and the wire.
func (e *Engine) planAndGuard(client Client, impl Impl, args *pyjson.Object,
	sess *session.Session) (planned *Planned, err error) {
	if impl.PlanWith != nil {
		planned, err = impl.PlanWith(client, args, e.State, sess)
	} else {
		planned, err = impl.Plan(client, args)
	}
	if err == nil {
		err = checkChannelOps(planned.Ops) // before the token and the journal: nothing planned
	}
	if err == nil {
		err = guardSecrets(impl, planned) // before the token, the journal and the wire
	}
	if err != nil {
		return nil, err
	}
	return planned, nil
}

// spendToken consumes the confirmation token of the plan hashed as planHash.
func (e *Engine) spendToken(name string, args *pyjson.Object, planHash string, sess *session.Session) error {
	w := e.State
	if err := w.checkStateFiles(); err != nil { // a loose file fails before the token and any send
		return err
	}
	tok, _ := args.Get("confirmation_token")
	if err := w.Tokens.Consume(name, args, planHash, tok); err != nil {
		return w.offerReplan(err, name, tok, sess.SessionID)
	}
	w.forgetIssued(tok)
	return nil
}

// journalIntent writes the batch's intent ahead of its ops and returns its id.
func (e *Engine) journalIntent(name string, planned *Planned, sess *session.Session) (string, error) {
	batchID := e.State.NewBatchID()
	targets := planned.Targets
	if targets == nil {
		targets = pyjson.NewObject()
	}
	intent := obj("batch_id", batchID, "ts", session.Now(), "tool", name, "ops", e.scrubbed(list(planned.Ops)),
		"inverse_plan", e.scrubbed(list(planned.Inverse)), "station_name", sess.StationName, "phase", "intent", "targets", targets)
	withKeys(intent, planned, IntentKeys)
	if e.State.Journal.Append(intent) != nil { // write-ahead: no intent on disk, no op on the wire
		return "", ToolError("nothing was sent: the journal intent could not be written (batch " + batchID +
			"); the confirmation token is spent, run the dry run again" + e.notSent(batchID))
	}
	return batchID, nil
}
