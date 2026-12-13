package readtools

import (
	"errors"
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// Notes of a slot that two or more links write (#1348). The restart sentence is one lab bench
// (4.14.0.162, [CERT-live]); the mechanism behind it is [INFER] and is not stated here.
const (
	fanInNote = "%d sources write this slot; it holds the value of the last one that changed. " +
		"After a station restart the pre-stop value is not restored: on one lab bench it was the source last in tree order."
	noFanInNote = "%d links feed this slot, which has no Fan In flag: the station refuses a second link on such a slot " +
		"through a checked link, so these links were made in code."
	unreadFanInNote = "%d links feed this slot; the Fan In flag was not read (%s), so it is not known whether these links were made in code."
)

// markFanIn adds incoming, fan_in_flag and note to the entries of every target slot that two or
// more of the listed links write; entries[i] is the entry of links[i]. A slot with one link, and
// a target with two links on two slots, are left as they are. The flag is read the way n4_set_flags
// reads it: the slot's own flags when the load lists them, else the type's declared flags from
// the registry (at most one registry call for the whole listing, none when no slot is shared or
// every shared slot lists its flags). A flag that cannot be read is null with the reason.
func (t *Tools) markFanIn(nodes *pyjson.Object, links []link, entries []*pyjson.Object) {
	type slotKey struct{ target, slot string }
	count, keyOf := map[slotKey]int{}, make([]*slotKey, len(links))
	for i, l := range links {
		if slot, ok := l.targetSlot.(string); ok {
			k := slotKey{l.targetPath, slot}
			count[k]++
			keyOf[i] = &k
		}
	}
	var contracts *plan.Contracts
	if tl, ok := t.Ctx.Session.Client.(plan.TypeLoader); ok {
		contracts = plan.NewContracts(tl)
	}
	flag := map[slotKey]*bool{}
	why := map[slotKey]string{}
	for i, l := range links {
		k := keyOf[i]
		if k == nil || count[*k] < 2 {
			continue
		}
		if _, done := why[*k]; !done {
			flag[*k], why[*k] = fanInFlag(contracts, nodes, l.targetRel, k.slot)
		}
		entries[i].Set("incoming", count[*k])
		switch f := flag[*k]; {
		case f == nil:
			entries[i].Set("fan_in_flag", nil)
			entries[i].Set("note", fmt.Sprintf(unreadFanInNote, count[*k], why[*k]))
		case *f:
			entries[i].Set("fan_in_flag", true)
			entries[i].Set("note", fmt.Sprintf(fanInNote, count[*k]))
		default:
			entries[i].Set("fan_in_flag", false)
			entries[i].Set("note", fmt.Sprintf(noFanInNote, count[*k]))
		}
	}
}

// fanInFlag says whether slot of the component at rel (below the loaded ord) has the Fan In flag:
// nil, with the reason, when the flags cannot be read.
func fanInFlag(contracts *plan.Contracts, nodes *pyjson.Object, rel, slot string) (*bool, string) {
	path := slot
	if rel != "" {
		path = rel + "/" + slot
	}
	node := box.Node(nodes, path)
	has := func(flags string) (*bool, string) { f := strings.Contains(flags, "f"); return &f, "" }
	if node != nil {
		if v, ok := node.Get("f"); ok {
			if s, ok := v.(string); ok {
				return has(s)
			}
			return nil, "the station gave flags that are not text"
		}
	}
	typ, _ := box.Node(nodes, rel).Get("t")
	spec, _ := typ.(string)
	switch {
	case contracts == nil:
		return nil, "this client cannot read the type registry"
	case spec == "":
		return nil, "the component has no type"
	}
	declared, err := contracts.AnySlot(spec, slot)
	var unanswered *plan.UnansweredType
	switch {
	case errors.As(err, &unanswered):
		return nil, "the station did not describe type " + unanswered.Spec
	case err != nil:
		return nil, "the registry read failed: " + err.Error()
	case declared != nil:
		f, _ := declared.Get("f")
		s, _ := f.(string) // no "f" in a contract: declared without flags
		return has(s)
	case node != nil:
		return has("")
	}
	return nil, "the slot is not listed and no type declares it"
}
