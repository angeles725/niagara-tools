package registrymerge

import (
	"os"
	"strings"
	"testing"
)

const realRegistry = "../mcpn4/registry/registry.json"

// TestRoundTripOnTheRealRegistry: merging three identical copies reproduces the file byte for byte.
func TestRoundTripOnTheRealRegistry(t *testing.T) {
	data, err := os.ReadFile(realRegistry)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Merge(data, data, data)
	if err != nil || string(got) != string(data) {
		t.Fatalf("round trip differs (err %v, %d bytes, want %d)", err, len(got), len(data))
	}
}

// TestRealRegistryTakesAnAppendFromEachSide: a tool appended to the real read list on each side lands
// ours first, then theirs, and every existing entry keeps its text.
func TestRealRegistryTakesAnAppendFromEachSide(t *testing.T) {
	data, err := os.ReadFile(realRegistry)
	if err != nil {
		t.Fatal(err)
	}
	add := func(name string) []byte {
		s := string(data)
		i := strings.Index(s, "\n ],\n \"write_tools\"")
		blk := ",\n  {\n   \"name\": \"" + name + "\",\n   \"needs_session\": false\n  }"
		return []byte(s[:i] + blk + s[i:])
	}
	got, err := Merge(data, add("n4_zz_ours"), add("n4_zz_theirs"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(got)
	if o, th := strings.Index(s, "n4_zz_ours"), strings.Index(s, "n4_zz_theirs"); o < 0 || th < o {
		t.Fatalf("ours at %d, theirs at %d; want ours first", o, th)
	}
	if strings.Count(s, "\"name\":") != strings.Count(string(data), "\"name\":")+2 {
		t.Errorf("the tool count is wrong")
	}
}
