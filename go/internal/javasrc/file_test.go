package javasrc

import (
	"reflect"
	"testing"
)

func TestFile(t *testing.T) {
	raw := []string{"class A { // c", "  void f() {", "    x(); /* open"}
	f := NewFile("src/A.java", raw)
	if f.Path != "src/A.java" || !reflect.DeepEqual(f.Raw, raw) {
		t.Fatalf("NewFile kept %q %q", f.Path, f.Raw)
	}
	wantStripped, wantEnd := Strip(raw)
	if got := f.Stripped(); !reflect.DeepEqual(got, wantStripped) {
		t.Errorf("Stripped() = %q, want %q", got, wantStripped)
	}
	if got := f.End(); got != wantEnd || got != OpenComment {
		t.Errorf("End() = %v, want %v", got, wantEnd)
	}
	if got, want := f.Methods(), Methods(wantStripped); !reflect.DeepEqual(got, want) {
		t.Errorf("Methods() = %v, want %v", got, want)
	}
	if got, want := f.Tokens(), Tokens(wantStripped); !reflect.DeepEqual(got, want) {
		t.Errorf("Tokens() = %v, want %v", got, want)
	}
	if _, want, _ := StripComments(raw); !reflect.DeepEqual(f.Comments(), want) {
		t.Errorf("Comments() = %q, want %q", f.Comments(), want)
	}
	// Scanned once: a later change of Raw is not read again.
	f.Raw = []string{"class B {}"}
	if got := f.Tokens(); !reflect.DeepEqual(got, Tokens(wantStripped)) || !reflect.DeepEqual(f.Stripped(), wantStripped) {
		t.Errorf("scanned again: %v", got)
	}
}

func TestFileEmpty(t *testing.T) {
	f := NewFile("E.java", nil)
	if len(f.Stripped()) != 0 || f.End() != Closed || len(f.Methods()) != 0 {
		t.Errorf("empty file: %q %v %v", f.Stripped(), f.End(), f.Methods())
	}
}
