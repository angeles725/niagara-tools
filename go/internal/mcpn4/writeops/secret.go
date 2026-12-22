package writeops

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// secretsKey names, in a plan and its journal intent, the slots a remove did not record.
const secretsKey = "secrets_not_restored"

// declaredType is the type ownerType declares for name, nil when it cannot be told.
func declaredType(ct *plan.Contracts, ownerType any, name string) any {
	owner, _ := ownerType.(string)
	if ct == nil || owner == "" {
		return nil
	}
	slot, err := ct.Slot(owner, name)
	if err != nil {
		return nil // box.SecretSlot then decides by name
	}
	return get(asObj(get(slot, "v")), "t")
}

// isSecret reports whether the loaded child node named name of owner holds a secret: hidden by the
// load, or, when the load left it untyped, of a secret declared type.
func isSecret(ct *plan.Contracts, owner *pyjson.Object, name string, node *pyjson.Object) bool {
	if _, hidden := node.Get(box.HiddenKey); hidden {
		return true
	}
	v := get(node, "v")
	return v != nil && get(node, "t") == nil && box.SecretSlot(name, declaredType(ct, get(owner, "t"), name))
}

// refuseSecret refuses a write to a slot that holds a secret, whatever the value type: the value
// would stay in the reply, the journal and the audit log.
func refuseSecret(c plan.Client, nodes *pyjson.Object, ordText, slot, wire string, node *pyjson.Object) error {
	owner, name := "", slot
	if i := strings.LastIndex(slot, "/"); i >= 0 {
		owner, name = slot[:i], slot[i+1:]
	}
	t := get(node, "t")
	if tl, ok := c.(plan.TypeLoader); ok && t == nil {
		t = declaredType(plan.NewContracts(tl), get(box.Node(nodes, owner), "t"), name)
	}
	_, hidden := node.Get(box.HiddenKey)
	if !hidden && !box.SecretSlot(name, t) && !(wire != "" && box.SecretSlot("", wire)) {
		return nil
	}
	return plan.ToolError("slot " + pyjson.StrRepr(slot) + " of " + ordText + " holds a secret: n4_set_slot writes " +
		"no secret, because it would stay in the reply, the journal and the audit log; set it in Workbench")
}

// secretSetting reports whether a template setting writes a slot that holds a secret.
func secretSetting(e *tplExposed, target *tplNode) bool {
	return box.SecretSlot(e.slot, target.typ) || e.srcType != "" && box.SecretSlot("", e.srcType)
}

// secretNote is the note about the secret slots a plan leaves out; nil when there is none.
func secretNote(paths []string, what string) []any {
	if len(paths) == 0 {
		return nil
	}
	return []any{"slot(s) holding a secret are " + what + ": " + strings.Join(paths, ", ")}
}

// secretsReply is what a rollback's reply adds for the slots its batch did not record.
func secretsReply(view *pyjson.Object) *pyjson.Object {
	paths, ok := get(view, secretsKey).([]any)
	if !ok || len(paths) == 0 {
		return nil
	}
	return obj(secretsKey, paths)
}

// rollbackSecrets refuses the rollback of a batch whose journal holds a secret value (replaying it
// would show it), and notes the slots the batch did not record.
func rollbackSecrets(bid string, view *pyjson.Object, inverse []any) ([]any, error) {
	if _, found := box.Recorded(inverse); len(found) > 0 {
		return nil, plan.ToolError("batch " + bid + " holds a secret value in the journal (slot " +
			strings.Join(found, ", ") + "), recorded by an earlier version: it is not replayed; undo it by hand, " +
			"change that password, and see the README about old journals")
	}
	paths, _ := get(view, secretsKey).([]any)
	names := make([]string, len(paths))
	for i, p := range paths {
		names[i] = pyjson.Str(p)
	}
	return secretNote(names, "NOT restored by this rollback (the batch did not record them); set them by hand"), nil
}
