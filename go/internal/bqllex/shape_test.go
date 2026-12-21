package bqllex

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const fromRow = ": not a BQL extent: write module:Type (e.g. control:NumericPoint), a history path /station/history, " +
	"openAlarms or ackPendingAlarms: "

func failRows(out string) []string {
	var rows []string
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "FAIL") {
			rows = append(rows, l)
		}
	}
	return rows
}

// judge runs bql-lex over one file and wants no stderr, the given FAIL rows (@ is the file) and the matching exit.
func judge(t *testing.T, name, body string, want ...string) {
	t.Helper()
	f := newFixture(t)
	path := filepath.Join(t.TempDir(), name)
	write(t, path, body, 0o644)
	code, out, errs := f.run(path)
	for i := range want {
		want[i] = strings.ReplaceAll(want[i], "@", path)
	}
	wantCode := 0
	if len(want) > 0 {
		wantCode = 1
	}
	if got := strings.Join(failRows(out), "\n"); code != wantCode || got != strings.Join(want, "\n") || errs != "" {
		t.Errorf("%s: exit %d, want %d\nrows %q\nwant %q\nerr %q", body, code, wantCode, got,
			strings.Join(want, "\n"), errs)
	}
}

func TestAFromNameWithoutAModulePrefixIsAFail(t *testing.T) {
	f := newFixture(t)
	code, out, errs := f.run("--query", "select * from NoPrefix where x = 1")
	want := "FAIL  <arg>:1  from NoPrefix" + fromRow + "select * from NoPrefix where x = 1\n" +
		"SUMMARY  bql-lex  queries=1 ok=0 fail=1 skipped=0\n"
	if code != 1 || out != want || errs != "" {
		t.Errorf("exit %d\nout %q\nwant %q\nerr %q", code, out, want, errs)
	}
	judge(t, "A.java", "class A {\n  String q = \"station:|slot:/|bql:select * from NumericPoint\";\n}\n",
		"FAIL  @:2  from NumericPoint"+fromRow+"select * from NumericPoint")
	judge(t, "v.px", "<a>\n <p v=\"bql:select * FROM openalarm\"/>\n</a>\n",
		"FAIL  @:2  from openalarm"+fromRow+"select * FROM openalarm")
	judge(t, "B.java", "class B {\n  // bql\n  String q = \"select * from NoPrefix\";\n}\n",
		"FAIL  @:3  from NoPrefix"+fromRow+"select * from NoPrefix")
}

func TestEveryDocumentedFromFormIsSilent(t *testing.T) {
	queries := []string{
		"select name, toString from control:ControlPoint",
		"select timestamp, value from /myStation/myHistory where value > 80",
		"select * from openAlarms",
		"select * from ackPendingAlarms order by timestamp desc",
		"select from openAlarms",
		"select * where sourceState = 'offnormal'",
		"select name from baja:Component where n = 'from NoPrefix where'",
		"historyFunc:HistoryRollup.rollup((select * from /demo/MyHistory), baja:RelTime '1800000')",
		"select slotPath from schedule:AbstractSchedule stop",
		"select * from %s where x = %s",
		"select * from {0}",
		"select * from alarm%s",
		"select * from <module:Type>",
		"select *",
		"select name from control:NumericPoint order by in",
	}
	f := newFixture(t)
	var args []string
	for _, q := range queries {
		args = append(args, "--query", "bql:"+q)
	}
	code, out, errs := f.run(args...)
	if code != 0 || len(failRows(out)) != 0 || errs != "" {
		t.Errorf("exit %d\nrows %q\nerr %q", code, failRows(out), errs)
	}
}

