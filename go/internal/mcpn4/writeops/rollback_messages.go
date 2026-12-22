package writeops

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// outgoingNote is the plan note of a rollback that re-creates n recorded outgoing links.
func outgoingNote(n int) string {
	return fmt.Sprintf("then re-creates %d outgoing link(s) the remove recorded (stored on components outside the "+
		"removed one, from a source inside it), where both ends exist and the target is the recorded one; the "+
		"read-back lists any missing in outgoing_links and the verdict is mismatch", n)
}

// msgFrozenNotWritten is the frozen-child note of a rollback without frozen_config (no contracts).
const msgFrozenNotWritten = "a child that already exists on a freshly created component is a frozen " +
	"slot (e.g. a writable's proxyExt): it is never re-added and is listed " +
	"as frozen_children_not_restored; its configuration is not written. The " +
	"read-back compares it with the snapshot and, when it differs, lists it " +
	"in frozen_config_not_restored and the verdict is partial"

func rollbackNotes(view *pyjson.Object, bid string, relinks, unlinked, components, own, ops []any) []any {
	frozen := frozenConfigNote(components)
	notes := []any{"rolls back batch " + bid + " (" + pyjson.Str(get(view, "tool")) + ")"}
	if len(relinks) > 0 {
		notes = append(notes, fmt.Sprintf("then re-creates %d link(s) between restored components, where both "+
			"ends exist; a skipped one is reported in link_inputs_not_restored with "+
			"the input's recorded value", len(relinks)))
	}
	if len(unlinked) > 0 {
		notes = append(notes, fmt.Sprintf("%d input(s) were linked from outside the removed subtree: their links "+
			"are not re-created; they are reported in link_inputs_not_restored with "+
			"their recorded value and the verdict is partial", len(unlinked)))
	}
	if len(components) > 0 {
		if frozen == "" {
			frozen = msgFrozenNotWritten
		}
		notes = append(notes, fmt.Sprintf("re-creates %d nested component(s) one add per component, parents "+
			"first: the station rejects an add that nests components", len(components)), frozen)
	}
	if len(own) != len(ops) { // ops is never empty: no add means no inverse either
		notes = append(notes, "the rollback itself has no automatic inverse for slot restores or removals")
	}
	return notes
}

// frozenConfigNote is the plan note of a rollback whose component specs carry frozen_config:
// what replaces the "its configuration is not written" of the frozen-child note.
func frozenConfigNote(components []any) string {
	n := 0
	for _, s := range components {
		if _, ok := s.(*pyjson.Object).Get("frozen_config"); ok {
			n++
		}
	}
	if n == 0 {
		return ""
	}
	return fmt.Sprintf("a child that already exists on a freshly created component is a frozen slot (e.g. a "+
		"writable's proxyExt, an alarm extension's offnormalAlgorithm): it is never re-added and is listed as "+
		"frozen_children_not_restored. %d of them carry frozen_config (from the station's type contracts): after "+
		"the parent's add, set ops swap in the captured type and write the captured configuration slots the "+
		"fresh child does not hold; readonly, transient and status slots are never written, transient "+
		"and status slots are not compared (ignored), and a readonly slot that differs stays a gap. A value the station refuses keeps the child in frozen_config_not_restored, "+
		"with the station's reason in refused, and the verdict is partial; a frozen child without frozen_config "+
		"is not written, and when it differs from the snapshot it is listed there too", n)
}

// laterWorkRefusal is the refusal of a create rollback that would remove later work: the later
// batches (newest first) and the children or links its create did not make.
func laterWorkRefusal(bid, created string, batches, extras []string, chain bool) string {
	var found []string
	if len(batches) > 0 {
		found = append(found, "later batch(es) wrote under it: "+strings.Join(batches, ", "))
	}
	if len(extras) > 0 {
		found = append(found, "it holds child(ren) or link(s) its create did not make: "+strings.Join(extras, ", "))
	}
	hint := ""
	if len(batches) > 0 && !chain { // a chain call that is refused cannot be helped by chain=true
		hint = "; n4_rollback chain=true removes it with the later batches in one step"
	}
	return "batch " + bid + " created " + created + "; rolling it back removes it with everything under it, and " +
		strings.Join(found, "; ") + ". Roll back the later batches first (newest first) and remove by hand what no " +
		"batch made, then retry; to drop it all instead, n4_remove_component it (its snapshot keeps an inverse)" +
		hint + ": refusing"
}

// chainPlanNote is what the plan says about chain=true: the later batches it takes with the
// create, or why it follows none; "" without chain.
func chainPlanNote(view *pyjson.Object, ops []any, d *rollbackData, chained []string, chain bool) (string, error) {
	switch {
	case len(chained) > 0:
		remove := ops[0].(*pyjson.Object)
		created, err := childOrd(ordOf(d.targets, get(remove, "h")), get(remove, "n"))
		if err != nil {
			return "", err
		}
		return chainNote(created, chained), nil
	case chain && get(view, "tool") != createTool:
		return chainNotCreateNote(d.rollbackOf), nil
	case chain && len(ops) != 1: // a create of one component only is followed (laterWork)
		return chainManyNote(d.rollbackOf, len(ops)), nil
	}
	return "", nil
}

// rollbackPlanNotes are the notes of a rollback plan, in order, up to the ones the record gives;
// rollbackPlan adds the oracle's and the chain's after them.
func rollbackPlanNotes(view *pyjson.Object, ops, own []any, d *rollbackData, unrecorded []any) []any {
	notes := rollbackNotes(view, d.rollbackOf, d.relinks, d.unlinked, d.components, own, ops)
	if len(d.outgoing) > 0 {
		notes = append(notes, outgoingNote(len(d.outgoing)))
	}
	notes = append(append(notes, unrecorded...), noAuditRestoreNotes(view, ops, d.targets)...)
	if get(view, "tool") == createUserTool {
		notes = append(notes, msgUserRollNote)
	}
	return notes
}

// chainNote is the plan note of a chain rollback: the later batches the remove takes with it.
func chainNote(created string, batches []string) string {
	return "chain: removes the created " + created + " with the later batch(es) under it, newest first: " +
		strings.Join(batches, ", ")
}

// chainNotCreateNote is the plan note of chain=true on a batch that is not a create.
func chainNotCreateNote(bid string) string {
	return "chain: batch " + bid + " is not a create: nothing to chain"
}

// chainManyNote is the plan note of chain=true on a create that made several components: nothing is followed.
func chainManyNote(bid string, n int) string {
	return "chain: batch " + bid + " made " + strconv.Itoa(n) +
		" components: chain=true follows only a single-component create, so it is ignored"
}

// chainOutsideRefusal refuses a chain whose later batch also wrote outside the created component.
func chainOutsideRefusal(batch, outside, created string) string {
	return "batch " + batch + " also wrote " + outside + ", outside " + created + ": roll it back first, " +
		"chain=true only removes batches that stay under the created component: refusing"
}
