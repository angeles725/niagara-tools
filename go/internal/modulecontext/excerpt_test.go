package modulecontext

import (
	"strings"
	"testing"
)

func TestFindKeepsTheWholeSectionOfAHeading(t *testing.T) {
	for name, c := range map[string]struct{ doc, anchor, want string }{
		"a deeper heading belongs to the section": {"## A\none\n### B\ntwo\n## C\nthree\n", "## A", "## A\none\n### B\ntwo"},
		"a heading of the same level ends it":     {"### A\none\n### B\ntwo\n", "### A", "### A\none"},
		"a higher heading ends it":                {"### A\none\n# B\ntwo\n", "### A", "### A\none"},
		"a comment in a fence is not a heading":   {"## A\n```sh\n# run\nx\n```\nend\n## B\n", "## A", "## A\n```sh\n# run\nx\n```\nend"},
		"an inner tilde line does not close it":   {"## A\n```\n~~~\n# x\n```\nend\n## B\n", "## A", "## A\n```\n~~~\n# x\n```\nend"},
		"a hash without a space is text":          {"## A\n#1746 stays\n## B\n", "## A", "## A\n#1746 stays"},
	} {
		line, got, clipped := find([]byte(c.doc), c.anchor, 1)
		if line != 1 || got != c.want || clipped {
			t.Errorf("%s: line %d, clipped %v, excerpt %q; want %q", name, line, clipped, got, c.want)
		}
	}
}

func TestFindMarksALongSectionAsClipped(t *testing.T) {
	doc := "## A\nshort\n### B\n" + strings.Repeat("x", maxExcerpt) + "\n"
	if _, got, clipped := find([]byte(doc), "## A", 1); !clipped || len(got) != maxExcerpt {
		t.Errorf("clipped %v with %d bytes; want a clipped excerpt of %d", clipped, len(got), maxExcerpt)
	}
}

func TestFindAcceptsAnAnchorLongerThanAnExcerptAtTheLineStart(t *testing.T) {
	anchor := strings.Repeat("a", maxExcerpt+1)
	if line, got, clipped := find([]byte(anchor+"\n"), anchor, 1); line != 1 || !clipped || len(got) != maxExcerpt {
		t.Errorf("line %d, clipped %v, %d bytes", line, clipped, len(got))
	}
}
