package plan

import (
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// SecretsKey names, in a plan and its journal intent, the slots whose secret the batch did not record.
const SecretsKey = "secrets_not_restored"

// guardSecrets is the one guarantee, for every write tool, that no secret and no mask standing for one
// reaches the token, the journal or the station. An op, or a follow-up step the plan's keys hold, that
// writes either is refused without the value. An inverse leaves out what it cannot restore, listed
// under SecretsKey. n4_create_user keeps its own path: its op holds a placeholder that Impl.Wire
// replaces with Planned.Secret.
func guardSecrets(impl Impl, p *Planned) error {
	for i, op := range p.Ops {
		if impl.Wire != nil && impl.Wire(p, i, op) != op {
			continue
		}
		if held := secretSlots(op); len(held) > 0 {
			return secretRefusal(p.Targets, op, held[0])
		}
	}
	if p.Keys != nil {
		for _, k := range p.Keys.Keys() {
			if held := secretSlots(get(p.Keys, k)); len(held) > 0 {
				return secretRefusal(nil, nil, held[0])
			}
		}
	}
	return restorable(p)
}

// restorable drops from the inverses of p each re-add of a secret slot and each recorded link value
// that is one. An inverse that would set a secret slot means the batch writes it: refused.
func restorable(p *Planned) error {
	var kept, lost []any
	var undoes []int
	for i, entry := range p.Inverse {
		entry = withoutPrior(entry)
		held := secretSlots(entry)
		if len(held) == 0 {
			kept = append(kept, entry)
			if i < len(p.Undoes) {
				undoes = append(undoes, p.Undoes[i])
			}
			continue
		}
		o, _ := entry.(*pyjson.Object)
		if o == nil || get(o, "nm") != "a" || held[0] != get(o, "n") {
			return secretRefusal(p.Targets, entry, held[0])
		}
		lost = append(lost, held[0])
	}
	p.Inverse, p.Undoes = kept, undoes
	for i, entry := range p.HashInverse {
		p.HashInverse[i] = withoutPrior(entry)
	}
	p.HashInverse = slices.DeleteFunc(p.HashInverse, func(e any) bool { return len(secretSlots(e)) > 0 })
	if p.Keys != nil {
		earlier, _ := get(p.Keys, SecretsKey).([]any)
		lost = append(slices.Clone(earlier), lost...)
	}
	if len(lost) == 0 {
		return nil
	}
	if p.Keys == nil {
		p.Keys = pyjson.NewObject()
	}
	p.Keys.Set(SecretsKey, lost)
	names := make([]string, len(lost))
	for i, path := range lost {
		names[i] = pyjson.Str(path)
	}
	p.Notes = append(p.Notes, "slot(s) holding a secret are NOT recorded and n4_rollback will not bring them back: "+
		strings.Join(names, ", "))
	return nil
}

// withoutPrior is entry without a link's recorded input value when that value is a secret: it is
// only ever reported, never written back.
func withoutPrior(entry any) any {
	kind, spec := priorKind(entry)
	if kind == "" || len(secretSlots(get(spec, "prior"))) == 0 {
		return entry
	}
	bare := pyjson.NewObject()
	for _, k := range spec.Keys() {
		if k != "prior" {
			bare.Set(k, get(spec, k))
		}
	}
	e := copyObj(entry.(*pyjson.Object))
	e.Set(kind, bare)
	return e
}

// restored is what of inverse may be journaled, for an inverse built from the replies (Impl.Inverse,
// a rollback's runs): guardSecrets saw only the planned one, and already listed what is left out.
func restored(inverse []any) []any {
	out := []any{}
	for _, entry := range inverse {
		if entry = withoutPrior(entry); len(secretSlots(entry)) == 0 {
			out = append(out, entry)
		}
	}
	return out
}

// secretSlots are the paths of the values in v that are a secret or the mask of one.
func secretSlots(v any) []string {
	_, held := box.Recorded(v)
	return held
}

// secretRefusal names the slot, and the ORD its op's handle was read from, never the value.
func secretRefusal(targets *pyjson.Object, op any, slot string) error {
	what := "slot " + pyjson.StrRepr(slot)
	if slot == "" {
		what = "the argument"
	}
	if o, ok := op.(*pyjson.Object); ok && targets != nil {
		for _, ord := range targets.Keys() {
			if h, has := o.Get("h"); has && box.PyEqual(get(targets, ord), h) {
				what += " of " + ord
				break
			}
		}
	}
	return ToolError(what + " holds a secret: a write tool writes no secret, because it would stay in the " +
		"reply, the journal and the audit log; set it in Workbench")
}
