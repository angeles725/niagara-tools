package typeindex

import (
	"reflect"
	"testing"
)

// TestLexiconKeys: names only, in file order; a comment, a continued value and a blank line are no key, and the key
// ends at the first "=", ":" or blank.
func TestLexiconKeys(t *testing.T) {
	t.Parallel()
	got := LexiconKeys([]byte(alphaLexicon + "! note\r\n\r\nlast\\ key=v\r\n"))
	want := []string{"hello", "foo.bar", "baz", "hello", "last key"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("keys = %q, want %q", got, want)
	}
}

// TestBuildLexicon: the root lexicon of each module jar (<name>.lexicon, else module.lexicon) is indexed sorted and
// de-duplicated; another module's language file inside the jar is not read, and no value reaches the index.
func TestBuildLexicon(t *testing.T) {
	t.Parallel()
	x := build(t)
	if want := []string{"baz", "foo.bar", "hello"}; !reflect.DeepEqual(x.Lexicon["alpha"], want) {
		t.Errorf("alpha keys = %q, want %q", x.Lexicon["alpha"], want)
	}
	if !x.HasLexicons() || !x.HasKey("alpha", "hello") || !x.HasKey("core", "Obj.displayName") {
		t.Errorf("a key that was written is not found: %v", x.Lexicon)
	}
	absent := []struct{ mod, key string }{{"alpha", "ignored"}, {"alpha", "Hi"}, {"core", "hello"}, {"nope", "hello"}}
	for _, c := range absent {
		if x.HasKey(c.mod, c.key) {
			t.Errorf("HasKey(%s, %s) is true", c.mod, c.key)
		}
	}
	if (&Index{}).HasLexicons() {
		t.Error("an index with no lexicon says it has one")
	}
}

// TestOpenSortsLexicon: an index file written by hand, with its keys out of order, is searched correctly.
func TestOpenSortsLexicon(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, dir+"/9.9.json", `{"version":"9.9","modules":{},"types":{},"classes":{},"lexicon":{"m":["b","c","a"]}}`)
	x, err := Open(dir, "9.9")
	if err != nil || !x.HasKey("m", "a") || !x.HasKey("m", "c") || x.HasKey("m", "d") {
		t.Errorf("Open: %v, lexicon %v", err, x)
	}
}
