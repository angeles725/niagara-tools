package writeops

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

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

// contractsOf reads the station's types on demand; nil when the client cannot.
func contractsOf(c plan.Client) *plan.Contracts {
	if tl, ok := c.(plan.TypeLoader); ok {
		return plan.NewContracts(tl)
	}
	return nil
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

// refuseSecretSlot covers what plan's guard cannot read from the op: the slot's own type (the op
// carries the type written) and the slot a templateConfig binding copies the value to.
func refuseSecretSlot(c plan.Client, nodes *pyjson.Object, ordText, slot string, node *pyjson.Object,
	config *configTarget) error {
	owner, name := "", slot
	if i := strings.LastIndex(slot, "/"); i >= 0 {
		owner, name = slot[:i], slot[i+1:]
	}
	holder := box.Node(nodes, owner)
	if holder == nil {
		holder = pyjson.NewObject()
	}
	_, component := holder.Get("h")
	own := get(node, "t")
	if own == nil {
		own = declaredType(contractsOf(c), get(holder, "t"), name)
	}
	what := "slot " + pyjson.StrRepr(slot) + " of " + ordText + " holds a secret"
	_, hidden := node.Get(box.HiddenKey) // the plan then has no previous value to record
	switch {
	case hidden, box.SecretSlot(box.Judged(slot, get(holder, "t"), component), own):
	case config != nil && config.secret:
		what = "slot " + pyjson.StrRepr(slot) + " of " + ordText + " is copied to " + config.ord + " slot " +
			config.slot + ", which holds a secret or may (a further binding, or a type not known)"
	default:
		return nil
	}
	return plan.ToolError(what + ": n4_set_slot writes no secret, because it would stay in the reply, the " +
		"journal and the audit log; set it in Workbench")
}

// tplSecret reports whether the template node at path, held by holder, is a secret: by the type
// declared for it when the template omits its own, before its name.
func tplSecret(ct *plan.Contracts, holder, n *tplNode, path string) bool {
	typ := any(n.typ)
	if n.typ == "" {
		typ = declaredType(ct, holder.typ, n.name)
	}
	return box.SecretSlot(box.Judged(path, holder.typ, holder.handle != ""), typ)
}

// secretNote is the note about the secret slots a plan leaves out; nil when there is none.
func secretNote(paths []string, what string) []any {
	if len(paths) == 0 {
		return nil
	}
	return []any{"slot(s) holding a secret are " + what + ": " + strings.Join(paths, ", ")}
}

// rollbackSecrets refuses the rollback of a batch whose journal holds a secret value (replaying it
// would show it), and notes what the batch did not record: such slots, and what its snapshot cut.
func rollbackSecrets(bid string, view *pyjson.Object, inverse []any) ([]any, error) {
	if _, found := box.Recorded(inverse); len(found) > 0 {
		return nil, plan.ToolError("batch " + bid + " holds a secret value in the journal (slot " +
			strings.Join(found, ", ") + "), recorded by an earlier version: it is not replayed; undo it by hand, " +
			"change that password, and see the README about old journals")
	}
	paths, _ := get(view, plan.SecretsKey).([]any)
	names := make([]string, len(paths))
	for i, p := range paths {
		names[i] = pyjson.Str(p)
	}
	notes := secretNote(names, "NOT restored by this rollback (the batch did not record them); set them by hand")
	if get(view, "snapshot_truncated") != nil {
		notes = append(notes, "what was deeper than the snapshot of the batch is NOT restored by this rollback (see its snapshot_truncated)")
	}
	return notes, nil
}

// leftOut is the text of the notes about what a batch did not record, for a refusal that has no plan.
func leftOut(notes []any) string {
	out := ""
	for _, n := range notes {
		out += "; " + pyjson.Str(n)
	}
	return out
}

// renameSecret refuses a rename that takes a text known as a secret by its name out of that rule.
func renameSecret(it renameItem, nodes *pyjson.Object) error {
	node := box.Node(nodes, it.oldName)
	if node == nil {
		return nil
	}
	t := get(node, "t") // a status string holds its text in a child, deeper than this load
	_, component := node.Get("h")
	if component || get(node, "v") == "" || !box.SecretSlot(it.oldName, t) || box.SecretSlot(it.newName, t) {
		return nil
	}
	return plan.ToolError("slot " + pyjson.StrRepr(it.oldName) + " of " + it.parentOrd + " holds a secret and the name " +
		pyjson.StrRepr(it.newName) + " does not say so: every tool would then show its value; keep a name that says it, or " +
		"rename it in Workbench")
}

// changedSince refuses the rollback of a slot that no longer holds what the batch wrote; the values of a
// secret slot are not quoted.
func changedSince(view, node *pyjson.Object, slot, where string, wrote, now any) error {
	head, bid := "slot "+pyjson.StrRepr(slot)+" on "+where, pyjson.Str(get(view, "batch_id"))
	if node != nil && box.SecretSlot(slot, get(node, "t")) {
		return plan.ToolError(head + " holds a secret, so this rollback cannot tell whether it changed since batch " + bid +
			": refusing; undo it by hand")
	}
	return plan.ToolError(head + " changed since batch " + bid + " wrote it (the batch wrote " + canonical(wrote) +
		", the station now holds " + canonical(now) + "): refusing to overwrite a later change. " +
		"Restore it by hand with n4_set_slot if that is still wanted")
}

// boundSecret says whether what the templateConfig at cfg of nodes (the load of rootOrd by path)
// copies from its slot source may be a secret. Every binding of the slot counts, followed on while
// its target is a bound config slot itself; a target that is not found, or a slot of no known type,
// is a secret. A #Name target is a component's name, which every tool shows.
func boundSecret(ct *plan.Contracts, nodes *pyjson.Object, rootOrd, cfg, source string) bool {
	seen := map[[2]string]bool{}
	var follow func(cfg, source string) bool
	follow = func(cfg, source string) bool {
		if seen[[2]string{cfg, source}] {
			return false
		}
		seen[[2]string{cfg, source}] = true
		for _, b := range bindingsOf(nodes, cfg, source) {
			target, path := boundTarget(nodes, rootOrd, b[0])
			cut := strings.LastIndexByte(b[1], '/')
			if target == nil || !strings.HasPrefix(b[1], "#") && (secretTyped(ct, nodes, path, b[1]) ||
				follow(strings.Trim(path+"/"+b[1][:max(cut, 0)], "/"), b[1][cut+1:])) {
				return true
			}
		}
		return false
	}
	return follow(cfg, source)
}

// secretTyped judges slot below the component at path by the type of its last part, loaded or
// declared. The walk starts at the root of the load, which leaves out the type of a frozen child.
func secretTyped(ct *plan.Contracts, nodes *pyjson.Object, path, slot string) bool {
	at, typ := "", get(box.Node(nodes, ""), "t")
	for _, part := range strings.Split(strings.Trim(path+"/"+slot, "/"), "/") {
		at = joinPath(at, part)
		own := get(box.Node(nodes, at), "t")
		if !pyjson.Truthy(own) {
			own = declaredType(ct, typ, part)
		}
		if own == nil && statusType(typ) { // a station may describe it with no fields; none is a secret
			own = "baja:Simple"
		}
		typ = own
	}
	return typ == nil || box.SecretSlot(slot, typ)
}
