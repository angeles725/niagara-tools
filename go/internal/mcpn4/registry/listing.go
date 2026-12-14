package registry

import (
	"strings"
	"unicode/utf8"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// What tools/list sends is the listing form of a tool: its authored short_description and its
// input schema with every description shortened. The full text stays in the descriptor, which
// n4_help returns unchanged: registry.json is the single source of both.
const (
	// MaxListingDescription is the most characters a listed tool description holds.
	MaxListingDescription = 200
	// MaxListingPropertyDescription is the most characters a listed schema description holds.
	MaxListingPropertyDescription = 90
)

// listing is the tools/list entry {name, description, inputSchema, annotations} of a tool.
func listing(name, short string, schema *pyjson.Object, annotations any) *pyjson.Object {
	o := pyjson.NewObject()
	o.Set("name", name)
	o.Set("description", short)
	o.Set("inputSchema", shrink(schema))
	o.Set("annotations", annotations)
	return o
}

// shrink is a copy of a schema value with each "description" string cut to its first sentence and
// at most MaxListingPropertyDescription characters. A property that is itself named description
// is an object, not a string, and is copied with its own descriptions shortened.
func shrink(v any) any {
	switch x := v.(type) {
	case *pyjson.Object:
		out := pyjson.NewObject()
		for _, k := range x.Keys() {
			child, _ := x.Get(k)
			if s, ok := child.(string); ok && k == "description" {
				child = shortText(s, MaxListingPropertyDescription)
			} else {
				child = shrink(child)
			}
			out.Set(k, child)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, c := range x {
			out[i] = shrink(c)
		}
		return out
	}
	return v
}

// shortText is the first sentence of s, cut at a word boundary with "..." when it is longer than
// limit characters.
func shortText(s string, limit int) string {
	s = firstSentence(strings.TrimSpace(s))
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	cut := string([]rune(s)[:limit-3])
	if i := strings.LastIndex(cut, " "); i > 0 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,;:") + "..."
}

// abbreviations end in a full stop that does not end a sentence.
var abbreviations = []string{"e.g.", "i.e.", "etc.", "vs."}

// firstSentence is s up to its first full stop followed by a space (or the end), skipping a stop
// that closes an abbreviation.
func firstSentence(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] != '.' || (i+1 < len(s) && s[i+1] != ' ') {
			continue
		}
		abbrev := false
		for _, a := range abbreviations {
			abbrev = abbrev || strings.HasSuffix(s[:i+1], a)
		}
		if !abbrev {
			return s[:i+1]
		}
	}
	return s
}
