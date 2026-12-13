// Package semantic turns Niagara tags into a Project Haystack grid in the Haystack 4 JSON
// encoding (Hayson) for n4_semantic_export (opportunity O10). Pure functions: the read tool
// reads the tags; nothing here talks to a station.
package semantic

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Tag is one tag of a component: its id (hs:temp), Niagara value type and the value as the
// station encoded it.
type Tag struct {
	ID, Type string
	Value    any
}

// Relation is one relation of a component: its id (hs:equipRef) and the ORD of the other end.
type Relation struct {
	ID, Endpoint string
}

// Entity is one exported component.
type Entity struct {
	Ord       string
	Handle    string // the component handle: a relation endpoint may name it as h:<handle>
	Dis       string
	Tags      []Tag
	Relations []Relation
	Implied   map[string]bool // the ids of Tags that a dictionary rule computes and no direct tag stores
}

// Skipped is a tag that could not be converted, with why (never silently dropped).
type Skipped struct {
	Ord, Tag, Why string
}

// marker is the Hayson marker.
func marker() map[string]any { return map[string]any{"_kind": "marker"} }

// Ref is a Hayson ref to the entity with id (and its display name when known).
func Ref(id, dis string) map[string]any {
	r := map[string]any{"_kind": "ref", "val": id}
	if dis != "" {
		r["dis"] = dis
	}
	return r
}

// nonFinite is how the station writes a non-finite double or float: the type letter of the
// implied key is N and the value names it (dNaN, fpInf, dnInf: letter d or f, then NaN or p/n and Inf).
var nonFinite = regexp.MustCompile(`^[df](NaN|[pn]?Inf)$`)

// isNonFinite is whether s, a numeric value as the station wrote it, is Infinity or NaN.
func isNonFinite(s string) bool {
	if nonFinite.MatchString(s) {
		return true
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return err == nil && (math.IsInf(f, 0) || math.IsNaN(f))
}

// isNull is whether a unit or ORD value is the null one (BUnit.NULL, BOrd.DEFAULT).
func isNull(v any) bool {
	s, isStr := v.(string)
	return v == nil || isStr && (strings.TrimSpace(s) == "" || strings.EqualFold(strings.TrimSpace(s), "null"))
}

// value converts one tag value to Hayson; ok false with the reason when it cannot.
func value(t Tag) (any, string) {
	s, isStr := t.Value.(string)
	switch t.Type {
	case "baja:Marker":
		return marker(), ""
	case "baja:Boolean":
		if v, ok := t.Value.(bool); ok {
			return v, ""
		}
		if b, err := strconv.ParseBool(s); isStr && err == nil {
			return b, ""
		}
	case "baja:Double", "baja:Float", "baja:Integer", "baja:Long":
		if isStr && isNonFinite(s) {
			return nil, fmt.Sprintf("value %s is not finite: a Haystack number is finite (a numeric point with no min or max facet implies an infinite bound)", s)
		}
		if f, err := strconv.ParseFloat(strings.TrimSpace(s), 64); isStr && err == nil {
			return map[string]any{"_kind": "number", "val": f}, ""
		}
		if n, ok := t.Value.(float64); ok {
			if math.IsInf(n, 0) || math.IsNaN(n) {
				return nil, fmt.Sprintf("value %v is not finite: a Haystack number is finite", n)
			}
			return map[string]any{"_kind": "number", "val": n}, ""
		}
	case "baja:String":
		if isStr {
			return s, ""
		}
	case "baja:Unit":
		if isNull(t.Value) {
			return nil, "null unit (BUnit.NULL): the point has no units facet, so there is no unit to export"
		}
		return nil, "type " + t.Type + " has no Haystack conversion here"
	case "baja:Ord":
		if isNull(t.Value) {
			return nil, "default ORD (null): it names nothing, so there is no ref to export"
		}
		return nil, "type " + t.Type + " has no Haystack conversion here"
	default:
		return nil, "type " + t.Type + " has no Haystack conversion here"
	}
	return nil, fmt.Sprintf("value %v is not a %s", t.Value, t.Type)
}
