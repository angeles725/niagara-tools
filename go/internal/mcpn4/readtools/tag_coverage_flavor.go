package readtools

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/tags"
)

// The dictionary flavor and the origin of each point's equipRef in n4_tag_coverage (#1314). On a
// station with the hs dictionary every bound point has an equipRef, because the device is implied
// equip, so "has an equipRef" says nothing about tagging: the count splits it by where it comes from.

// The flavors of a dictionary, as far as the tool can tell: hs with implied tags observed on a
// point (the dictionary computes them: a smart dictionary), hs with none observed, hs when the
// implied tags were not read or there was no point to read, h4, and any other namespace.
const (
	flavorHsSmart = "hs_smart"
	flavorHsPlain = "hs_plain"
	flavorHs      = "hs"
	flavorH4      = "h4"
	flavorOther   = "other"
	flavorNone    = "none"
)

// tcEquipTag marks a Haystack equip.
const tcEquipTag = "hs:equip"

// tcEquipRefs counts the points by the origin of their equipRef: a direct relation, implied from a
// device (an endpoint that no direct hs:equip tags), implied from a tagged equip, implied from an
// endpoint that is none of the equips read, or none at all.
type tcEquipRefs struct{ direct, device, tagged, unclassified, none int }

// tcEquipRefOrigins classifies each point's equipRef; a direct relation beats an implied one (the
// lookup order of SmartTagSet, :108-111), and of several implied ones a tagged equip beats a device.
func tcEquipRefOrigins(points, equips []tcEntity) tcEquipRefs {
	tagged := map[string]bool{} // endpoint -> whether a direct hs:equip tags it
	for _, e := range equips {
		direct := false
		for _, id := range e.direct {
			direct = direct || id == tcEquipTag
		}
		tagged[tcEndpoint(e.ord)], tagged["h:"+e.handle] = direct, direct
	}
	var c tcEquipRefs
	for _, p := range points {
		best := 0 // 1 unclassified, 2 device, 3 tagged equip
		for _, end := range p.impliedRefs {
			switch isTagged, known := tagged[tcEndpoint(end)]; {
			case !known:
				best = max(best, 1)
			case isTagged:
				best = max(best, 3)
			default:
				best = max(best, 2)
			}
		}
		switch {
		case len(p.directRefs) > 0:
			c.direct++
		case best == 3:
			c.tagged++
		case best == 2:
			c.device++
		case best == 1:
			c.unclassified++
		default:
			c.none++
		}
	}
	return c
}

// object is the counts.equip_ref value.
func (c tcEquipRefs) object() *pyjson.Object {
	return obj("direct", c.direct, "implied_from_device", c.device, "implied_from_tagged_equip", c.tagged,
		"implied_unclassified", c.unclassified, "none", c.none)
}

// note says what a count of device-implied equipRefs means; "" when there is none.
func (c tcEquipRefs) note() string {
	if c.device == 0 {
		return ""
	}
	return fmt.Sprintf("%d point(s) have an equipRef only because their device is implied equip: nothing was tagged "+
		"for it, so they are not covered by tagging (missing_equip_ref counts only points with no equipRef at all)", c.device)
}

// tcFlavors is the flavor of each checked dictionary and the one to quote (hs, else h4, else
// none). impliedRead is whether the points' implied tags were read.
func tcFlavors(dicts []tags.Dictionary, points []tcEntity, impliedRead bool) (string, []any) {
	observed := false
	for _, p := range points {
		for _, id := range p.impliedIDs {
			observed = observed || strings.HasPrefix(id, "hs:")
		}
	}
	summary, list := flavorNone, []any{}
	for _, d := range dicts {
		f, basis := flavorOther, "namespace "+pyjson.StrRepr(d.Namespace)
		switch d.Namespace {
		case "hs":
			switch {
			case observed:
				f, basis = flavorHsSmart, "implied hs: tags were read on a point: the dictionary computes tags"
			case impliedRead && len(points) > 0:
				f, basis = flavorHsPlain, "no implied hs: tag was read on any of the points"
			default:
				f, basis = flavorHs, "the implied tags were not read, or there was no point to read them from"
			}
			summary = f
		case "h4":
			f, basis = flavorH4, "namespace h4"
			if summary == flavorNone {
				summary = f
			}
		}
		list = append(list, obj("name", d.Name, "namespace", d.Namespace, "type", nilIfEmpty(d.Type), "flavor", f, "basis", basis))
	}
	return summary, list
}

// flavorReply adds the dictionary flavor and the equipRef origins to the coverage reply.
func (r *tcRun) flavorReply(out *pyjson.Object, points, equips []tcEntity) {
	flavor, flavors := tcFlavors(r.checked, points, !r.impliedMissing)
	out.Set("dictionary_flavor", flavor)
	out.Set("dictionary_flavors", flavors)
	refs := tcEquipRefOrigins(points, equips)
	lookup(out, "counts").(*pyjson.Object).Set("equip_ref", refs.object())
	if note := refs.note(); note != "" {
		out.Set("equip_ref_note", note)
	}
}
