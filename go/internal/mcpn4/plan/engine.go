package plan

import (
	"errors"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/jsonrpc"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/safety"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/token"
)

// Handler is _make_handler(name): the tool's pipeline plus its audit line.
func (e *Engine) Handler(name string, impl Impl) jsonrpc.Handler {
	return func(args *pyjson.Object) (*pyjson.Object, error) {
		batchID, shown := "", token.HideValues(args)                 // until the plan has read what the call writes
		out, err := jsonrpc.Recover(func() (*pyjson.Object, error) { // a panic is audited as an error
			out, id, err := e.process(name, impl, args, func() { shown = args })
			batchID = id
			return out, err
		})
		var running *Running
		if errors.As(err, &running) { // audited when it went out; the background work audits its end
			return running.Reply, nil
		}
		return e.finish(name, shown, batchID, out, err)
	}
}

// finish is the audit line of a call that ended, and the reply it gets: Handler's tail, and the
// end of a write that answered {state: running} first.
func (e *Engine) finish(name string, args *pyjson.Object, batchID string, out *pyjson.Object,
	err error) (*pyjson.Object, error) {
	var te *jsonrpc.ToolError
	var se *safety.Error
	var doubt *InDoubt
	var refused *Refused
	switch {
	case errors.As(err, &doubt): // the station call failed after the intent was journaled
		e.record(name, args, doubt.BatchID, "error", doubt.Msg)
		return nil, ToolError(e.Ctx.Scrub(doubt.Msg))
	case errors.As(err, &refused): // the station refused it and nothing was applied
		e.record(name, args, refused.BatchID, "refused", refused.Msg)
		return nil, ToolError(refused.Msg)
	case errors.As(err, &te) || errors.As(err, &se):
		e.record(name, args, nil, "refused", PyStr(err))
		return nil, ToolError(PyStr(err))
	case err != nil:
		e.record(name, args, nil, "error", PyType(err)+": "+PyStr(err))
		return nil, err
	}
	logged := true
	if batchID == "" {
		logged = e.record(name, args, nil, "planned", "dry run")
	} else {
		verdict, _ := out.Get("verdict")
		logged = e.record(name, args, batchID, "executed", "verdict="+pyjson.Str(verdict))
	}
	if !logged {
		warnings, _ := out.Get("warnings")
		list, _ := warnings.([]any)
		out.Set("warnings", append(list, "the audit log could not be written"))
	}
	return out, nil
}

// process is _process: the plan and either its dry run or its execution; batchID is "" for a
// dry run.
func (e *Engine) process(name string, impl Impl, args *pyjson.Object, planRead func()) (out *pyjson.Object,
	batchID string, err error) {
	w, sess := e.State, e.Ctx.Session
	dry := true
	if v, ok := args.Get("dry_run"); ok {
		dry = pyjson.Truthy(v)
	}
	client, tierBlock, err := e.preconditions(name, impl, args, dry)
	if err != nil {
		return nil, "", err
	}
	release, owned := func() {}, true
	if impl.Claim != nil && !dry {
		if release, err = impl.Claim(w, args); err != nil {
			return nil, "", err
		}
	}
	defer func() {
		if owned { // else the write's run releases it: it may go on after the reply
			release()
		}
	}()
	planned, err := e.planAndGuard(client, impl, args, sess)
	if err != nil {
		return nil, "", err
	}
	planRead()
	if planned.Nothing != nil {
		return planned.Nothing, "", nil
	}
	sent := false
	defer func() {
		if !sent {
			planned.Wipe() // a dry run or a refusal: the batch never took the secret
		}
	}()
	plan, planHash, err := Hashed(name, planned, sess)
	if err != nil {
		return nil, "", err
	}
	if dry {
		return e.dryRun(name, args, plan, planHash, tierBlock, list(planned.Inverse), planned.Preview, planned.Summary)
	}
	if err := e.spendToken(name, args, planHash, sess); err != nil {
		return nil, "", err
	}
	if len(planned.Secret) > 0 { // an executing call only, before any station text can be read, sent or answered
		e.Ctx.AddSecret(string(planned.Secret))
	}
	if batchID, err = e.journalIntent(name, planned, sess); err != nil {
		return nil, "", err
	}
	if spendsBudget(name) {
		w.WritesExecuted += planned.cost() // counted once sent, whatever the station answers
	}
	// From here on the batch exists: every failure is its in-doubt error, a panic (Python's
	// unexpected exception) too.
	sent = true                // the batch owns the secret from here: sendAll clears it
	budget := w.budgetReport() // read here: the write may still run when the reply goes out
	owned = false
	run := func() (*pyjson.Object, error) {
		defer release()
		out, err := jsonrpc.Recover(func() (*pyjson.Object, error) { return e.execute(client, impl, args, planned, batchID) })
		var doubt *InDoubt
		var refused *Refused
		if err != nil && !errors.As(err, &doubt) && !errors.As(err, &refused) {
			err = inDoubt(batchID, err)
		}
		e.addPersistence(name, client, out)
		if out != nil {
			out.Set("write_budget", budget)
		}
		return out, err
	}
	out, err = e.within(name, args, batchID, budget, run)
	return out, batchID, err
}
