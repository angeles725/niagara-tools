package writeops

import (
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/ord"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// What a link removal does to its target slot (#1344), read from data the scans already hold.

// slotFate is the one fixed sentence: the station resets a frozen target slot to its declared default
// when its link goes (EngineUtil.deactivate -> BLink.deactivate -> deactivating) and never looks at
// the slot's other links.
const slotFate = "the target slot returns to its declared default when its link is removed; a link that " +
	"stays does not write it again until its own source changes"

// slotsOf is the slots of a link node by name: sourceOrd, sourceSlotName, targetSlotName.
func slotsOf(link *pyjson.Object) *pyjson.Object {
	slots := pyjson.NewObject()
	for _, k := range kidsOf(link, 1) {
		slots.Set(name(k), get(k, "v"))
	}
	return slots
}

// slotFanIn reports whether the slot of holder named slot carries the Fan In flag ("f").
func slotFanIn(holder *pyjson.Object, slot any) bool {
	want, _ := slot.(string)
	for _, k := range kidsOf(holder, 1) {
		if flags, _ := get(k, "f").(string); name(k) == want && !isLink(get(k, "t")) {
			return strings.Contains(flags, "f")
		}
	}
	return false
}

// survivors lists the links stored on holder, other than the one named self, that write slot and
// do not come from the removed subtree (handles): the ones that stay. Each is the link's name, its
// source as recorded (a handle ORD until resolveSources) and its source slot.
func survivors(holder *pyjson.Object, self string, slot any, handles map[string]string) []any {
	want, _ := slot.(string)
	out := []any{}
	for _, k := range kidsOf(holder, 1) {
		if !isLink(get(k, "t")) || name(k) == self {
			continue
		}
		slots := slotsOf(k)
		if got, _ := get(slots, "targetSlotName").(string); got != want {
			continue
		}
		src, err := sourceTail(slots)
		if err != nil {
			src = "?"
		}
		if strings.HasPrefix(src, "h:") {
			if _, inside := handles["s"+src[2:]]; inside {
				continue // broken by this remove too: listed as its own entry
			}
		}
		out = append(out, obj("link", name(k), "source", src, "source_slot", get(slots, "sourceSlotName")))
	}
	return out
}

// handleOrds maps each handle of a loaded tree (rooted at root) to its component's ORD.
func handleOrds(nodes *pyjson.Object, root string) map[string]string {
	out := map[string]string{}
	for _, p := range nodes.Keys() {
		if h, ok := get(box.Node(nodes, p), "h").(string); ok {
			if o, err := ord.JoinOrd(root, p); err == nil {
				out[h] = o
			}
		}
	}
	return out
}

// resolveSources replaces each survivor's "h:<handle>" source by its ORD when the tree holds it.
func resolveSources(others []any, ords map[string]string) []any {
	for _, o := range others {
		e := o.(*pyjson.Object)
		if src, _ := get(e, "source").(string); strings.HasPrefix(src, "h:") {
			if full, ok := ords[src[2:]]; ok {
				e.Set("source", full)
			}
		}
	}
	return others
}

// survivorList is "Link2 <- source/slot, ...".
func survivorList(others []any) string {
	each := make([]string, len(others))
	for i, o := range others {
		e := o.(*pyjson.Object)
		src := pyjson.Str(get(e, "source"))
		if slot := pyjson.Str(get(e, "source_slot")); slot != "" {
			src += "/" + slot
		}
		each[i] = pyjson.Str(get(e, "link")) + " <- " + src
	}
	return strings.Join(each, ", ")
}

// slotWarn is the WARN line for a target slot (what) another link into which stays.
func slotWarn(what string, others []any) string {
	return "WARN: " + what + " keeps " + strconv.Itoa(len(others)) + " other link(s) into it that the remove does " +
		"not touch (" + survivorList(others) + "): " + slotFate
}

// linkRemovalNotes is the note of removing a link component: its parent is the target, so the same
// fact applies. Nothing for another child; the parent is loaded again two levels deep to see the
// other links of the slot.
func linkRemovalNotes(c plan.Client, parentOrd, nm string, child *pyjson.Object, notes []any) ([]any, error) {
	if !isLink(get(child, "t")) {
		return notes, nil
	}
	slot := get(slotsOf(child), "targetSlotName")
	tree, err := c.LoadTree(parentOrd, 2, box.LoadOptions{})
	if err != nil {
		return nil, err
	}
	holder := box.Node(tree, "")
	others := resolveSources(survivors(holder, nm, slot, nil), handleOrds(tree, parentOrd))
	what := "the removed link's target slot " + pyjson.StrRepr(pyjson.Str(slot)) + " on " + parentOrd
	if len(others) > 0 {
		return append(notes, slotWarn(what, others)), nil
	}
	return append(notes, what+": "+slotFate), nil
}
