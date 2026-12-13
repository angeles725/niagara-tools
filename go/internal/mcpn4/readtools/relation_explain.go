package readtools

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_relation_explain (#1313): why a point has no implied equipRef or siteRef, from a closed list of
// causes, each with the path of the component the search stopped at. Read-only: the loads and the
// session-handler calls n4_read_tags makes for the point (one load, impliedTags, impliedRelations),
// one load of the TagDictionaryService and one load per ancestor, at most reMaxAncestors.

// The relations the tool explains, and the walk bound.
const (
	reEquipRef    = "hs:equipRef"
	reSiteRef     = "hs:siteRef"
	reMaxAncestor = 16
)

// The causes of an absent relation (cause), in the order they are tested.
const (
	causeService    = "service_off_or_fault"
	causeDictionary = "dictionary_has_no_smart_relation"
	causeDirect     = "direct_relation_by_id"
	causeNullProxy  = "null_proxy_ext"
	causeNoEquip    = "no_ancestor_with_equip_tag"
	causeNoSite     = "equip_without_site_ref"
	causeUnknown    = "undetermined"
)

// RelationExplain is n4_relation_explain.
func (t *Tools) RelationExplain(args *pyjson.Object) (*pyjson.Object, error) {
	point := strArg(args, "point", "")
	if !strings.HasPrefix(point, "station:") {
		return nil, toolError("point must be a station ORD such as %s, got %s", pyjson.StrRepr("station:|slot:/Drivers/Net/Dev/Points/P1"), pyjson.StrRepr(point))
	}
	rel, err := relationID(strArg(args, "relation", "equipRef"))
	if err != nil {
		return nil, err
	}
	if _, ok := t.Ctx.Session.Client.(sessionCaller); !ok {
		return obj("point", point, "relation", rel, "status", "not_checked", "reason", msgImpliedUnavailable), nil
	}
	nodes, err := t.Ctx.Session.Client.(Client).LoadTree(point, 1, box.LoadOptions{})
	if err != nil {
		return nil, err
	}
	entry, err := t.tagEntryOf(point, nodes, true, "all")
	if err != nil {
		return nil, err
	}
	out := obj("point", point, "relation", rel)
	if found := relationsWith(entry, rel, false); len(found) > 0 {
		r := found[0]
		out.Set("status", "present")
		out.Set("source", r.source)
		out.Set("endpoint_ord", r.endpoint)
		if r.source == "direct" {
			out.Set("slot_ord", point+"/"+r.slot)
		} else if err := t.relationOrigin(out, point, r.endpoint); err != nil {
			return nil, err
		}
		t.recordRead("n4_relation_explain", "point", args, 1)
		return out, nil
	}
	walk := &reWalk{t: t, rel: rel, point: point, nodes: nodes, entry: entry}
	if err := walk.explain(); err != nil {
		return nil, err
	}
	out.Set("status", "absent")
	out.Set("cause", walk.cause)
	out.Set("stopped_at", walk.stoppedAt)
	out.Set("explanation", walk.explanation)
	out.Set("checked", walk.checked)
	t.recordRead("n4_relation_explain", "point", args, 1)
	return out, nil
}

// relationID is the relation argument as an id: equipRef and siteRef, with or without hs:.
func relationID(arg string) (string, error) {
	switch strings.TrimPrefix(arg, "hs:") {
	case "equipRef":
		return reEquipRef, nil
	case "siteRef":
		return reSiteRef, nil
	}
	return "", toolError("relation must be equipRef or siteRef (hs:equipRef, hs:siteRef), got %s", pyjson.StrRepr(arg))
}

// reFound is one relation of an entry: where it is held (direct or implied), its endpoint and slot.
type reFound struct{ source, endpoint, slot string }

// relationsWith lists the relations of id in an n4_read_tags entry, direct first; inbound selects
// the inbound ones, otherwise the outbound ones.
func relationsWith(entry *pyjson.Object, id string, inbound bool) []reFound {
	var out []reFound
	rels, _ := lookup(entry, "relations").(*pyjson.Object)
	for _, key := range []string{"direct", "implied"} {
		list, _ := lookup(rels, key).([]any)
		for _, raw := range list {
			r, _ := raw.(*pyjson.Object)
			if lookup(r, "id") == id && pyjson.Truthy(lookup(r, "inbound")) == inbound {
				end, _ := lookup(r, "endpoint_ord").(string)
				slot, _ := lookup(r, "slot").(string)
				out = append(out, reFound{key, end, slot})
			}
		}
	}
	return out
}

// hasTagID reports whether an entry holds the tag id, direct or implied.
func hasTagID(entry *pyjson.Object, id string) bool {
	for _, key := range []string{"direct", "implied"} {
		list, _ := lookup(entry, key).([]any)
		for _, raw := range list {
			if lookup(raw.(*pyjson.Object), "id") == id {
				return true
			}
		}
	}
	return false
}

// relationOrigin sets source to the origin of an implied relation: the endpoint is found among the
// ancestors of the point, and told apart by its direct tag (a tagged equip) or its implied equip tag
// (a device); an endpoint that is none of them is implied_unclassified, never guessed.
func (t *Tools) relationOrigin(out *pyjson.Object, point, endpoint string) error {
	out.Set("source", "implied_unclassified")
	for _, a := range ancestorOrds(point, reMaxAncestor) {
		nodes, err := t.Ctx.Session.Client.(Client).LoadTree(a, 1, box.LoadOptions{})
		if err != nil {
			return err
		}
		root := box.Node(nodes, "")
		if h, _ := root.Get("h"); endpoint != "local:|station:|h:"+fmt.Sprint(h) && tcEndpoint(endpoint) != tcEndpoint(a) {
			continue
		}
		entry, err := t.tagEntryOf(a, nodes, true, "none")
		if err != nil {
			return err
		}
		out.Set("endpoint", a)
		direct := false
		list, _ := lookup(entry, "direct").([]any)
		for _, raw := range list {
			direct = direct || lookup(raw.(*pyjson.Object), "id") == tcEquipTag
		}
		switch {
		case direct:
			out.Set("source", "implied_from_tagged_equip")
		case hasTagID(entry, tcEquipTag):
			out.Set("source", "implied_from_device")
		}
		return nil
	}
	return nil
}

// ancestorOrds are the station ORDs of the ancestors of ord, nearest first, the station root last, at
// most max of them.
func ancestorOrds(ord string, max int) []string {
	const root = "station:|slot:/"
	var out []string
	for len(out) < max && strings.HasPrefix(ord, root) && len(ord) > len(root) {
		i := strings.LastIndex(ord, "/")
		ord = ord[:i]
		if len(ord) < len(root) {
			ord = root
		}
		out = append(out, ord)
		if ord == root {
			break
		}
	}
	return out
}
