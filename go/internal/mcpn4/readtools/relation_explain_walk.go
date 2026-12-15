package readtools

import (
	"fmt"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/tags"
)

// reWalk is the search of n4_relation_explain for the cause of an absent relation: the tests in the
// order of the cause constants, each recorded in checked, the first that holds ends the search.
type reWalk struct {
	t           *Tools
	rel, point  string
	nodes       *pyjson.Object // the load of the point
	entry       *pyjson.Object // its n4_read_tags entry
	cause       string
	stoppedAt   string
	explanation string
	checked     []any
}

// stop ends the search at a cause.
func (w *reWalk) stop(cause, at, why string) bool {
	w.cause, w.stoppedAt, w.explanation = cause, at, why
	return true
}

// step records one test and its result.
func (w *reWalk) step(test, at, result string) {
	w.checked = append(w.checked, obj("test", test, "at", at, "result", result))
}

func (w *reWalk) explain() error {
	if done, err := w.service(); done || err != nil {
		return err
	}
	if w.relationTests() {
		return nil
	}
	return w.ancestors()
}

// service tests the TagDictionaryService (status and faultCause, one load) and the dictionaries it
// holds (the same load): a service off or in fault implies nothing, and without the hs dictionary no
// device is implied equip (h4 has no equip rule; an h4 equip still gives its children a siteRef).
func (w *reWalk) service() (bool, error) {
	nodes, err := w.t.Ctx.Session.Client.(Client).LoadTree(tags.ServiceOrd, 2, box.LoadOptions{})
	if err != nil {
		if _, fatal := w.t.sectionError(err); fatal != nil {
			return false, fatal
		}
		return w.stop(causeService, tags.ServiceOrd, "the TagDictionaryService could not be loaded ("+
			w.t.Ctx.Scrub(err.Error())+"): without it nothing is implied"), nil
	}
	kids := box.Children(nodes, "")
	flags, _ := box.StatusFlags(box.ChildValue(kids, "status", "0"))
	if slices.Contains(flags, "disabled") || slices.Contains(flags, faultFlag) {
		why := "the TagDictionaryService status is {" + strings.Join(flags, ",") + "}: it implies no tag or relation"
		if cause, _ := box.ChildValue(kids, "faultCause", "").(string); strings.TrimSpace(cause) != "" {
			why += "; faultCause: " + w.t.Ctx.Scrub(cause)
		}
		return w.stop(causeService, tags.ServiceOrd, why), nil
	}
	w.step("service on and not in fault", tags.ServiceOrd, "ok")
	cat, err := tags.LoadCatalog(oneLoad{w.t.Ctx.Session.Client.(Client), tags.ServiceOrd, 2, nodes})
	if err != nil {
		return false, err
	}
	hs, h4 := cat.Installed("hs"), cat.Installed("h4")
	w.step("dictionary with smart relations", tags.ServiceOrd, fmt.Sprintf("hs installed %t, h4 installed %t", hs, h4))
	switch {
	case !hs && (w.rel == reEquipRef || !h4):
		return w.stop(causeDictionary, tags.ServiceOrd, "the hs dictionary is not installed, so no device is implied equip and no "+
			w.rel+" is implied by a rule (an h4 dictionary has no equip rule)"), nil
	}
	return false, nil
}

// oneLoad is a Loader that answers the load it already holds.
type oneLoad struct {
	Client
	ord   string
	depth int
	nodes *pyjson.Object
}

func (o oneLoad) LoadTree(ord string, depth int, opt box.LoadOptions) (*pyjson.Object, error) {
	if ord == o.ord && depth == o.depth {
		return o.nodes, nil
	}
	return o.Client.LoadTree(ord, depth, opt)
}

// relationTests are the tests on the point itself: a direct relation of the id that is not the
// outbound one, and a point under a null proxy extension.
func (w *reWalk) relationTests() bool {
	for _, r := range relationsWith(w.entry, w.rel, true) {
		if r.source == "direct" {
			return w.stop(causeDirect, w.point+"/"+r.slot, "the point holds a direct inbound relation "+w.rel+
				": a direct relation by id ends the search for an implied one")
		}
	}
	w.step("direct relation by id", w.point, "none")
	if w.rel != reEquipRef {
		return false
	}
	typ, defaulted := w.proxyExt()
	if typ == nullProxyExt {
		why := "the point's proxyExt is " + nullProxyExt + " (a logic point, bound to no device)"
		if defaulted {
			why = "the point's proxyExt is not in the load: a control point's proxyExt is left out at its declared default, " + nullProxyExt
		}
		return w.stop(causeNullProxy, w.point+"/proxyExt", why+": no equipRef is implied for it, whatever tags its ancestors hold")
	}
	w.step("proxy extension", w.point+"/proxyExt", typ)
	return false
}

// proxyExt is the type of the point's proxyExt: the type the load carries, or, when the load leaves
// the property out or lists it by name only, the declared default of a control point (BControlPoint
// declares new BNullProxyExt()); defaulted says which. "" for a point that is not a control point.
func (w *reWalk) proxyExt() (typ string, defaulted bool) {
	if typ = nodeType(w.nodes, "proxyExt"); typ != "" {
		return typ, false
	}
	if strings.HasPrefix(nodeType(w.nodes, ""), "control:") {
		return nullProxyExt, true
	}
	return "", false
}

// ancestors walks the ancestors, nearest first, to the first equip (equipRef) or equip or space
// (siteRef); the walk is cut at reMaxAncestor levels.
func (w *reWalk) ancestors() error {
	last := w.point
	wants := []string{tcEquipTag}
	if w.rel == reSiteRef {
		wants = append(wants, "hs:space")
	}
	for _, a := range ancestorOrds(w.point, reMaxAncestor) {
		nodes, err := w.t.Ctx.Session.Client.(Client).LoadTree(a, 1, box.LoadOptions{})
		if err != nil {
			return err
		}
		relations := "none" // only siteRef reads the relations of an ancestor
		if w.rel == reSiteRef {
			relations = "all"
		}
		entry, err := w.t.tagEntryOf(a, nodes, true, relations)
		if err != nil {
			return err
		}
		last = a
		found := ""
		for _, id := range wants {
			if found == "" && hasTagID(entry, id) {
				found = id
			}
		}
		if found == "" {
			w.step("ancestor with "+strings.Join(wants, " or "), a, "no")
			continue
		}
		w.step("ancestor with "+strings.Join(wants, " or "), a, found)
		if w.rel == reSiteRef && len(relationsWith(entry, reSiteRef, false)) == 0 {
			w.stop(causeNoSite, a, a+" is "+found+" and holds no "+reSiteRef+" (direct or implied): the point inherits its siteRef from it")
		} else {
			w.stop(causeUnknown, a, a+" is "+found+" yet the station implies no "+w.rel+" for the point: this tool does not know the rule that withholds it")
		}
		return nil
	}
	if last == "station:|slot:/" {
		w.stop(causeNoEquip, last, "no ancestor of the point up to the station root has "+strings.Join(wants, " or ")+" (direct or implied)")
	} else {
		w.stop(causeUnknown, last, fmt.Sprintf("the ancestor walk was cut after %d levels at %s: nothing found so far", reMaxAncestor, last))
	}
	return nil
}
