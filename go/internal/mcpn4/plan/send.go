package plan

import (
	"errors"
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
			return nil, e.inDoubtPartial(c, impl, planned, batchID, replies, err)
		}
		replies = append(replies, reply)
		if impl.Halt != nil && i+1 < len(planned.Ops) { // an op is still to be sent: may the batch go on?
			if why := impl.Halt(planned, replies); why != "" {
				return nil, e.inDoubtHalted(c, impl, planned, batchID, replies, why)
			}
		}
	}
	return replies, nil
}

// inDoubtPartial is _in_doubt_partial: op k of a multi-op batch failed after ops 0..k-1 were
// accepted. Their replies and inverse and an in-doubt result record go to the journal, so the
// batch never looks completed; a one-op batch keeps the plain in-doubt error (its intent
// without a result says everything).
func (e *Engine) inDoubtPartial(c Client, impl Impl, planned *Planned, batchID string, replies []any, why error) error {
	err := inDoubt(batchID, why)
	total, sent := len(planned.Ops), len(replies)
	if total == 1 {
		return err
	}
	inverse, doubt, unbuilt := partialInverse(impl, planned, replies)
	shown := "unknown"
	if unbuilt == nil {
		shown = canonical(inverse)
	}
	mark := fmt.Sprintf("Op %d, in doubt, has no inverse listed here: inspect the station", sent+1)
	if len(doubt) > 0 {
		mark = fmt.Sprintf("Inverse of op %d, in doubt (apply it only if a read-back shows that op was applied): %s",
			sent+1, canonical(doubt))
	}
	done := "no op before it was sent"
	switch {
	case sent == 1:
		done = "op 1 was sent"
	case sent > 1:
		done = fmt.Sprintf("ops 1-%d were sent", sent)
	}
	err.Msg = fmt.Sprintf("%s; op %d of %d failed: %s and accepted by the station (replies: %s), op %d may or may not "+
		"have been applied and no later op was sent. Inverse of the sent ops: %s. %s", err.Msg, sent+1, total, done,
		canonical(replies), sent+1, shown, mark)
	if impl.Partial != nil {
		err.Msg += ". " + impl.Partial(planned, sent, why)
	}
	e.journalPartial(c, planned, err, batchID, replies, inverse)
	return err
}

// inDoubtHalted is the in-doubt error of a batch Impl.Halt stopped after its accepted ops: why is
// the whole reason, the same record goes to the journal and no later op was sent.
func (e *Engine) inDoubtHalted(c Client, impl Impl, planned *Planned, batchID string, replies []any, why string) error {
	err := InDoubtBecause(batchID, why)
	inverse, _, _ := partialInverse(impl, planned, replies) // no op is in doubt: none after these was sent
	e.journalPartial(c, planned, err, batchID, replies, inverse)
	return err
}

// partialInverse is the inverse of the ops accepted so far (empty, never nil) and, apart, the entries
// of a planned inverse that undo the next op. An inverse built from replies has none for that op: its
// reply never came. An error means the inverse of the accepted ops cannot be built.
func partialInverse(impl Impl, planned *Planned, replies []any) (sent, doubt []any, err error) {
	defer func() { sent, doubt = restored(sent), restored(doubt) }() // the error text lists them too
	sent = []any{}
	k := len(replies)
	if impl.Inverse == nil {
		if len(planned.Undoes) != len(planned.Inverse) {
			return sent, nil, errors.New("the plan does not say which op each inverse entry undoes")
		}
		for i, e := range planned.Inverse {
			switch at := planned.Undoes[i]; {
			case at < k:
				sent = append(sent, e)
			case at == k:
				doubt = append(doubt, e)
			}
		}
		return sent, doubt, nil
	}
	if k == 0 {
		return sent, nil, nil
	}
	head := *planned
	head.Ops = planned.Ops[:k]
	built, err := jsonrpc.Recover(func() ([]any, error) { return impl.Inverse(&head, replies) })
	if err != nil {
		return sent, nil, err
	}
	return list(built), nil, nil
}

// journalPartial appends the in-doubt result record of a batch that stopped after len(replies) ops. The
// replies and the inverse go through the scrub filter first: a station may echo the secret in the
// reply of an op it accepted, and the journal is kept.
func (e *Engine) journalPartial(c Client, planned *Planned, err *InDoubt, batchID string, replies, inverse []any) {
	sent := len(replies)
	record := obj("batch_id", batchID, "ts", session.Now(), "phase", "result",
		"accepted", e.scrubbed(replies), "inverse", e.scrubbed(inverse), "verdict", "unverified", "in_doubt", true,
		"sent", sent, "failed_op", sent)
	if ids, _ := recordable(c, planned.Targets, inverse); ids != nil {
		record.Set("identities", ids)
	}
	if e.State.Journal.Append(record) != nil {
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
