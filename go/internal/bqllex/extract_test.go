package bqllex

import (
	"reflect"
	"testing"
)

func texts(f Found) []string {
	var out []string
	for _, q := range f.Queries {
		out = append(out, q.Text)
	}
	return out
}

func TestJavaTakesTheBqlOfAnOrdLiteralWithItsLine(t *testing.T) {
	src := "class A {\n  Object o = BOrd.make(\"station:|slot:/|bql:select name from baja:Component\");\n}\n"
	f := Extract("A.java", []byte(src))
	want := []Query{{File: "A.java", Line: 2, Text: "select name from baja:Component"}}
	if !reflect.DeepEqual(f.Queries, want) || f.Dynamic != 0 {
		t.Errorf("got %+v, want %+v", f, want)
	}
}

func TestJavaJoinsLiteralsAddedTogetherAndSkipsADynamicOne(t *testing.T) {
	src := "class A {\n  String a = \"bql:select a \" + \"from b:C\";\n" +
		"  String b = \"bql:select a from b:C where x = '\" + v;\n}\n"
	f := Extract("A.java", []byte(src))
	if got := texts(f); !reflect.DeepEqual(got, []string{"select a from b:C"}) || f.Dynamic != 1 {
		t.Errorf("queries %q dynamic %d, want one joined query and one dynamic skip", got, f.Dynamic)
	}
}

func TestJavaIgnoresCommentsAndProse(t *testing.T) {
	src := "class A {\n  // \"bql:select x from y:Z\"\n  String m = \"expected a bql: prefix\";\n}\n"
	if f := Extract("A.java", []byte(src)); len(f.Queries) != 0 || f.Dynamic != 0 {
		t.Errorf("got %+v, want nothing: a comment and prose are no queries", f)
	}
}

func TestJavaSqlInAFileThatNeverSaysBqlIsNoQuery(t *testing.T) {
	src := "class A {\n  String s = \"select a from t\";\n}\n"
	if f := Extract("A.java", []byte(src)); len(f.Queries) != 0 {
		t.Errorf("got %+v, want nothing", f)
	}
}

func TestJavaBareSelectCountsInAFileThatNamesBql(t *testing.T) {
	src := "class A {\n  String q = \"select a from b:C\";\n  Object o = BOrd.make(\"bql:\" + q);\n}\n"
	if got := texts(Extract("A.java", []byte(src))); !reflect.DeepEqual(got, []string{"select a from b:C"}) {
		t.Errorf("got %q", got)
	}
}

func TestJavaTextBlockKeepsItsStartLine(t *testing.T) {
	src := "class A {\n  String q = \"\"\"\n    bql:select a\n      from b:C\"\"\";\n}\n"
	f := Extract("A.java", []byte(src))
	if len(f.Queries) != 1 || f.Queries[0].Line != 2 || f.Queries[0].Text != "select a\n      from b:C" {
		t.Errorf("got %+v", f.Queries)
	}
}

func TestJSReadsStringsAndTemplates(t *testing.T) {
	src := "var a = 'bql:select a from b:C';\nvar b = `bql:select a from ${t}`;\n" +
		"var c = \"station:|bql:select b from d:E\";\n"
	f := Extract("x.js", []byte(src))
	want := []Query{{File: "x.js", Line: 1, Text: "select a from b:C"}, {File: "x.js", Line: 3, Text: "select b from d:E"}}
	if !reflect.DeepEqual(f.Queries, want) || f.Dynamic != 1 {
		t.Errorf("got %+v, want %+v and one dynamic template", f, want)
	}
}

func TestBogAndPxAttributesAreUnescapedAndNumberedByLine(t *testing.T) {
	src := "<bajaObjectGraph>\n <p n=\"ord\" v=\"station:|slot:/|bql:select a from b:C where n = &apos;x&apos;\"/>\n" +
		" <p n=\"o\" v=\"slot:/a\"/>\n</bajaObjectGraph>\n"
	f := Extract("v.px", []byte(src))
	want := []Query{{File: "v.px", Line: 2, Text: "select a from b:C where n = 'x'"}}
	if !reflect.DeepEqual(f.Queries, want) {
		t.Errorf("got %+v, want %+v", f.Queries, want)
	}
}

func TestMarkdownReadsInlineQueriesAndFencedJava(t *testing.T) {
	src := "Use `bql:select a from b:C` here.\n\n```java\nBOrd.make(\"bql:select z from y:X\");\n```\n" +
		"```bql\nselect q\nfrom r:S\n```\nplain \"bql:select no from code\"\n"
	f := Extract("g.md", []byte(src))
	want := []Query{
		{File: "g.md", Line: 1, Text: "select a from b:C"},
		{File: "g.md", Line: 4, Text: "select z from y:X"},
		{File: "g.md", Line: 7, Text: "select q\nfrom r:S"},
	}
	if !reflect.DeepEqual(f.Queries, want) {
		t.Errorf("got %+v, want %+v", f.Queries, want)
	}
}

func TestAnUnrelatedFileTypeHoldsNoQueries(t *testing.T) {
	if f := Extract("a.txt", []byte("bql:select a from b:C")); len(f.Queries) != 0 {
		t.Errorf("got %+v", f)
	}
}

func TestAnOrdContinuationAfterTheQueryIsNotPartOfIt(t *testing.T) {
	src := "class A {\n  String a = \"station:|slot:/|bql:select a from b:C|view:file:ITableToCsv\";\n" +
		"  String b = \"bql:select a from b:C where n = 'x|y' and m = \\\"p|q\\\" |view:x\";\n}\n"
	want := []string{"select a from b:C", `select a from b:C where n = 'x|y' and m = "p|q"`}
	if got := texts(Extract("A.java", []byte(src))); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMarkdownIllustrationsAreSkippedNotFailed(t *testing.T) {
	src := "Ellipsis `bql:select … from a:B`, placeholder `bql:select * from <module:Type>`, \"three dots\" " +
		"`bql:select ... from x`, a cut `bql:select *\").get(null)`, and `bql:select a from b:C`.\n" +
		"```java\nBOrd.make(\"bql:select … from y:X\");\n```\n"
	f := Extract("g.md", []byte(src))
	if got := texts(f); !reflect.DeepEqual(got, []string{"select a from b:C"}) || f.Dynamic != 5 {
		t.Errorf("queries %q, skipped %d; want the one real query and 5 illustrations skipped", got, f.Dynamic)
	}
}

func TestAnEllipsisInRealJavaIsStillAFailure(t *testing.T) {
	f := Extract("A.java", []byte("class A {\n  String a = \"bql:select … from b:C\";\n}\n"))
	if len(f.Queries) != 1 || f.Dynamic != 0 {
		t.Errorf("got %+v: only a guide's illustrations are skipped, never code", f)
	}
}
