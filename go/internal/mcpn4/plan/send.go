package plan

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/jsonrpc"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// sendAll is _send_all: the batch's ops in order; a failure at op k is its partial in-doubt
// error, except an explicit station refusal of op 1 that a read-back shows changed nothing.
func (e *Engine) sendAll(c Client, impl Impl, args *pyjson.Object, planned *Planned, batchID string) ([]any, error) {
	replies := []any{}
	defer planned.Wipe() // the secret lives only until the batch has been sent
	for i, op := range planned.Ops {
		if impl.Wire != nil {
			op = impl.Wire(planned, i, op)
		}
		reply, err := send(c, op)
		if err != nil {
			if len(replies) == 0 { // the first op: a station refusal may have changed nothing
				if refused := e.refused(c, impl, args, planned, batchID, err); refused != nil {
					return nil, refused
				}
			}
			return nil, e.inDoubtPartial(impl, planned, batchID, replies, err)
		}
		replies = append(replies, reply)
		if impl.Halt != nil && i+1 < len(planned.Ops) { // an op is still to be sent: may the batch go on?
			if why := impl.Halt(planned, replies); why != "" {
				return nil, e.inDoubtHalted(impl, planned, batchID, replies, why)
			}
		}
	}
	return replies, nil
}

// inDoubtPartial is _in_doubt_partial: op k of a multi-op batch failed after ops 0..k-1 were
// accepted. Their replies and inverse and an in-doubt result record go to the journal, so the
// batch never looks completed; a one-op batch keeps the plain in-doubt error (its intent
// without a result says everything).
func (e *Engine) inDoubtPartial(impl Impl, planned *Planned, batchID string, replies []any, why error) error {
	err := inDoubt(batchID, why)
	total, sent := len(planned.Ops), len(replies)
	if total == 1 {
		return err
	}
	inverse, shown := partialInverse(impl, planned, replies)
	done := "no op before it was sent"
	switch {
	case sent == 1:
		done = "op 1 was sent"
	case sent > 1:
		done = fmt.Sprintf("ops 1-%d were sent", sent)
	}
	err.Msg = fmt.Sprintf("%s; op %d of %d failed: %s and accepted by the station (replies: %s), op %d may or may not "+
		"have been applied and no later op was sent. Inverse of the sent ops: %s", err.Msg, sent+1, total, done,
		canonical(replies), sent+1, shown)
	if impl.Partial != nil {
		err.Msg += ". " + impl.Partial(planned, sent, why)
	}
	e.journalPartial(err, batchID, replies, inverse)
	return err
}

// inDoubtHalted is the in-doubt error of a batch Impl.Halt stopped after its accepted ops: why is
// the whole reason, the same record goes to the journal and no later op was sent.
func (e *Engine) inDoubtHalted(impl Impl, planned *Planned, batchID string, replies []any, why string) error {
	err := InDoubtBecause(batchID, why)
	inverse, _ := partialInverse(impl, planned, replies)
	e.journalPartial(err, batchID, replies, inverse)
	return err
}

// partialInverse is the inverse of the ops accepted so far and its text for the reply; "unknown" and
// no inverse when none can be built from these replies.
func partialInverse(impl Impl, planned *Planned, replies []any) ([]any, string) {
	head := *planned
	head.Ops = planned.Ops[:len(replies)]
	inverse, err := jsonrpc.Recover(func() ([]any, error) { return impl.inverse(&head, replies) })
	if err != nil {
		return []any{}, "unknown"
	}
	inverse = list(inverse)
	return inverse, canonical(inverse)
}

// journalPartial appends the in-doubt result record of a batch that stopped after len(replies) ops. The
// replies and the inverse go through the scrub filter first: a station may echo the secret in the
// reply of an op it accepted, and the journal is kept.
func (e *Engine) journalPartial(err *InDoubt, batchID string, replies, inverse []any) {
	sent := len(replies)
	if e.State.Journal.Append(obj("batch_id", batchID, "ts", session.Now(), "phase", "result",
		"accepted", e.scrubbed(replies), "inverse", e.scrubbed(inverse), "verdict", "unverified", "in_doubt", true,
		"sent", sent, "failed_op", sent)) != nil {
		err.Msg += " (the in-doubt result record could not be journaled)"
	}
}

// send is _send: an ssc op, a channel op (channel.go) or one sync op; a removal makes every
// cached handle stale.
func send(c Client, op any) (any, error) {
	o, _ := op.(*pyjson.Object) // every planned op is a dict
	if _, ok := o.Get("channel"); ok {
		return sendChannel(c, o)
	}
	if key, ok := o.Get("ssc"); ok {
		arg, _ := o.Get("arg")
		return c.SSC(pyjson.Str(key), arg)
	}
	reply, err := c.Sync(op)
	if nm, _ := o.Get("nm"); err == nil && nm == "v" {
		c.ClearHandles()
	}
	return reply, err
}
