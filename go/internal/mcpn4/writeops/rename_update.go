package writeops

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// update_history_ids (#1297): after the renames, invoke the extension action updateHistoryId on
// each enabled extension whose id changes, so the history is renamed in place the day of the
// rename and not at the next restart. A disabled extension is listed as not run. The inverse is
// the rename back plus the same action.
const (
	msgUpdateRuns = "update_history_ids: updateHistoryId runs after the renames on %d enabled history extension(s): " +
		"%s. Each resolves its pattern now and renames its history in place; the read-back checks that the stored " +
		"id equals the resolved one and that the record count did not fall. The inverse " +
		"runs the same action after the rename back, but n4_rollback replays only the renames: after a rollback " +
		"run updateHistoryId again on these extensions (Workbench), or the history keeps the new id until they restart."
	msgUpdateNotRun = "update_history_ids did not run on %d disabled history extension(s): %s. Their id resolves " +
		"when someone enables them."
	msgUpdateCount = "the record count of history %s could not be read before the batch (%s): the read-back " +
		"cannot check it."
	msgUpdatePartial = "the batch stopped at updateHistoryId on %s (%s): the renames are applied, and its history " +
		"keeps the old id until the extension restarts or the action runs again"
)

// updateData is what the read-back needs of the update step: the extensions the action runs on,
// the record count of each before the batch (nil: not read) and the index of the first such op.
type updateData struct {
	exts   []frozenName
	counts []any
	start  int
}

// updateArg is the invoke argument of updateHistoryId on the extension with handle h.
func updateArg(h any) *pyjson.Object { return obj("h", h, "a", "updateHistoryId") }

// renameUpdate plans the update step for changing, the extensions whose id changes: the ops, the
// ops of the inverse, the notes and the dry-run report. The record count of each history is read
// now, before the batch; it is not part of the plan the token covers.
func renameUpdate(c plan.Client, changing []frozenName) (data updateData, ops, inverse, notes []any, report *pyjson.Object) {
	var runs, skipped []string
	shown, held := []any{}, []any{}
	for _, e := range changing {
		if e.enabled != nil && !*e.enabled {
			skipped = append(skipped, e.path+" ("+e.id+")")
			held = append(held, obj("ext", e.path, "stored_id", e.id))
			continue
		}
		data.exts = append(data.exts, e)
		ops = append(ops, invokeOp(updateArg(e.h)))
		inverse = append(inverse, invokeOp(updateArg(e.h)))
		runs = append(runs, e.path+" ("+e.id+" -> "+e.newID()+")")
		var count any
		if r, ok := c.(ordReader); ok {
			if _, n, note, err := readHistoryCount(r, e.id); err == nil && n != nil {
				count = n
			} else {
				if err != nil {
					note = err.Error()
				}
				notes = append(notes, fmt.Sprintf(msgUpdateCount, e.id, note))
			}
		}
		data.counts = append(data.counts, count)
		shown = append(shown, obj("ext", e.path, "stored_id", e.id, "new_id", e.newID(), "record_count", count))
	}
	if len(runs) > 0 {
		notes = append([]any{fmt.Sprintf(msgUpdateRuns, len(runs), strings.Join(runs, "; "))}, notes...)
	}
	if len(skipped) > 0 {
		notes = append(notes, fmt.Sprintf(msgUpdateNotRun, len(skipped), strings.Join(skipped, "; ")))
	}
	return data, ops, inverse, notes, obj("history_update", obj("runs", shown, "not_run", held))
}

// updatePartial names the extension whose action the station refused, after sent ops ran.
func updatePartial(p *plan.Planned, sent int, why error) string {
	d, ok := p.Data.(renameData)
	if i := sent - d.update.start; ok && i >= 0 && i < len(d.update.exts) {
		return fmt.Sprintf(msgUpdatePartial, d.update.exts[i].path, why.Error())
	}
	return ""
}
