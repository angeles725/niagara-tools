package writeops

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The consumers of a history id (#1297): a rename changes the id of each extension listed, and
// every import or export descriptor that names the old id breaks at the extension's next start
// (an export faults with HistoryNotFoundException; an import keeps its old records and gets none
// new). The plan reads the descriptors of this station, one BQL read per kind, and lists them as
// notes; it never edits one.
const (
	descImportKind = "import"
	descExportKind = "export"
	descImportType = "niagaraDriver:NiagaraHistoryImport"
	descExportType = "niagaraDriver:NiagaraHistoryExport"

	msgDescFound = "Import/export descriptors that name a history id this rename changes (%d): %s. An export " +
		"descriptor whose id no longer exists faults (HistoryNotFoundException); an import descriptor keeps its old " +
		"records and gets none new. This tool does not re-point them: a Supervisor-side import that names the old " +
		"id still has to be re-pointed by hand (the Supervisor keeps its old history)."
	msgDescNone = "No import or export descriptor on this station names a history id this rename changes (a " +
		"Supervisor's import descriptors are on the Supervisor: read them there)."
	msgDescUnread = "The history %s descriptors could not be read, so the ones that name a changed id are not listed: %s"
)

// descriptor is one import or export descriptor: its kind, slot path and the history id it names.
type descriptor struct{ kind, path, id string }

// newID is the id the extension gets when its pattern is resolved after the renames.
func (f frozenName) newID() string { return f.id[:strings.LastIndex(f.id, "/")+1] + f.newText }

// readDescriptors reads the descriptors of one type (slotPath, historyId by position).
func readDescriptors(c plan.Client, kind, typ string) ([]descriptor, error) {
	g, ok := c.(ordGetter)
	if !ok {
		return nil, fmt.Errorf("this client cannot run BQL")
	}
	ord, err := bql.ComposeOrd(historyIDsBase, "select slotPath, historyId from "+typ)
	if err != nil {
		return nil, err
	}
	text, cut, err := g.GetOrd(ord, historyIDsTimeout, bql.MaxResponseBytes)
	if err != nil {
		return nil, err
	}
	if cut {
		text = bql.CompleteRecords(text)
	}
	columns, rows, capped, err := bql.ParseCSV(text, bql.MaxRowsLimit, nil)
	if err == nil && len(columns) < 2 {
		err = fmt.Errorf("the answer has %d columns, not 2", len(columns))
	}
	if err == nil && (cut || capped) {
		err = fmt.Errorf("the table was cut at the read cap")
	}
	if err != nil {
		return nil, err
	}
	var out []descriptor
	for _, row := range rows {
		slot, _ := row.Get(columns[0])
		id, _ := row.Get(columns[1])
		out = append(out, descriptor{kind, strings.TrimPrefix(pyjson.Str(slot), "slot:"), pyjson.Str(id)})
	}
	return out, nil
}

// renameDescriptors is the plan notes and the dry-run report of the descriptors that name the old id
// of one of changing, the extensions whose id changes. Nothing is read when none does; a failed
// read is a note.
func renameDescriptors(c plan.Client, changing []frozenName) ([]any, *pyjson.Object) {
	if len(changing) == 0 {
		return nil, nil
	}
	moved := map[string]string{} // old id -> new id
	for _, e := range changing {
		moved[e.id] = e.newID()
	}
	var notes, shown []any
	var listed []string
	for _, k := range [][2]string{{descImportKind, descImportType}, {descExportKind, descExportType}} {
		found, err := readDescriptors(c, k[0], k[1])
		if err != nil {
			notes = append(notes, fmt.Sprintf(msgDescUnread, k[0], err.Error()))
			continue
		}
		for _, d := range found {
			if to, ok := moved[d.id]; ok {
				listed = append(listed, fmt.Sprintf("%s %s: %s -> %s", d.kind, d.path, d.id, to))
				shown = append(shown, obj("kind", d.kind, "descriptor", d.path, "history_id", d.id, "new_history_id", to))
			}
		}
	}
	switch {
	case len(listed) > 0:
		notes = append(notes, fmt.Sprintf(msgDescFound, len(listed), strings.Join(listed, "; ")))
	case len(notes) == 0:
		notes = append(notes, msgDescNone)
	}
	if len(shown) == 0 {
		return notes, nil
	}
	return notes, obj("history_descriptors", shown)
}
