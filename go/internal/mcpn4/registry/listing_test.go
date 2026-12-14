package registry_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/registry"
)

// allTools are the read and write tools in registry order.
func allTools() []registry.Tool {
	r := registry.Default()
	return append(append([]registry.Tool{}, r.Read...), r.Write...)
}

func TestListingDescriptionIsShort(t *testing.T) {
	t.Parallel()
	for _, tool := range allTools() {
		desc, _ := tool.Listing.Get("description")
		s, _ := desc.(string)
		if n := utf8.RuneCountInString(s); n == 0 || n > registry.MaxListingDescription {
			t.Errorf("%s: listing description is %d characters, want 1..%d", tool.Name, n, registry.MaxListingDescription)
		}
		if full, _ := tool.Descriptor.Get("description"); full == s && len(s) > registry.MaxListingDescription {
			t.Errorf("%s: the listing carries the full description", tool.Name)
		}
	}
}

func TestListingPropertyDescriptionsAreShort(t *testing.T) {
	t.Parallel()
	for _, tool := range allTools() {
		schema, _ := tool.Listing.Get("inputSchema")
		walkDescriptions(schema, func(s string) {
			if n := utf8.RuneCountInString(s); n > registry.MaxListingPropertyDescription {
				t.Errorf("%s: a listed property description is %d characters, want at most %d: %.60s...",
					tool.Name, n, registry.MaxListingPropertyDescription, s)
			}
		})
	}
}

// walkDescriptions calls f with every "description" string below v (a property named description
// is an object, not a string, and is walked into).
func walkDescriptions(v any, f func(string)) {
	switch x := v.(type) {
	case *pyjson.Object:
		for _, k := range x.Keys() {
			child, _ := x.Get(k)
			if s, ok := child.(string); ok && k == "description" {
				f(s)
			} else {
				walkDescriptions(child, f)
			}
		}
	case []any:
		for _, c := range x {
			walkDescriptions(c, f)
		}
	}
}

func TestListingKeepsTheSchemaShapeAndTheFullTextStaysInTheDescriptor(t *testing.T) {
	t.Parallel()
	for _, tool := range allTools() {
		if got := strings.Join(tool.Listing.Keys(), ","); got != "name,description,inputSchema,annotations" {
			t.Errorf("%s: listing keys = %s", tool.Name, got)
		}
		if shape(tool.Schema) != schemaShape(tool.Listing) {
			t.Errorf("%s: the listed schema differs from the full schema beyond its descriptions", tool.Name)
		}
	}
	nav := tool(t, "n4_station_health")
	full, _ := nav.Descriptor.Get("description")
	if s, _ := full.(string); len(s) < 10000 {
		t.Errorf("the full n4_station_health description was cut: %d bytes", len(s))
	}
}

func schemaShape(listing *pyjson.Object) string {
	v, _ := listing.Get("inputSchema")
	return shape(v)
}

// shape renders v without any description string.
func shape(v any) string {
	var b strings.Builder
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case *pyjson.Object:
			b.WriteString("{")
			for _, k := range x.Keys() {
				child, _ := x.Get(k)
				if _, isStr := child.(string); isStr && k == "description" {
					continue
				}
				b.WriteString(k + ":")
				walk(child)
				b.WriteString(",")
			}
			b.WriteString("}")
		case []any:
			b.WriteString("[")
			for _, c := range x {
				walk(c)
				b.WriteString(",")
			}
			b.WriteString("]")
		default:
			b.WriteString(pyjson.Repr(v))
		}
	}
	walk(v)
	return b.String()
}

func tool(t *testing.T, name string) registry.Tool {
	t.Helper()
	for _, tl := range allTools() {
		if tl.Name == name {
			return tl
		}
	}
	t.Fatalf("no tool %s", name)
	return registry.Tool{}
}

func TestParseRefusesAToolWithoutAShortDescription(t *testing.T) {
	t.Parallel()
	doc := `{"server": {"name": "x", "version": "1", "protocol_versions": ["v"]}, "cli": {"usage": "u", "help": "h"},
	 "read_tools": [{"name": "a", "description": "d", "inputSchema": {}, "annotations": {}, "needs_session": true, "profile": "core"%s}],
	 "write_tools": []}`
	if _, err := registry.Parse([]byte(strings.Replace(doc, "%s", "", 1))); err == nil ||
		!strings.Contains(err.Error(), "short_description") {
		t.Errorf("a tool without short_description: err = %v", err)
	}
	if _, err := registry.Parse([]byte(strings.Replace(doc, "%s", `, "short_description": "s"`, 1))); err != nil {
		t.Errorf("a tool with one: %v", err)
	}
	long := strings.Repeat("x", registry.MaxListingDescription+1)
	if _, err := registry.Parse([]byte(strings.Replace(doc, "%s", `, "short_description": "`+long+`"`, 1))); err == nil ||
		!strings.Contains(err.Error(), "short_description") {
		t.Errorf("an overlong short_description: err = %v", err)
	}
}
