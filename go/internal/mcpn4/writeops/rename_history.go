package writeops

import (
	"fmt"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The history ids of a rename (retro R12 ΔM5): a history extension whose historyName holds
// %name% or %parent...name% takes the new name of a renamed component, so its id changes and its
// trend splits. The dry run lists those extensions; freeze_history_names sets each enabled one's
// historyName to the name part of the id it has stored (rename_freeze.go), in the same batch and
// before the renames.
const (
	msgRenameHistoryIDs = "History ids that change with this rename (%d): %s. Trends split at the rename; " +
		"freeze_history_names: true sets each historyName to its current text in the same batch."
	msgRenameUnread = "The history extensions below the renamed components could not be read, so the history " +
		"ids this rename changes are not listed."
	msgFreezeUnread = "freeze_history_names needs the station's history extensions, which could not be read: %s"
)

// frozenName is one extension below a renamed component whose id changes: its slot path before
// and after the renames, its handle, the pattern it holds, the id it has stored, the text the
// freeze writes (the name part of that id, "" when the id has none) and whether it is enabled
// (nil: the station did not say).
type frozenName struct {
	path, newPath string
	h             any
	pattern       string
	id, text      string // the stored id and the name part of it: what the freeze writes
	newText       string // what the pattern gives after the renames
	enabled       *bool
}

// slotPath is the slot path of an ORD ("/Folder/NW"), "" when the ORD names no slot.
func slotPath(ord string) string {
	i := strings.Index(ord, "slot:")
	if i < 0 {
		return ""
	}
	return strings.TrimSuffix(ord[i+len("slot:"):], "/")
}

// renamedPath is path after every item in order (a path below a renamed component follows it).
func renamedPath(items []renameItem, path string) string {
	for _, it := range items {
		old := slotPath(it.parentOrd) + "/" + it.oldName
		if path == old || strings.HasPrefix(path, old+"/") {
			path = slotPath(it.parentOrd) + "/" + it.newName + path[len(old):]
		}
	}
	return path
}

// idName is the name part of a history id "/<station>/<name>"; ok is false for any other shape.
func idName(id string) (string, bool) {
	rest := strings.TrimPrefix(id, "/")
	i := strings.Index(rest, "/")
	if rest == id || i < 0 || i == len(rest)-1 {
		return "", false
	}
	return rest[i+1:], true
}

// renameExts is the extensions whose id changes with items, in path order: one read of the
// station's extension table, then the historyName and enabled of each one below a renamed
// component. unread is why the table could not be read; the extensions are then nil.
func renameExts(c plan.Client, items []renameItem) (out []frozenName, unread, err error) {
	ids, cut, err := stationHistoryIDs(c)
	if cut && err == nil { // a cut table may hide an extension: never list from it
		err = fmt.Errorf("the extension table was cut at the read cap")
	}
	if err != nil {
		return nil, err, nil
	}
	byPath := map[string]string{} // slot path -> id, walked in path order: the notes and ops are stable
	paths := make([]string, 0, len(ids))
	for id, slot := range ids {
		byPath[strings.TrimPrefix(slot, "slot:")] = id
		paths = append(paths, strings.TrimPrefix(slot, "slot:"))
	}
	sort.Strings(paths)
	for _, path := range paths {
		newPath := renamedPath(items, path)
		if newPath == path {
			continue
		}
		h, nodes, err := plan.Handle(c, "station:|slot:"+path, 1)
		if err != nil {
			return nil, nil, err
		}
		if nodes, err = plan.Resolve(c, nodes, "historyName"); err != nil {
			return nil, nil, err
		}
		pattern, err := plan.Observe(nodes, "historyName", "baja:Format")
		if err != nil {
			return nil, nil, err
		}
		oldText, ok1 := ResolveHistoryName(pyjson.Str(pattern), "slot:"+path)
		newText, ok2 := ResolveHistoryName(pyjson.Str(pattern), "slot:"+newPath)
		if !ok1 || !ok2 || oldText == newText {
			continue
		}
		stored, _ := idName(byPath[path])
		if nodes, err = plan.Resolve(c, nodes, "enabled"); err != nil {
			return nil, nil, err
		}
		out = append(out, frozenName{path: path, newPath: newPath, h: h, pattern: pyjson.Str(pattern),
			id: byPath[path], text: stored, newText: newText, enabled: enabledOf(nodes)})
	}
	return out, nil, nil
}

// enabledOf is the enabled slot of a loaded extension, nil when the station did not give it and
// no type definition declares its default (never guessed).
func enabledOf(nodes *pyjson.Object) *bool {
	n := box.Node(nodes, "enabled")
	if n == nil {
		return nil
	}
	v, _ := n.Get("v")
	on := box.PyEqual(v, "true")
	return &on
}
