package writeops

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// freeze_history_names (#1296): the literal an enabled extension is frozen to is the name part of
// the id it has stored in historyConfig.id, never the pattern formatted now (an earlier rename
// the extension has not restarted for would otherwise be applied inside this call). A disabled
// extension resolves nothing, so it is skipped and listed. The pattern is thrown away.
const (
	msgRenameFrozen = "History names frozen to the name part of the stored history id in this batch (%d): %s. " +
		"Each loses its pattern (pattern_lost: true; the inverse restores it), so a later copy of it carries the literal."
	msgRenameDeferred = "Disabled history extensions skipped by freeze_history_names (%d, deferred_until_enabled): %s. " +
		"Their historyName is not written; the pattern resolves when someone enables them."
	msgFreezeNoName = "freeze_history_names: the stored history id %s of %s has no name part to freeze"
)

// renameHist is the history part of a rename plan: the extensions frozen and deferred, the plan
// notes and the volatile freeze report of the dry run.
type renameHist struct {
	frozen, deferred []frozenName
	changing         []frozenName // the extensions whose id changes: not frozen
	notes            []any
	preview          *pyjson.Object
}

// renameHistory lists the extensions whose id changes with items and, when freeze is set, splits
// them into the frozen ones and the disabled ones deferred. An unreadable extension table is a
// fixed note, or a refusal when freeze asked for it.
func renameHistory(c plan.Client, items []renameItem, freeze bool) (renameHist, error) {
	var h renameHist
	exts, unread, err := renameExts(c, items)
	if err != nil {
		return h, err
	}
	if unread != nil {
		if freeze {
			return h, plan.ToolError(fmt.Sprintf(msgFreezeUnread, unread.Error()))
		}
		h.notes = []any{msgRenameUnread}
		return h, nil
	}
	if len(exts) == 0 {
		return h, nil
	}
	if !freeze {
		listed := make([]string, len(exts))
		for i, e := range exts {
			listed[i] = fmt.Sprintf("%s -> %s%s (%s, historyName %s)", e.id, e.id[:strings.LastIndex(e.id, "/")+1],
				e.newText, e.path, e.pattern)
		}
		h.notes = []any{fmt.Sprintf(msgRenameHistoryIDs, len(exts), strings.Join(listed, "; "))}
		h.changing = exts
		return h, nil
	}
	for _, e := range exts {
		switch {
		case e.enabled != nil && !*e.enabled:
			h.deferred = append(h.deferred, e)
		case e.text == "":
			return h, plan.ToolError(fmt.Sprintf(msgFreezeNoName, pyjson.StrRepr(e.id), e.path))
		default:
			h.frozen = append(h.frozen, e)
		}
	}
	h.changing = h.deferred // a deferred extension still resolves its pattern when it is enabled
	h.notes, h.preview = freezeReport(h.frozen, h.deferred)
	return h, nil
}

// freezeReport is the plan notes and the dry-run report of a freeze.
func freezeReport(frozen, deferred []frozenName) ([]any, *pyjson.Object) {
	var notes []any
	shown, held := []any{}, []any{}
	if len(frozen) > 0 {
		names := make([]string, len(frozen))
		for i, f := range frozen {
			names[i] = f.path + " = " + f.text
			shown = append(shown, obj("ext", f.path, "stored_id", f.id, "historyName", f.text,
				"pattern_lost", true, "old_pattern", f.pattern))
		}
		notes = append(notes, fmt.Sprintf(msgRenameFrozen, len(frozen), strings.Join(names, "; ")))
	}
	if len(deferred) > 0 {
		names := make([]string, len(deferred))
		for i, f := range deferred {
			names[i] = f.path + " (" + f.id + ", historyName " + f.pattern + ")"
			held = append(held, obj("ext", f.path, "stored_id", f.id, "old_pattern", f.pattern))
		}
		notes = append(notes, fmt.Sprintf(msgRenameDeferred, len(deferred), strings.Join(names, "; ")))
	}
	return notes, obj("history_freeze", obj("frozen", shown, "deferred_until_enabled", held))
}

// freezeOps are the set ops that freeze the names (before the renames) and the ones that put the
// patterns back (after the inverse renames).
func freezeOps(frozen []frozenName) (freeze, unfreeze []any) {
	for _, f := range frozen {
		freeze = append(freeze, setOp(f.h, "historyName", obj("nm", "p", "t", "baja:Format", "v", f.text)))
		unfreeze = append(unfreeze, setOp(f.h, "historyName", obj("nm", "p", "t", "baja:Format", "v", f.pattern)))
	}
	return freeze, unfreeze
}