func TestAQueryThatEndsTooEarlyIsAFail(t *testing.T) {
	ends := []struct{ query, last string }{
		{"select * from a:B where", "where"}, {"select * from a:B WHERE x =", "="},
		{"select * from a:B where x !=", "!="}, {"select * from a:B where x <", "<"},
		{"select * from a:B where x >", ">"}, {"select * from a:B where x <=", "<="},
		{"select * from a:B where x >=", ">="}, {"select * from a:B where x like", "like"},
		{"select * from a:B where x in", "in"}, {"select * from a:B where x = 1 and", "and"},
		{"select * from a:B where x = 1 or", "or"}, {"select * from a:B where not", "not"},
		{"select name from", "from"}, {"select", "select"}, {"select * from a:B order by", "order by"},
		{"select name,", ","},
	}
	f := newFixture(t)
	var args []string
	var want []string
	for i, e := range ends {
		args = append(args, "--query", "bql:"+e.query)
		want = append(want, "FAIL  <arg>:"+strconv.Itoa(i+1)+`  incomplete query: nothing follows "`+e.last+`": bql:`+e.query)
	}
	code, out, errs := f.run(args...)
	if got := strings.Join(failRows(out), "\n"); code != 1 || got != strings.Join(want, "\n") || errs != "" {
		t.Errorf("exit %d\nrows %q\nwant %q\nerr %q", code, got, strings.Join(want, "\n"), errs)
	}
}

func TestAnIncompleteQueryIsFoundWhereTheTextIsTheWholeQuery(t *testing.T) {
	const row = `incomplete query: nothing follows "=": select * from a:B where x =`
	const q = "station:|slot:/|bql:select * from a:B where x ="
	judge(t, "A.java", "class A {\n  Object o = BOrd.make(\""+q+"\");\n}\n", "FAIL  @:2  "+row)
	judge(t, "B.java", "class B {\n  Object o = BqlQuery.make(\"select * from a:B \" + \"where x =\");\n}\n",
		"FAIL  @:2  "+row)
	judge(t, "x.js", "var o = baja.Ord.make('"+q+"').get();\n", "FAIL  @:1  "+row)
	judge(t, "v.px", "<a v=\""+q+"\"/>\n", "FAIL  @:1  "+row)
	judge(t, "g.md", "```bql\nselect * from a:B where x =\n```\n", "FAIL  @:2  "+row)
	judge(t, "h.md", "```java\nBOrd.make(\""+q+"\");\n```\n", "FAIL  @:2  "+row)
}

func TestASplitOrBuiltQueryIsNotIncomplete(t *testing.T) {
	java := []string{
		`Object o = BOrd.make("bql:select * from a:B where x = " + value);`,
		`Object o = BOrd.make(String.format("bql:select * from a:B where x = %s", value));`,
		`Object o = BOrd.make(String.format("bql:select * from a:B where x = {0}", value));`,
		`StringBuilder s = new StringBuilder("alarm:|bql:select * from openAlarms where "); s.append(w);`,
		`Object o = s.append("bql:select * from a:B where ").append(w);`,
		`String q = "bql:select slotPath from "; q += type;`,
		`Object o = BOrd.make("bql:select * from a:B where ".concat(w));`,
		`Object o = String.join(" ", "bql:select * from a:B where", w);`,
		`StringBuilder s = new StringBuilder("bql:select * from control").append(rest);`,
		`Object o = s.append("bql:select * from My").append(rest);`,
	}
	for _, line := range java {
		judge(t, "A.java", "class A {\n  "+line+"\n}\n")
	}
	judge(t, "x.js", "var a = baja.Ord.make(`bql:select * from a:B where x = ${v}`);\n"+
		"var b = ['bql:select * from a:B where', w].join(' ');\n")
	judge(t, "g.md", "Write `bql:select slotPath from` and then `select * from a:B where` the test.\n")
}

func TestProseAndSqlAreNotJudged(t *testing.T) {
	judge(t, "A.java", "class A {\n  // bql\n  String a = \"Select a point from the list\";\n"+
		"  String b = \"select one, or more from menu\";\n  String c = \"Select a driver from NiagaraNetwork\";\n"+
		"  String d = \"Select all, then remove from\";\n}\n")
	judge(t, "B.java", "import java.sql.PreparedStatement;\n// bql\nclass B {\n"+
		"  String a = \"select * from users\";\n  String b = \"select id, name from users\";\n}\n")
}

func TestALexerErrorIsTheOnlyRowOfItsQuery(t *testing.T) {
	f := newFixture(t)
	code, out, errs := f.run("--query", "select BAD from NoPrefix where")
	want := "FAIL  <arg>:1  (9): invalid.string.unterminated {x}: select BAD from NoPrefix where\n" +
		"SUMMARY  bql-lex  queries=1 ok=0 fail=1 skipped=0\n"
	if code != 1 || out != want || errs != "" {
		t.Errorf("exit %d\nout %q\nwant %q\nerr %q", code, out, want, errs)
	}
}
