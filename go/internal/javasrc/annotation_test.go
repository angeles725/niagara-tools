package javasrc

import (
	"reflect"
	"strings"
	"testing"
)

// step is one AnnotationSkip.Step result, with Open() after it.
type step struct {
	n           int
	ended, open bool
}

func TestAnnotationSkip(t *testing.T) {
	type at struct {
		line string
		k    int
	}
	for _, tc := range []struct {
		name  string
		steps []at
		want  []step
	}{
		{"marker annotation", []at{{`@Override public void f()`, 0}},
			[]step{{len(`@Override `), true, false}}},
		{"annotation at a line end", []at{{`@Deprecated`, 0}},
			[]step{{len(`@Deprecated`), true, false}}},
		{"qualified name, blanks before its (", []at{{`@a.b.C  (x)`, 0}, {`@a.b.C  (x)`, 9}, {`@a.b.C  (x)`, 10}},
			[]step{{len(`@a.b.C  (`), false, true}, {1, false, true}, {1, true, false}}},
		{"nested parentheses and annotations stay inside", []at{{`@A(f(@B(1)))`, 0}, {`@A(f(@B(1)))`, 3}, {`@A(f(@B(1)))`, 4},
			{`@A(f(@B(1)))`, 5}, {`@A(f(@B(1)))`, 7}, {`@A(f(@B(1)))`, 9}, {`@A(f(@B(1)))`, 10}, {`@A(f(@B(1)))`, 11}},
			[]step{{3, false, true}, {1, false, true}, {1, false, true}, {1, false, true}, {1, false, true}, {1, false, true}, {1, false, true}, {1, true, false}}},
		{"argument list across lines", []at{{`@Ann(`, 0}, {`  v = "")`, 0}, {`  v = "")`, 8}},
			[]step{{5, false, true}, {1, false, true}, {1, true, false}}},
		{"an @ inside code starts one too", []at{{`x@y z`, 1}}, []step{{len(`@y `), true, false}}},
		{"not an annotation", []at{{`@ x`, 0}, {`a(`, 1}}, []step{{0, false, false}, {0, false, false}}},
	} {
		var a AnnotationSkip
		var got []step
		for _, s := range tc.steps {
			n, ended := a.Step(s.line, s.k)
			got = append(got, step{n, ended, a.Open()})
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestNiagaraProperties: one-line and multi-line annotations, the opening line number, a bare name with its
// "(" on a later line, an annotation open at the end, and no "(" or name in a literal or comment counted.
func TestNiagaraProperties(t *testing.T) {
	type ann struct {
		text string
		line int
	}
	for _, tc := range []struct {
		name  string
		lines []string
		want  []ann
	}{
		{"one-line pair", []string{`@NiagaraProperty(name = "a")`, `@NiagaraProperty(name = "b")`},
			[]ann{{` @NiagaraProperty(name = "a")`, 1}, {` @NiagaraProperty(name = "b")`, 2}}},
		{"multi-line", []string{"class A {", "  @NiagaraProperty(", `    name = "a",`, "  )", "  int a;"},
			[]ann{{`   @NiagaraProperty(     name = "a",   )`, 2}}},
		{"bare name", []string{"@NiagaraProperty", "(", `name = "a"`, ")"},
			[]ann{{` @NiagaraProperty ( name = "a" )`, 1}}},
		{"paren in a string", []string{`@NiagaraProperty(name = "a", defaultValue = "f(")`, `@NiagaraProperty(name = "b")`},
			[]ann{{` @NiagaraProperty(name = "a", defaultValue = "f(")`, 1}, {` @NiagaraProperty(name = "b")`, 2}}},
		{"paren in a char and after an escaped quote", []string{`@NiagaraProperty(a = '(', b = "\"(")`, "x"},
			[]ann{{` @NiagaraProperty(a = '(', b = "\"(")`, 1}}},
		{"multi-line with a closing paren in a literal", []string{"@NiagaraProperty(", `  defaultValue = ")",`, `  name = "a")`},
			[]ann{{` @NiagaraProperty(   defaultValue = ")",   name = "a")`, 1}}},
		{"paren in a text block", []string{`@NiagaraProperty(d = """`, "  (", `  """)`, "x"},
			[]ann{{` @NiagaraProperty(d = """   (   """)`, 1}}},
		{"paren in comments, raw lines", []string{`@NiagaraProperty(name = "a", // (`, "  /* (", `  don't ) */ x = 1)`, "y"},
			[]ann{{` @NiagaraProperty(name = "a", // (   /* (   don't ) */ x = 1)`, 1}}},
		{"name in a comment or a literal opens nothing", []string{`// @NiagaraProperty(name = "a")`, "/*", "@NiagaraProperty", "*/",
			`s = "@NiagaraProperty(";`, `@NiagaraProperty(name = "b")`}, []ann{{` @NiagaraProperty(name = "b")`, 6}}},
		{"apostrophe in a comment before it", []string{`/* it's */ @NiagaraProperty(name = "a")`},
			[]ann{{` /* it's */ @NiagaraProperty(name = "a")`, 1}}},
		{"open at end", []string{`@NiagaraProperty(name = "a")`, "@NiagaraProperty(", `name = "b",`}, []ann{{` @NiagaraProperty(name = "a")`, 1}}},
		{"none", []string{"class A {}"}, nil},
	} {
		var got []ann
		NiagaraProperties(tc.lines, func(text string, line int) { got = append(got, ann{text, line}) })
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

// TestAnnotations: Code has the comments blanked and the literals kept, an annotation that never closes is
// returned unclosed, and the lines it ran over are read again.
func TestAnnotations(t *testing.T) {
	got := Annotations([]string{`@A(x = "(" /* never */`, ",", "@A(", `y = 1) // (`, "@A"}, func(code string) bool {
		return strings.Contains(code, "@A")
	})
	want := []Annotation{
		{` @A(x = "(" /* never */ , @A( y = 1) // ( @A`, ` @A(x = "("  , @A( y = 1)  @A`, 1, false},
		{` @A( y = 1) // (`, ` @A( y = 1) `, 3, true},
		{` @A`, ` @A`, 5, false},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}
