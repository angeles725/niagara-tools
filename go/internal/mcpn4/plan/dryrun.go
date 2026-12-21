package plan

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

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
