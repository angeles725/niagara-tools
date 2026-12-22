package javasrc

import (
	"reflect"
	"testing"
)

var sharedSrc = []string{"class A { // why", "  void f() { g(\"x\"); }", "  Runnable r = () -> {", "  };", "}"}

// what one rule does to a view of a shared file never reaches the next rule that reads it.
func TestFileViewsAreNotShared(t *testing.T) {
	f := NewFile("A.java", sharedSrc)
	for name, c := range map[string]struct {
		read  func() any
		spoil func()
	}{
		"Stripped": {func() any { return f.Stripped() }, func() { f.Stripped()[0] = "spoiled" }},
		"Comments": {func() any { return f.Comments() }, func() { f.Comments()[0] = "spoiled" }},
		"Tokens":   {func() any { return f.Tokens() }, func() { f.Tokens()[0].Text = "spoiled" }},
		"Methods":  {func() any { return f.Methods() }, func() { f.Methods()[0].Name = "spoiled" }},
		"Scopes":   {func() any { return f.Scopes() }, func() { f.Scopes()[0].Name = "spoiled" }},
	} {
		want := reflect.ValueOf(c.read()).Index(0).Interface()
		c.spoil()
		if got := reflect.ValueOf(c.read()).Index(0).Interface(); got != want {
			t.Errorf("%s after a caller wrote into it: %v, want %v", name, got, want)
		}
	}
}
