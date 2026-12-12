package plan

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/jsonrpc"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/ord"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// Planned is what a tool's plan returns (tools_write.Planned): the exact ops and inverse, both
// hashed into the token (the inverse without its `prior` values), human notes, the ORD ->
// handle targets the intent records, the PlanKeys and IntentKeys the token and the intent carry
// (Python keeps them in the plan's data), and the private data its read-back needs. HashInverse,
// when not nil, is the inverse the plan shows and the token hashes instead of Inverse: the same
// entries with the values of runtime slots left out (writeops.runtimeSlot), which change by
// timing alone; the journal keeps Inverse whole.
type Planned struct {
	Ops, Inverse, Notes []any
	HashInverse         []any
	Targets, Keys       *pyjson.Object
	Data                any
	// Writes is what executing the batch spends of --max-writes: 0 counts as one write, the
	// cost of an ordinary batch; a bulk tool sets one per station change (n4_replicate_points).
	Writes int
	// Nothing, when not nil, is a plan with nothing to do: the engine returns it as the reply,
	// with no token, no journal and no station call (n4_ack_alarm's selection matching nothing).
	Nothing *pyjson.Object
	// Preview, when not nil, is volatile state shown to the operator (a link source's current
	// value): its keys join the dry-run reply, never the hashed plan, so a token stays valid while
	// that state moves.
	Preview *pyjson.Object
	// ReplyKeys, when not nil, are keys the executing reply adds at its top level, after the
	// read-back: facts of the batch that are not part of what the read-back compares (a note about
	// the export of what was written). The planner sets some, the read-back may set more; the hashed
	// plan never holds them, so a note that belongs in the plan is also a Notes entry.
	ReplyKeys *pyjson.Object
	// Summary, when not nil, replaces plan.inverse in the dry-run reply (compact=true): the
	// hash and the journal keep the whole inverse, so the token and the rollback are unchanged.
	Summary *pyjson.Object
	// HashExtra, when not empty, is folded into the plan hash and shown nowhere: the fingerprint of
	// a secret the plan carries only as a placeholder (n4_create_user's password), so a token
	// refuses when the secret changed since the dry run.
	HashExtra string
	// Secret, when not empty, is a value the plan never shows or journals and the batch sends in
	// place of an op's placeholder (Impl.Wire). The engine adds it to the filter that scrubs
	// station text before anything is sent and clears it once the batch has been sent, or is not.
	Secret []byte
}

// Wipe clears the secret the plan holds.
func (p *Planned) Wipe() {
	for i := range p.Secret {
		p.Secret[i] = 0
	}
}

// Impl is one write tool (_Impl): the ORDs its scope check covers, its plan (reads only; PlanWith
// instead when it also reads the write state and session, Python's needs_ctx), the inverse it
// journals (nil: the planned one; else built from the station's replies, where an error means
// the reply cannot be trusted), the recover hook of such a reply (nil: none), the follow-up
// runs of the same batch (nil: none), its read-back, and the check that nothing of a batch the
// station refused was applied (nil: a refusal stays in-doubt).
type Impl struct {
	ScopeOrds func(args *pyjson.Object) []any
	// ScopeCheck, when set, replaces the ScopeOrds check: a tool whose scope rule is more than
	// "every listed ORD under a prefix" (create may make the scope root, a link is scoped on its target).
	ScopeCheck func(s *ord.Scope, args *pyjson.Object) error
	Plan       func(c Client, args *pyjson.Object) (*Planned, error)
	PlanWith   func(c Client, args *pyjson.Object, w *State, sess *session.Session) (*Planned, error)
	Run        func(b *Batch, p *Planned, replies []any) (*Runs, error)
	Inverse    func(p *Planned, replies []any) ([]any, error)
	Recover    func(c Client, args *pyjson.Object, p *Planned, replies []any) (observed any, inverse []any, err error)
	Readback   func(c Client, args *pyjson.Object, p *Planned, replies, inverse []any) (requested, accepted, observed any, verdict string, err error)
	// Unapplied reads back the batch's targets after the station refused its first op: true only
	// when the observation shows none of its ops applied.
	Unapplied func(c Client, args *pyjson.Object, p *Planned) (bool, error)
	// Wire, when set, is the op the wire carries for planned op i: the op itself, or a copy with
	// the plan's Secret put in place of its placeholder. The plan, the journal and every reply keep
	// the planned op.
	Wire func(p *Planned, i int, op any) any
	// Halt, when set, is asked after each accepted op that is not the last, with the replies so far:
	// a non-empty text stops the batch there, no later op is sent, and the batch is in-doubt with
	// that text as its whole reason (a reply that says the next ops would hit another target).
	Halt func(p *Planned, replies []any) string
	// Partial, when set, is the sentence an in-doubt multi-op batch adds when only `sent` of its ops
	// were accepted and the next one failed with why: what state the station is left in.
	Partial func(p *Planned, sent int, why error) string
}

