package writeops

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// facetsType is the slot type whose read-back compares parsed keys and values, not text (#1360).
const facetsType = "baja:Facets"

// facetEntry is one key of a facets text: "key=t:value", t the one-letter type tag.
type facetEntry struct{ key, tag, value string }

// parseFacets reads "key=t:value|key=t:value" (a "\" escapes the next character). It refuses what it cannot
// read faithfully (an entry without "=" or a type tag, a key given twice) so the caller compares the text.
func parseFacets(text string) ([]facetEntry, bool) {
	if text == "" {
		return nil, true
	}
	var parts []string
	var cur strings.Builder
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case c == '\\' && i+1 < len(text):
			cur.WriteByte(c)
			i++
			cur.WriteByte(text[i])
		case c == '|':
			parts = append(parts, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	parts = append(parts, cur.String())
	seen, out := map[string]bool{}, []facetEntry{}
	for _, p := range parts {
		key, rest, ok := strings.Cut(p, "=")
		tag, value, ok2 := strings.Cut(rest, ":")
		if !ok || !ok2 || key == "" || len(tag) != 1 || seen[key] {
			return nil, false
		}
		seen[key] = true
		out = append(out, facetEntry{key, tag, value})
	}
	return out, true
}

// numericTags are the facet number types: an integer bound the station keeps as a double is the same bound.
const numericTags = "idfl"

var unitScale = regexp.MustCompile(`^\*\s*([+-]?[0-9.]+(?:[eE][+-]?[0-9]+)?)\s*([+-]\s*[0-9.]+(?:[eE][+-]?[0-9]+)?)?$`)

// unitParts is a unit value "name;symbol;dimension;*scale+offset;": its name, and the scale and offset it carries.
func unitParts(v string) (name string, scale, offset *float64) {
	fields := strings.Split(v, ";")
	for _, f := range fields[1:] {
		if m := unitScale.FindStringSubmatch(strings.TrimSpace(f)); m != nil {
			if x, ok := pyjson.ParseFloat(m[1]); ok {
				scale = &x
			}
			if m[2] != "" {
				if x, ok := pyjson.ParseFloat(strings.Join(strings.Fields(m[2]), "")); ok {
					offset = &x
				}
			}
		}
	}
	return fields[0], scale, offset
}

// sameFacet is true when two entries of one key hold the same value: numbers by value across i/d/f/l, units by
// name and, when both carry them, scale and offset, anything else by tag and text.
func sameFacet(a, b facetEntry) bool {
	if strings.Contains(numericTags, a.tag) && strings.Contains(numericTags, b.tag) {
		x, ok1 := pyjson.ParseFloat(a.value)
		y, ok2 := pyjson.ParseFloat(b.value)
		if ok1 && ok2 {
			return closeNumbers(x, y)
		}
	}
	if a.tag != b.tag {
		return false
	}
	if a.tag == "u" {
		an, as, ao := unitParts(a.value)
		bn, bs, bo := unitParts(b.value)
		if an != bn {
			return false
		}
		if as != nil && bs != nil && !closeNumbers(*as, *bs) {
			return false
		}
		if ao != nil && bo != nil && !closeNumbers(*ao, *bo) {
			return false
		}
		return true
	}
	return a.value == b.value
}

// compareFacets lists the keys on which two facets texts differ as {key: {sent, read}} (nil for a side without
// the key); ok is false when a text cannot be parsed, which falls back to comparing the text.
func compareFacets(sent, read string) (coerced *pyjson.Object, ok bool) {
	s, ok1 := parseFacets(sent)
	r, ok2 := parseFacets(read)
	if !ok1 || !ok2 {
		return nil, false
	}
	coerced = pyjson.NewObject()
	byKey := map[string]facetEntry{}
	for _, e := range r {
		byKey[e.key] = e
	}
	val := func(e facetEntry) any { return e.tag + ":" + e.value }
	for _, e := range s {
		got, found := byKey[e.key]
		switch {
		case !found:
			coerced.Set(e.key, obj("sent", val(e), "read", nil))
		case !sameFacet(e, got):
			coerced.Set(e.key, obj("sent", val(e), "read", val(got)))
		}
		delete(byKey, e.key)
	}
	for _, e := range r {
		if _, left := byKey[e.key]; left {
			coerced.Set(e.key, obj("sent", nil, "read", val(e)))
		}
	}
	return coerced, true
}

// facetsReadback is the verdict of a facets slot and what to report as observed: the text read when every key
// agrees (or the text is unparseable and equal), else {value, coerced} naming each key that differs.
func facetsReadback(observed, requested any) (any, string) {
	sent, ok1 := requested.(string)
	read, ok2 := observed.(string)
	if !ok1 || !ok2 {
		return observed, verdict(observed, requested)
	}
	coerced, ok := compareFacets(sent, read)
	switch {
	case !ok:
		return observed, verdict(observed, requested)
	case len(coerced.Keys()) == 0:
		return observed, "verified"
	}
	return obj("value", read, "coerced", coerced), "mismatch"
}
