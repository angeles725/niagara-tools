package lintindex

import (
	"reflect"
	"strings"
	"testing"
)

func TestGuideRefsLiteralName(t *testing.T) {
	guides := []Guide{
		{"types/unrelated.md", "lint-aXb.sh\n[CERT-doc] unrelated"},
		{"types/hit.md", "other-lint-a.b\n`lint-a.b.sh`\n[CERT-doc] nearby\nlint-a.b\nlint-a.b-longer"},
	}
	refs, cites := GuideRefs(guides, "lint-a.b.sh")
	if !reflect.DeepEqual(refs, []string{"types/hit.md:2", "types/hit.md:4"}) ||
		!reflect.DeepEqual(cites, []string{"types/hit.md:3"}) {
		t.Fatalf("refs %v, cites %v", refs, cites)
	}
}

func TestGuideRefsReplacementRune(t *testing.T) {
	// Go regexps decode an invalid UTF-8 byte as the replacement rune.
	refs, _ := GuideRefs([]Guide{{"types/a.md", "lint-\xff.sh"}}, "lint-\uFFFD.sh")
	if !reflect.DeepEqual(refs, []string{"types/a.md:1"}) {
		t.Fatalf("refs %v", refs)
	}
}

// A typical guide mentions only a few of the scripts the index looks up.
func BenchmarkGuideRefsSparse(b *testing.B) {
	prose := strings.Repeat("A guide line about lint-other.sh and module usage.\n", 1000)
	guides := []Guide{{"types/a.md", prose}, {"types/b.md", prose + "lint-example.sh\n[CERT-doc]"}}
	b.ReportAllocs()
	for b.Loop() {
		refs, cites := GuideRefs(guides, "lint-example.sh")
		if len(refs) != 1 || refs[0] != "types/b.md:1001" || len(cites) != 1 || cites[0] != "types/b.md:1002" {
			b.Fatalf("refs %v, cites %v", refs, cites)
		}
	}
}