// Batch is one executing batch as its follow-up runs see it: the station client, the write
// state (scope, journal, budget) and the batch id.
type Batch struct {
	Client Client
	State  *State
	ID     string
}

// Runs is what follow-up runs leave for the execution (_run_components, _run_relinks): the
// frozen children not re-created (echoed when any), the relink report the result records (nil:
// no relinks), the inverse of the links created (journaled before the tool's own) and whether
// a relink reply was ambiguous (the batch is in-doubt).
type Runs struct {
	Frozen  []any
	Report  *pyjson.Object
	Inverse []any
	Doubt   bool
}

// Engine runs the write tools of one server process.
type Engine struct {
	Ctx   *session.Context
	State *State
	// ReplyBudget is how long an executing write may run before its reply goes out as
	// {state: running, batch_id} (#925); zero runs it to its end first. Background is the serve
	// loop's (jsonrpc.Server.Background): the write finishes there before the next request.
	ReplyBudget time.Duration
	Background  *jsonrpc.Background
}

// Hashed is the plan a confirmation token authorizes and its plan_hash, the sha256 hex of its
// canonical JSON. It names the station session (audit F1): a token cannot execute after a
// reconnect or on another station.
func Hashed(name string, p *Planned, sess *session.Session) (*pyjson.Object, string, error) {
	inverse := p.Inverse
	if p.HashInverse != nil {
		inverse = p.HashInverse
	}
	plan := obj("tool", name, "ops", list(p.Ops), "inverse", HashedInverse(list(inverse)), "notes", list(p.Notes),
		"station", obj("name", sess.StationName, "base_url", sess.BaseURL, "session_id", sess.SessionID))
	withKeys(plan, p, PlanKeys)
	canon, err := pyjson.Marshal(plan, pyjson.Canonical)
	if err != nil {
		return nil, "", err
	}
	if p.HashExtra != "" {
		canon = append(append(canon, 0), p.HashExtra...)
	}
	sum := sha256.Sum256(canon)
	return plan, hex.EncodeToString(sum[:]), nil
}

// summarised is plan with its inverse replaced, in place, by inverse_summary.
func summarised(plan, summary *pyjson.Object) *pyjson.Object {
	out := pyjson.NewObject()
	for _, k := range plan.Keys() {
		v, _ := plan.Get(k)
		if k == "inverse" {
			k, v = "inverse_summary", summary
		}
		out.Set(k, v)
	}
	return out
}

func (e *Engine) dryRun(name string, args, plan *pyjson.Object, planHash, tierBlock string, inverse []any,
	extra, summary *pyjson.Object) (*pyjson.Object, string, error) {
	tok, expires, err := e.State.Tokens.Issue(name, args, planHash)
	if err != nil {
		return nil, "", err
	}
	e.State.noteIssued(tok, e.Ctx.Session.SessionID)
	if summary != nil {
		plan = summarised(plan, summary)
	}
	out := obj("dry_run", true, "plan", plan, "plan_hash", planHash, "confirmation_token", tok, "expires_at", expires,
		"write_budget", e.State.budgetReport())
	preview, err := LinkInputValues(inverse)
	if err != nil {
		return nil, "", err
	}
	if len(preview) > 0 { // volatile: shown to the operator, outside what the token authorizes
		out.Set("link_input_values", preview)
	}
	if extra != nil { // volatile, like link_input_values: outside the hash
		for _, k := range extra.Keys() {
			if _, taken := out.Get(k); !taken {
				v, _ := extra.Get(k)
				out.Set(k, v)
			}
		}
	}
	if tierBlock != "" { // outside the plan hash: the gate is policy, not part of the plan
		sess := e.Ctx.Session
		var version any
		if sess.Version != "" {
			version = sess.Version
		}
		out.Set("tier_gate", obj("tier", sess.Tier, "version", version, "would_block", true, "reason", tierBlock))
	}
	return out, "", nil
}
