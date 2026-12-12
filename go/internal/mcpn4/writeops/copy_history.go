package writeops

import (
	"errors"
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/ord"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// The history notes of n4_copy_component and n4_replicate_points (#1298). A copy skips the slots
// flagged default-on-clone, and in a history extension those are enabled and historyConfig/id
// (history-rt BHistoryExt, BHistoryConfig): the copy arrives disabled with no id, so nothing
// collides at the copy. The collision comes when it is enabled: a copy whose pattern resolves to
// an id another extension holds is faulted "Duplicate history id" and records nothing. The notes
// are read-only: one BQL read of every history extension, the check n4_add_history makes.
const (
	// noteCopyHistoryArrives: the extension path.
	noteCopyHistoryArrives = "history extension %s arrives disabled, with no id; nothing is recorded until it " +
		"is enabled (enabled and historyConfig/id are default-on-clone, which a copy skips)"
	// noteCopyHistoryEnabled: the extension path, the enabled value the body carries.
	noteCopyHistoryEnabled = "history extension %s: enabled is not flagged default-on-clone on this station, so " +
		"the copy carries enabled=%s and may take its id on arrival"
	// noteCopyHistoryLiteral: the extension path, the literal name, the id it gives.
	noteCopyHistoryLiteral = "history extension %s has the literal historyName %s: every copy resolves the id " +
		"%s, so it collides on every copy into another folder, whatever the point is called"
	// noteCopyHistoryCollide: the id, the extension path, the copy ORD, the slot path of the holder.
	noteCopyHistoryCollide = "will_collide: %s: the copy of history extension %s under %s would resolve this id " +
		"when enabled, and it is held by the extension at %s; enabling the copy faults it with \"Duplicate " +
		"history id\" and it records nothing"
	// noteCopyHistoryPattern: the extension path, the pattern.
	noteCopyHistoryPattern = "history extension %s: historyName %s uses tokens other than %%parent...name%%; " +
		"its id was not checked against the station's"
	noteCopyHistoryOrphan = "The history ids read cannot show an orphaned history (records kept after their " +
		"extension was removed): enabling a copy whose id matches one would adopt it."
	// noteCopyHistoryUnread: the reason.
	noteCopyHistoryUnread = "The station's history ids could not be read, so will_collide was not checked: %s."
)

// historyCheck is the history notes of one plan: the ids the station holds, read once on the
// first extension found.
type historyCheck struct {
	c        plan.Client
	station  string
	ids      map[string]string
	cut      bool
	err      error
	read     bool
	found    bool
	unproven map[string]bool
}

func newHistoryCheck(c plan.Client, sess *session.Session) *historyCheck {
	h := &historyCheck{c: c, unproven: map[string]bool{}}
	if sess == nil || sess.StationName == "" {
		h.err = errors.New("the session names no station")
		return h
	}
	h.station = sess.StationName
	return h
}

// copiedExt is a history extension in what a copy adds: its path below the source and its
// historyName pattern.
type copiedExt struct{ path, rel, pattern, enabled string }

// find lists the history extensions of src's configured body, in tree order.
func (h *historyCheck) find(src *copySource) []copiedExt {
	var out []copiedExt
	var walk func(node *pyjson.Object, path string)
	walk = func(node *pyjson.Object, path string) {
		if t, _ := get(node, "t").(string); t != "" && isHistoryExt(t) {
			pattern, _ := get(kidNamed(node, "historyName"), "v").(string)
			if pattern == "" { // at its default: the contract's
				slot, _ := src.ct.Slot(t, "historyName")
				pattern, _ = get(asObj(get(slot, "v")), "v").(string)
			}
			enabled := ""
			if e := kidNamed(node, "enabled"); e != nil {
				enabled = pyjson.Str(get(e, "v"))
			}
			label := path
			if label == "" {
				label = src.name
			}
			out = append(out, copiedExt{label, path, pattern, enabled})
		}
		kids, _ := get(node, "s").([]any)
		for _, k := range kids {
			if kid, ok := k.(*pyjson.Object); ok {
				walk(kid, joinPath(path, name(kid)))
			}
		}
	}
	walk(src.body, "")
	h.found = h.found || len(out) > 0
	return out
}

// isHistoryExt is a type named as a history extension (history:NumericIntervalHistoryExt, ...);
// decided by name so that a copy without one loads no extra contract.
func isHistoryExt(typ string) bool { return strings.HasSuffix(typ, "HistoryExt") }

// arrival is what each extension does on arrival, once per source: disabled with no id, and a
// literal historyName flagged on its own.
func (h *historyCheck) arrival(exts []copiedExt) []any {
	notes, station := []any{}, h.station
	if station == "" {
		station = "<station>"
	}
	for _, e := range exts {
		if e.enabled != "" {
			notes = append(notes, fmt.Sprintf(noteCopyHistoryEnabled, e.path, e.enabled))
		} else {
			notes = append(notes, fmt.Sprintf(noteCopyHistoryArrives, e.path))
		}
		if !strings.Contains(e.pattern, "%") && e.pattern != "" {
			notes = append(notes, fmt.Sprintf(noteCopyHistoryLiteral, e.path, pyjson.StrRepr(e.pattern),
				"/"+station+"/"+e.pattern))
		}
	}
	return notes
}

// collisions flags each extension of the copy named newName under parentOrd whose id the station
// already holds.
func (h *historyCheck) collisions(exts []copiedExt, parentOrd, newName string) []any {
	notes := []any{}
	if len(exts) == 0 || h.err != nil {
		return notes
	}
	copyOrd, err := ord.ChildOrd(parentOrd, newName)
	if err != nil {
		return notes
	}
	for _, e := range exts {
		extOrd, err := ord.JoinOrd(copyOrd, e.rel)
		if err != nil {
			continue
		}
		resolved, ok := ResolveHistoryName(e.pattern, extOrd)
		if !ok {
			if key := e.path + "|" + e.pattern; !h.unproven[key] {
				h.unproven[key] = true
				notes = append(notes, fmt.Sprintf(noteCopyHistoryPattern, e.path, pyjson.StrRepr(e.pattern)))
			}
			continue
		}
		id := "/" + h.station + "/" + resolved
		if holder, taken := h.held()[id]; taken {
			notes = append(notes, fmt.Sprintf(noteCopyHistoryCollide, id, e.path, copyOrd, holder))
		}
	}
	return notes
}

// held is the station's history ids, read on first use; a read that fails leaves it empty.
func (h *historyCheck) held() map[string]string {
	if !h.read {
		h.read = true
		h.ids, h.cut, h.err = readHistoryIDs(h.c)
	}
	return h.ids
}

// closing is the notes that close the plan: what the read could not see; none without an extension.
func (h *historyCheck) closing() []any {
	if !h.found {
		return nil
	}
	notes := []any{noteCopyHistoryOrphan}
	if h.err != nil {
		notes = append(notes, fmt.Sprintf(noteCopyHistoryUnread, h.err.Error()))
	} else if h.cut {
		notes = append(notes, noteHistoryIDsCut)
	}
	return notes
}
