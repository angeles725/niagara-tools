package lint

import (
	"bytes"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"fmt"
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/xmlsrc"
)

// fakeRule reports every raw line that contains its marker.
type fakeRule struct {
	id, marker string
	sev        Severity
}

func (r fakeRule) ID() string         { return r.id }
func (r fakeRule) Severity() Severity { return r.sev }
func (r fakeRule) Check(f *javasrc.File) ([]Finding, error) {
	var out []Finding
	for i, ln := range f.Raw {
		if strings.Contains(ln, r.marker) {
			out = append(out, Finding{Line: i + 1, Msg: "saw: " + ln})
		}
	}
	return out, nil
}

// mixedRule reports lines holding WARN (severity left unset) or FAIL (severity set by the rule) and
// cannot analyze a file that holds BROKEN.
type mixedRule struct{}

func (mixedRule) ID() string         { return "lint-m" }
func (mixedRule) Severity() Severity { return Warn }
func (mixedRule) Check(f *javasrc.File) ([]Finding, error) {
	var out []Finding
	for i, ln := range f.Raw {
		switch {
		case strings.Contains(ln, "BROKEN"):
			return out, errors.New("unbalanced braces")
		case strings.Contains(ln, "FAIL"):
			out = append(out, Finding{Severity: Fail, Line: i + 1, Msg: "saw: " + ln})
		case strings.Contains(ln, "WARN"):
			out = append(out, Finding{Line: i + 1, Msg: "saw: " + ln})
		}
	}
	return out, nil
}

// treeFake is a TreeRule: it records the paths it is given, reports a file-level finding (sub-check
// "sub") for each file holding MARK and a PASS row for the others, and fails when broken is set.
type treeFake struct {
	id            string
	seen          *[]string
	broken, empty bool
}

func (r treeFake) ID() string         { return r.id }
func (r treeFake) Severity() Severity { return Fail }
func (r treeFake) CheckTree(files []*javasrc.File) ([]Finding, error) {
	var out []Finding
	for _, f := range files {
		if r.seen != nil {
			*r.seen = append(*r.seen, f.Path)
		}
		if strings.Contains(strings.Join(f.Raw, "\n"), "MARK") {
			out = append(out, Finding{Check: "sub", Path: f.Path, Msg: "tree saw MARK"})
		} else {
			out = append(out, Finding{Check: "sub", Severity: Pass, Path: f.Path, Msg: "clean"})
		}
	}
	switch {
	case r.empty:
		return out, ErrEmptyRoot
	case r.broken:
		return out, errors.New("cannot scan " + files[0].Path + ": broken")
	}
	return out, nil
}

// manyRoots is sp taking one or more roots (Spec.ManyRoots).
func manyRoots(sp Spec) Spec {
	sp.ManyRoots = true
	return sp
}

// bothRule implements Rule and TreeRule, which registration refuses.
type bothRule struct{ fakeRule }

func (bothRule) CheckTree([]*javasrc.File) ([]Finding, error) { return nil, nil }

func treeSpec(r TreeRule) Spec {
	return Spec{Tree: r, Usage: "usage: " + r.ID() + ".sh <src-root>", Select: Selection{Names: []string{"*.java"}}}
}

func javaSpec(r Rule) Spec {
	return Spec{Rule: r, Usage: "usage: " + r.ID() + ".sh <src-root>", Select: Selection{Names: []string{"*.java"}}}
}

// tree writes files (path -> text) under a fresh temp dir and returns it.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for p, text := range files {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func stdio() (cli.Stdio, *bytes.Buffer, *bytes.Buffer) {
	var o, e bytes.Buffer
	return cli.Stdio{Out: &o, Err: &e}, &o, &e
}

func skipIfRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("running as root: chmod 000 does not block reads")
	}
}

func TestRow(t *testing.T) {
	f := Finding{Rule: "lint-x", Severity: Warn, Path: "M/src/A.java", Line: 7, Msg: "null-Context write: a.set(b, c, null);"}
	if got, want := f.Row(), "WARN  lint-x  M/src/A.java:7  null-Context write: a.set(b, c, null);"; got != want {
		t.Errorf("Row() = %q, want %q", got, want)
	}
	f.Severity = Fail
	if got := f.Row(); !strings.HasPrefix(got, "FAIL  lint-x  ") {
		t.Errorf("Fail row = %q", got)
	}
}

func TestRowColumns(t *testing.T) {
	f := Finding{Rule: "lint-t", Check: "timer-ticket", Severity: Pass, Path: "M/A.java", Msg: "timer cancelled in stopped()"}
	if got, want := f.Row(), "PASS  timer-ticket  M/A.java: timer cancelled in stopped()"; got != want {
		t.Errorf("file-level PASS row = %q, want %q", got, want)
	}
	f.Line, f.Severity = 3, Warn
	if got, want := f.Row(), "WARN  timer-ticket  M/A.java:3  timer cancelled in stopped()"; got != want {
		t.Errorf("line row with sub-check = %q, want %q", got, want)
	}
}

func TestParse(t *testing.T) {
	const name, usage = "lint-x", "usage: lint-x.sh <src-root>"
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	wrong := func(why string) string { return name + ": " + why + "\n" + usage + "\n" }
	notDir := func(path string) string { return name + ": not a directory: " + path + "\n" }
	one := Spec{Usage: usage}
	many := Spec{Usage: usage, ManyRoots: true}
	plain := Spec{Usage: usage, NoStrict: true}
	own := Spec{Usage: usage, Options: []string{"--o", "--r"}, Flags: []string{"--no-x"}, IntFlags: []IntFlag{{Name: "--max"}}}
	manual := Spec{Usage: usage, ManyRoots: true, FileOperand: "manual"}
	on := map[string]bool{"--no-x": true}
	one1 := Args{Roots: []string{dir}}
	strict := Args{Strict: true, Roots: []string{dir}}
	withValues := func(v map[string][]string) Args { return Args{Values: v, Roots: []string{dir}} }
	for _, tc := range []struct {
		spec   Spec
		args   []string
		want   Args
		errMsg string // "help" for ErrHelp
		usage  bool   // errMsg is a *UsageError
	}{
		{one, []string{dir}, one1, "", false},
		{one, []string{"--", dir}, one1, "", false},
		{one, []string{"--strict", dir}, strict, "", false},
		{one, []string{dir, "--strict", "--strict"}, strict, "", false},
		{one, nil, Args{}, usage + "\n", true},
		{one, []string{"--strict"}, Args{}, usage + "\n", true},
		{one, []string{"-h"}, Args{}, "help", false},
		{one, []string{dir, "--help", "-x"}, Args{}, "help", false},
		{one, []string{"-x", "-h"}, Args{}, wrong("unknown option: -x"), true},
		{one, []string{dir, "-x"}, Args{}, wrong("unknown option: -x"), true},
		{one, []string{"-"}, Args{}, wrong("unknown option: -"), true},
		{one, []string{dir, "missing"}, Args{}, wrong("unexpected argument: missing"), true},
		{one, []string{"", dir}, Args{}, wrong("unexpected argument: " + dir), true},
		{one, []string{""}, Args{}, notDir(""), false},
		{one, []string{file}, Args{}, notDir(file), false},
		{one, []string{"--", "--strict"}, Args{}, notDir("--strict"), false},
		{one, []string{"--", "-h"}, Args{}, notDir("-h"), false},
		{many, []string{dir, dir}, Args{Roots: []string{dir, dir}}, "", false},
		{many, []string{dir, "missing"}, Args{}, notDir("missing"), false},
		{plain, []string{dir}, one1, "", false},
		{plain, []string{dir, "--strict"}, Args{}, wrong("unknown option: --strict"), true},
		{own, []string{"--no-x", dir, "--no-x"}, Args{Flags: on, Roots: []string{dir}}, "", false},
		{own, []string{"--r", "a", "--o", "v", dir, "--r", ""}, withValues(map[string][]string{"--o": {"v"}, "--r": {"a", ""}}), "", false},
		{own, []string{"--r", "--no-x", dir}, withValues(map[string][]string{"--r": {"--no-x"}}), "", false},
		{own, []string{dir, "--max", "007"}, withValues(map[string][]string{"--max": {"007"}}), "", false},
		{own, []string{dir, "--r"}, Args{}, wrong("--r requires a value"), true},
		{own, []string{dir, "--max"}, Args{}, wrong("--max needs a non-negative integer"), true},
		{own, []string{"--max", "-1", dir}, Args{}, wrong("--max needs a non-negative integer"), true},
		{own, []string{"--max", "", dir}, Args{}, wrong("--max needs a non-negative integer"), true},
		{own, []string{"--no-x=1", dir}, Args{}, wrong("unknown option: --no-x=1"), true},
		{own, []string{"--", "--no-x", dir}, Args{}, wrong("unexpected argument: " + dir), true},
		{manual, []string{file, dir, "--strict", dir}, Args{Strict: true, File: file, Roots: []string{dir, dir}}, "", false},
		{manual, []string{file}, Args{}, usage + "\n", true},
		{manual, []string{"--", file, dir}, Args{File: file, Roots: []string{dir}}, "", false},
		{manual, []string{dir, dir}, Args{}, name + ": manual not found: " + dir + "\n", false},
		{manual, []string{dir + "/nope", dir + "/nodir"}, Args{}, name + ": manual not found: " + dir + "/nope\n", false},
		{manual, []string{file, dir, dir + "/nodir", dir + "/nodir2"}, Args{}, notDir(dir + "/nodir"), false},
	} {
		got, err := Parse(tc.spec, name, tc.args)
		msg := ""
		switch {
		case errors.Is(err, ErrHelp):
			msg = "help"
		case err != nil:
			msg = err.Error()
		}
		var ue *UsageError
		if msg != tc.errMsg || errors.As(err, &ue) != tc.usage || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("Parse(%q) = %+v, %q (usage %v); want %+v, %q (usage %v)", tc.args, got, msg, errors.As(err, &ue), tc.want, tc.errMsg, tc.usage)
		}
	}
}

func TestWalkOrderAndSelection(t *testing.T) {
	root := tree(t, map[string]string{
		"b/Z.java": "", "a/B.java": "", "a/A.java": "", "A.java": "", "a/x.txt": "",
		".git/G.java": "", "a/.hidden/H.java": "", ".dot.java": "", "build/O.java": "",
		"x-worktrees/wt/W.java": "", "a/y-worktrees/V.java": "",
	})
	if err := os.Symlink(filepath.Join(root, "a"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "A.java"), filepath.Join(root, "L.java")); err != nil {
		t.Fatal(err)
	}
	sel := Selection{Names: []string{"*.java"}, Prune: []string{"build"}}
	got, err := Walk(root, sel)
	want := []string{root + "/.dot.java", root + "/A.java", root + "/L.java", root + "/a/A.java", root + "/a/B.java",
		root + "/b/Z.java", root + "/link/A.java", root + "/link/B.java"} // links inside the root are read (#1817)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Walk = %q, %v\nwant %q", got, err, want)
	}
	// find joins a root that ends in "/" without adding another one.
	if got, _ := Walk(root+"/", sel); len(got) == 0 || got[0] != root+"/.dot.java" {
		t.Errorf("Walk(root/) first = %q", got)
	}
	if got, _ := Walk(root+"//", sel); len(got) == 0 || got[0] != root+"//.dot.java" {
		t.Errorf("Walk(root//) first = %q", got)
	}
	// A symlinked root is followed like find -H (issue #329), spelled as given.
	// Mutation: WALK-symroot -- os.Lstat instead of os.Stat on the root lists nothing under a symlinked root.
	outer := t.TempDir()
	if err := os.Symlink(root, filepath.Join(outer, "mod")); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(outer, "mod")
	want = []string{link + "/.dot.java", link + "/A.java", link + "/L.java", link + "/a/A.java", link + "/a/B.java",
		link + "/b/Z.java", link + "/link/A.java", link + "/link/B.java"} // #1817
	if got, err := Walk(link, sel); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Walk(symlink root) = %q, %v\nwant %q", got, err, want)
	}
	if got, err := Walk(filepath.Join(root, "link"), sel); err != nil || !reflect.DeepEqual(got, []string{root + "/link/A.java", root + "/link/B.java"}) {
		t.Errorf("Walk(inner symlink as root) = %q, %v", got, err)
	}
	// A dangling root symlink is an incomplete walk, never an empty clean list.
	dangling := filepath.Join(outer, "gone")
	if err := os.Symlink(filepath.Join(outer, "nothing"), dangling); err != nil {
		t.Fatal(err)
	}
	if got, err := Walk(dangling, sel); err == nil || err.Error() != "find: '"+dangling+"': No such file or directory" || len(got) != 0 {
		t.Errorf("Walk(dangling root) = %q, %v", got, err)
	}
}

// TestWalkPathSelection pins the find tests rc-scan.sh passed to scan_files: -path '*/rc/*' on the file,
// -not -name '*.min.js', and --prune-path '*/rc/ext' (a pruned directory is never entered, so an unreadable
// one is no walk error); the root itself is never pruned.
func TestWalkPathSelection(t *testing.T) {
	root := tree(t, map[string]string{
		"rc/a.js": "", "rc/a.min.js": "", "rc/ext/x.js": "", "rc/js/ext/y.js": "", "rc/sub/rc/ext/z.js": "",
		"src/b.js": "", "rcx/c.js": "", "m/rc/d.css": "", "rc/ext2/e.js": "",
	})
	if err := os.Mkdir(filepath.Join(root, "rc", "ext", "locked"), 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(root, "rc", "ext", "locked"), 0o755) })
	sel := Selection{Names: []string{"*.js", "*.css"}, Except: []string{"*.min.js"}, Paths: []string{"*/rc/*"}, PrunePaths: []string{"*/rc/ext"}}
	got, err := Walk(root, sel)
	want := []string{root + "/m/rc/d.css", root + "/rc/a.js", root + "/rc/ext2/e.js", root + "/rc/js/ext/y.js"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Walk = %q, %v\nwant %q", got, err, want)
	}
	for _, p := range append(want, root+"/rc/ext/x.js", root+"/rc/a.min.js", root+"/src/b.js") {
		if keep := sel.keeps(root, p); keep != slices.Contains(want, p) {
			t.Errorf("keeps(%q) = %v", p, keep)
		}
	}
	// The root is never pruned: under <root>/rc/ext every file is listed.
	if got, err := Walk(root+"/rc/ext", sel); err == nil || len(got) != 1 || got[0] != root+"/rc/ext/x.js" {
		t.Errorf("Walk(rc/ext root) = %q, %v; want x.js and the locked directory's error", got, err)
	}
	for _, tc := range []struct {
		pat, s string
		want   bool
	}{{"*/rc/*", "a/rc/b/c", true}, {"*/rc/*", "rc/b", false}, {"*/rc/ext", "a/rc/ext", true},
		{"*/rc/ext", "a/rc/ext/b", false}, {"a?c", "a/c", true}, {"", "", true}, {"*", "", true}} {
		if got := findPath(tc.pat, tc.s); got != tc.want {
			t.Errorf("findPath(%q, %q) = %v", tc.pat, tc.s, got)
		}
	}
}

func TestWalkFailClosed(t *testing.T) {
	skipIfRoot(t)
	root := tree(t, map[string]string{"locked/A.java": "", "ok/B.java": ""})
	locked := filepath.Join(root, "locked")
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	got, err := Walk(root, Selection{Names: []string{"*.java"}})
	if err == nil || err.Error() != "find: '"+locked+"': Permission denied" {
		t.Errorf("Walk error = %v", err)
	}
	if want := []string{root + "/ok/B.java"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Walk kept %q, want %q (the readable part is still listed)", got, want)
	}
}

func TestRunExitCodes(t *testing.T) {
	root := tree(t, map[string]string{"src/A.java": "x\nMARK one\n", "src/B.java": "clean\n", "src/C.txt": "MARK\n"})
	spec := javaSpec(fakeRule{"lint-x", "MARK", Warn})
	s, o, e := stdio()
	if code := Run([]Spec{spec}, "lint-x", Args{Roots: []string{root}}, s); code != 0 {
		t.Errorf("WARN without --strict exit %d, want 0", code)
	}
	if want := "WARN  lint-x  " + root + "/src/A.java:2  saw: MARK one\n"; o.String() != want || e.Len() != 0 {
		t.Errorf("out %q err %q, want %q", o, e, want)
	}
	s, _, _ = stdio()
	if code := Run([]Spec{spec}, "lint-x", Args{Strict: true, Roots: []string{root}}, s); code != 1 {
		t.Errorf("WARN with --strict exit %d, want 1", code)
	}
	clean := tree(t, map[string]string{"B.java": "clean\n"})
	s, o, _ = stdio()
	if code := Run([]Spec{spec}, "lint-x", Args{Strict: true, Roots: []string{clean}}, s); code != 0 || o.Len() != 0 {
		t.Errorf("clean --strict exit %d out %q, want 0 and nothing", code, o)
	}
}

func TestRunUnreadableFile(t *testing.T) {
	skipIfRoot(t)
	root := tree(t, map[string]string{"A.java": "MARK\n", "B.java": "MARK\n"})
	a := filepath.Join(root, "A.java")
	if err := os.Chmod(a, 0); err != nil {
		t.Fatal(err)
	}
	s, o, e := stdio()
	code := Run([]Spec{javaSpec(fakeRule{"lint-x", "MARK", Warn})}, "lint-x", Args{Roots: []string{root}}, s)
	if code != 3 {
		t.Errorf("exit %d, want 3", code)
	}
	if want := "lint-x: cannot scan " + a + ": awk: fatal: cannot open file `" + a + "' for reading: Permission denied\n"; e.String() != want {
		t.Errorf("err %q\nwant %q", e, want)
	}
	if !strings.Contains(o.String(), "B.java:1") {
		t.Errorf("the scan stopped at the unreadable file: out %q", o)
	}
}

// lockedTree is tree with dir made unreadable (restored at cleanup); it returns the root and dir's path.
func lockedTree(t *testing.T, files map[string]string, dir string) (string, string) {
	t.Helper()
	skipIfRoot(t)
	root := tree(t, files)
	locked := filepath.Join(root, dir)
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	return root, locked
}

// TestRunUnlistableDir: by default an incomplete walk stops the rule, as scan_files_or_exit does: the
// env line only, no rows from the files that were listed, no later root, exit 3.
func TestRunUnlistableDir(t *testing.T) {
	root, locked := lockedTree(t, map[string]string{"locked/A.java": "", "B.java": "MARK\n"}, "locked")
	later := tree(t, map[string]string{"C.java": "MARK\n"})
	s, o, e := stdio()
	code := Run([]Spec{manyRoots(javaSpec(fakeRule{"lint-x", "MARK", Warn}))}, "lint-x", Args{Roots: []string{root, later}}, s)
	if want := "lint-x: cannot list every file under " + root + ": find: '" + locked + "': Permission denied\n"; code != 3 || e.String() != want || o.Len() != 0 {
		t.Errorf("exit %d out %q err %q, want 3, no rows and %q", code, o, e, want)
	}
}

// TestRunUnlistableDirContinue: a ContinueOnWalkError rule scans the files that were listed, as
// awk_lint_run does: the env line, then the rows, then the next root, exit 3.
func TestRunUnlistableDirContinue(t *testing.T) {
	root, locked := lockedTree(t, map[string]string{"locked/A.java": "", "B.java": "MARK\n"}, "locked")
	later := tree(t, map[string]string{"C.java": "MARK\n"})
	spec := manyRoots(javaSpec(fakeRule{"lint-x", "MARK", Warn}))
	spec.ContinueOnWalkError = true
	s, o, e := stdio()
	code := Run([]Spec{spec}, "lint-x", Args{Roots: []string{root, later}}, s)
	wantOut := "WARN  lint-x  " + root + "/B.java:1  saw: MARK\nWARN  lint-x  " + later + "/C.java:1  saw: MARK\n"
	wantErr := "lint-x: cannot list every file under " + root + ": find: '" + locked + "': Permission denied\n"
	if code != 3 || o.String() != wantOut || e.String() != wantErr {
		t.Errorf("exit %d out %q err %q, want 3, %q and %q", code, o, e, wantOut, wantErr)
	}
}

// TestRunUnlistableDirMixed: in one run a stopping rule prints nothing while a continuing rule scans.
func TestRunUnlistableDirMixed(t *testing.T) {
	root, _ := lockedTree(t, map[string]string{"locked/A.java": "", "B.java": "MARK\n"}, "locked")
	cont := manyRoots(javaSpec(fakeRule{"lint-c", "MARK", Warn}))
	cont.ContinueOnWalkError = true
	s, o, _ := stdio()
	code := Run([]Spec{manyRoots(javaSpec(fakeRule{"lint-s", "MARK", Warn})), cont}, "n4lint", Args{Roots: []string{root}}, s)
	if want := "WARN  lint-c  " + root + "/B.java:1  saw: MARK\n"; code != 3 || o.String() != want {
		t.Errorf("exit %d out %q, want 3 and %q", code, o, want)
	}
}

// TestWalkErrorText pins the bytes GNU find 4.9 prints for a directory it cannot read under LC_ALL=C
// (the former awk-lint.sh): always quoted; \' and \\; C escapes for \a \b \f \n \r \t \v; 3-digit octal for any
// other control byte and every byte from 0x80. Every row was measured on real directories.
func TestWalkErrorText(t *testing.T) {
	for path, want := range map[string]string{
		"src/locked":           `'src/locked'`,
		"src/lo\nck":           `'src/lo\nck'`,
		"src/lo\tck":           `'src/lo\tck'`,
		"src/q'b\\s\x01":       `'src/q\'b\\s\001'`,
		"src/\xc3\xa9\x7f\xff": `'src/\303\251\177\377'`,
		"src/a\ab\bc\fd\re\vf": `'src/a\ab\bc\fd\re\vf'`,
		"src/sp ace\x1b~":      `'src/sp ace\033~'`,
	} {
		err := &WalkError{Path: path, Err: syscall.EACCES}
		if got, w := err.Error(), "find: "+want+": Permission denied"; got != w {
			t.Errorf("WalkError(%q) = %q, want %q", path, got, w)
		}
	}
}

func TestRunRuleOrderAndSelection(t *testing.T) {
	root := tree(t, map[string]string{"A.java": "MARK OTHER\n", "build/B.java": "MARK OTHER\n"})
	first := manyRoots(javaSpec(fakeRule{"lint-a", "MARK", Warn}))
	second := manyRoots(javaSpec(fakeRule{"lint-b", "OTHER", Fail}))
	second.Select.Prune = []string{"build"}
	s, o, _ := stdio()
	Run([]Spec{first, second}, "n4lint", Args{Roots: []string{root}}, s)
	// Each rule's rows stay contiguous, in spec order.
	want := "WARN  lint-a  " + root + "/A.java:1  saw: MARK OTHER\n" +
		"WARN  lint-a  " + root + "/build/B.java:1  saw: MARK OTHER\n" +
		"FAIL  lint-b  " + root + "/A.java:1  saw: MARK OTHER\n"
	if o.String() != want {
		t.Errorf("out\n%s\nwant\n%s", o, want)
	}
}

// TestRunExitPolicy: any FAIL row exits 1 with or without --strict, --strict also makes a WARN row exit 1,
// and an env error (here a file the rule cannot analyze) exits 3 even beside a FAIL row.
func TestRunExitPolicy(t *testing.T) {
	for _, tc := range []struct {
		name   string
		text   string
		strict bool
		want   int
	}{
		{"FAIL alone", "FAIL a\n", false, 1},
		{"WARN alone", "WARN a\n", false, 0},
		{"WARN with --strict", "WARN a\n", true, 1},
		{"env error with FAIL", "FAIL a\nBROKEN\n", false, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := tree(t, map[string]string{"A.java": tc.text})
			s, _, _ := stdio()
			if code := Run([]Spec{javaSpec(mixedRule{})}, "lint-m", Args{Strict: tc.strict, Roots: []string{root}}, s); code != tc.want {
				t.Errorf("exit %d, want %d", code, tc.want)
			}
		})
	}
}

func TestRunPerFindingSeverity(t *testing.T) {
	root := tree(t, map[string]string{"A.java": "FAIL one\nWARN two\n"})
	s, o, _ := stdio()
	if code := Run([]Spec{javaSpec(mixedRule{})}, "lint-m", Args{Roots: []string{root}}, s); code != 1 {
		t.Errorf("exit %d, want 1 (a FAIL row)", code)
	}
	want := "FAIL  lint-m  " + root + "/A.java:1  saw: FAIL one\n" +
		"WARN  lint-m  " + root + "/A.java:2  saw: WARN two\n"
	if o.String() != want {
		t.Errorf("out\n%s\nwant\n%s", o, want)
	}
}

func TestRunCheckErrorFailsClosed(t *testing.T) {
	root := tree(t, map[string]string{"A.java": "WARN a\nBROKEN\n", "B.java": "WARN b\n"})
	s, o, e := stdio()
	code := Run([]Spec{javaSpec(mixedRule{})}, "lint-m", Args{Roots: []string{root}}, s)
	if code != 3 {
		t.Errorf("exit %d, want 3", code)
	}
	a := root + "/A.java"
	if want := "lint-m: cannot scan " + a + ": lint-m: unbalanced braces\n"; e.String() != want {
		t.Errorf("err %q\nwant %q", e, want)
	}
	// The findings made before the error and the other file's rows are still printed.
	want := "WARN  lint-m  " + a + ":1  saw: WARN a\n" + "WARN  lint-m  " + root + "/B.java:1  saw: WARN b\n"
	if o.String() != want {
		t.Errorf("out\n%s\nwant\n%s", o, want)
	}
}

func TestCommand(t *testing.T) {
	root := tree(t, map[string]string{"A.java": "MARK\n"})
	noStrict := javaSpec(fakeRule{"lint-a", "MARK", Warn})
	noStrict.NoStrict = true
	main := Command(noStrict, javaSpec(fakeRule{"lint-b", "MARK", Warn}))
	run := func(args ...string) (int, string, string) {
		s, o, e := stdio()
		return main(args, s), o.String(), e.String()
	}
	if code, _, e := run(); code != 3 || !strings.HasPrefix(e, "usage: n4lint ") {
		t.Errorf("no args: %d %q", code, e)
	}
	if code, _, e := run("lint-zz", root); code != 3 || !strings.HasPrefix(e, "n4lint: unknown rule: lint-zz\nusage: n4lint ") {
		t.Errorf("unknown rule: %d %q", code, e)
	}
	if code, o, _ := run("-h"); code != 0 || !strings.Contains(o, "lint-a\n") || !strings.Contains(o, "lint-b\n") {
		t.Errorf("-h: %d %q", code, o)
	}
	// One rule: its own command line, name and usage.
	if code, _, e := run("lint-a", "--strict", root); code != 3 || e != "lint-a: unknown option: --strict\nusage: lint-a.sh <src-root>\n" {
		t.Errorf("no --strict: %d %q", code, e)
	}
	if code, _, e := run("lint-a"); code != 3 || e != "usage: lint-a.sh <src-root>\n" {
		t.Errorf("no root: %d %q", code, e)
	}
	if code, o, _ := run("lint-b", "--strict", root); code != 1 || !strings.Contains(o, "WARN  lint-b  ") {
		t.Errorf("one rule --strict: %d %q", code, o)
	}
	// Several rules or --all: the n4lint contract ([--strict] [--] <root>...).
	if code, o, e := run("--all", "-h"); code != 0 || o != usage+"\n" || e != "" {
		t.Errorf("--all -h: %d %q %q", code, o, e)
	}
	if code, o, _ := run("lint-a,lint-b", "--strict", root, root); code != 1 || strings.Count(o, "\n") != 4 {
		t.Errorf("rule list: %d %q", code, o)
	}
	if code, o, _ := run("--all", root); code != 0 || !strings.Contains(o, "lint-a") || !strings.Contains(o, "lint-b") {
		t.Errorf("--all: %d %q", code, o)
	}
	if code, _, e := run("--all", "--bogus", root); code != 3 || !strings.HasPrefix(e, "n4lint: unknown option: --bogus\n") {
		t.Errorf("--all unknown flag: %d %q", code, e)
	}
}

func TestRunTreeRuleMixedOrder(t *testing.T) {
	root := tree(t, map[string]string{"A.java": "MARK\n", "b/B.java": "MARK\n", "C.java": "clean\n", "build/D.java": "MARK\n"})
	var seen []string
	tr := treeSpec(treeFake{id: "lint-t", seen: &seen})
	tr.Select.Prune = []string{"build"}
	specs := []Spec{manyRoots(javaSpec(fakeRule{"lint-a", "MARK", Warn})), tr, manyRoots(javaSpec(fakeRule{"lint-b", "clean", Warn}))}
	s, o, e := stdio()
	code := Run(specs, "n4lint", Args{Roots: []string{root}}, s)
	want := "WARN  lint-a  " + root + "/A.java:1  saw: MARK\n" +
		"WARN  lint-a  " + root + "/b/B.java:1  saw: MARK\n" +
		"WARN  lint-a  " + root + "/build/D.java:1  saw: MARK\n" +
		"FAIL  sub  " + root + "/A.java: tree saw MARK\n" +
		"PASS  sub  " + root + "/C.java: clean\n" +
		"FAIL  sub  " + root + "/b/B.java: tree saw MARK\n" +
		"WARN  lint-b  " + root + "/C.java:1  saw: clean\n"
	if o.String() != want || e.Len() != 0 || code != 1 {
		t.Errorf("exit %d err %q out\n%s\nwant\n%s", code, e, o, want)
	}
	if w := []string{root + "/A.java", root + "/C.java", root + "/b/B.java"}; !reflect.DeepEqual(seen, w) {
		t.Errorf("tree rule saw %q, want the ordered selected files %q", seen, w)
	}
}

func TestRunPassNeverExits(t *testing.T) {
	root := tree(t, map[string]string{"C.java": "clean\n"})
	s, o, _ := stdio()
	if code := Run([]Spec{treeSpec(treeFake{id: "lint-t"})}, "lint-t", Args{Strict: true, Roots: []string{root}}, s); code != 0 {
		t.Errorf("PASS-only --strict exit %d, want 0 (out %q)", code, o)
	}
}

func TestRunTreeRuleError(t *testing.T) {
	root := tree(t, map[string]string{"A.java": "MARK\n"})
	s, o, e := stdio()
	code := Run([]Spec{treeSpec(treeFake{id: "lint-t", broken: true})}, "lint-t", Args{Roots: []string{root}}, s)
	if want := "FAIL  sub  " + root + "/A.java: tree saw MARK\n"; code != 3 || o.String() != want {
		t.Errorf("exit %d out %q, want 3 and %q", code, o, want)
	}
	if want := "lint-t: cannot scan " + root + "/A.java: broken\n"; e.String() != want {
		t.Errorf("err %q, want %q", e, want)
	}
}

func TestCommandRegistration(t *testing.T) {
	for name, sp := range map[string]Spec{
		"neither":         {Usage: "u"},
		"both fields":     {Rule: fakeRule{id: "lint-a"}, Tree: treeFake{id: "lint-a"}, Usage: "u"},
		"Rule is a tree":  {Rule: bothRule{fakeRule{id: "lint-a"}}, Usage: "u"},
		"Tree is a check": {Tree: bothRule{fakeRule{id: "lint-a"}}, Usage: "u"},
		"Root and Rule":   {Rule: fakeRule{id: "lint-a"}, Root: rootFake{}, Usage: "u"},
		"Root is a check": {Root: rootAndCheck{fakeRule{id: "lint-a"}}, Usage: "u"},
		"Rule is a root":  {Rule: rootAndCheck{fakeRule{id: "lint-a"}}, Usage: "u"},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: Command accepted the spec", name)
				}
			}()
			Command(sp)
		}()
	}
	Command(javaSpec(fakeRule{id: "lint-a"}), treeSpec(treeFake{id: "lint-t"}), rootSpec(rootFake{})) // a valid mix registers
}

func TestCommandUsageExit(t *testing.T) {
	def := treeSpec(treeFake{id: "lint-d"})
	two := treeSpec(treeFake{id: "lint-u"})
	two.UsageExit = 2
	main := Command(def, two)
	s, _, e := stdio()
	if code := main([]string{"lint-d"}, s); code != 3 || e.String() != "usage: lint-d.sh <src-root>\n" {
		t.Errorf("default usage exit %d %q, want 3", code, e)
	}
	s, _, e = stdio()
	if code := main([]string{"lint-u", "a", "b"}, s); code != 2 || e.String() != "lint-u: unexpected argument: b\nusage: lint-u.sh <src-root>\n" {
		t.Errorf("UsageExit 2: exit %d %q", code, e)
	}
	s, _, _ = stdio()
	if code := main([]string{"lint-u", "-x", "a"}, s); code != 2 {
		t.Errorf("UsageExit 2, unknown flag: exit %d, want 2", code)
	}
	s, _, _ = stdio()
	if code := main([]string{"lint-u", "missing-dir"}, s); code != 3 {
		t.Errorf("UsageExit 2, not a directory: exit %d, want 3 (an env error, not usage)", code)
	}
	s, _, _ = stdio()
	if code := main([]string{"lint-u,lint-d"}, s); code != 3 {
		t.Errorf("rule list usage: exit %d, want 3 (the n4lint contract)", code)
	}
}

func TestCommandRuleOrder(t *testing.T) {
	root := tree(t, map[string]string{"A.java": "MARK\n", "B.java": "MARK\n"})
	main := Command(javaSpec(fakeRule{"lint-a", "MARK", Warn}), treeSpec(treeFake{id: "lint-t"}))
	perFile := "WARN  lint-a  " + root + "/A.java:1  saw: MARK\n" + "WARN  lint-a  " + root + "/B.java:1  saw: MARK\n"
	treeRows := "FAIL  sub  " + root + "/A.java: tree saw MARK\n" + "FAIL  sub  " + root + "/B.java: tree saw MARK\n"
	for args, want := range map[string]string{"lint-t,lint-a": treeRows + perFile, "--all": perFile + treeRows} {
		s, o, _ := stdio()
		if code := main([]string{args, root}, s); code != 1 || o.String() != want {
			t.Errorf("%s: exit %d out\n%s\nwant\n%s", args, code, o, want)
		}
	}
}

// TestTreeRuleEmptyRoot: a TreeRule whose selected files hold nothing it checks (lint-duplicate-helper: no
// -rt/-ux/-wb src/ under the root) returns ErrEmptyRoot: the EmptyError row instead of its findings, the
// rule stops (no later root) and the exit is 3, as for a RootRule.
func TestTreeRuleEmptyRoot(t *testing.T) {
	a := tree(t, map[string]string{"A.java": "MARK\n"})
	b := tree(t, map[string]string{"B.java": "MARK\n"})
	sp := treeSpec(treeFake{id: "lint-t", empty: true})
	sp.ManyRoots = true
	sp.EmptyError = EmptyRow{Msg: "nothing to compare"}
	s, o, e := stdio()
	if code := Command(sp)([]string{"lint-t", a, b}, s); code != 3 || o.String() != "ERROR  lint-t  "+a+"  nothing to compare\n" || e.Len() != 0 {
		t.Errorf("exit %d out %q err %q, want 3 and one ERROR row", code, o, e)
	}
}

// TestModuleRootLeftOutOfAll: --all runs on source roots, so it leaves out a rule whose roots are module
// roots (Spec.ModuleRoot), as it leaves out a RootRule; by name the rule runs.
func TestModuleRootLeftOutOfAll(t *testing.T) {
	root := tree(t, map[string]string{"A.java": "MARK\n"})
	mod := treeSpec(treeFake{id: "lint-m"})
	mod.ModuleRoot = true
	main := Command(javaSpec(fakeRule{"lint-a", "MARK", Warn}), mod)
	s, o, _ := stdio()
	if code := main([]string{"--all", root}, s); code != 0 || o.String() != "WARN  lint-a  "+root+"/A.java:1  saw: MARK\n" {
		t.Errorf("--all: exit %d out\n%s\nwant the lint-a row only", code, o)
	}
	s, o, _ = stdio()
	if code := main([]string{"lint-m", root}, s); code != 1 || o.String() != "FAIL  sub  "+root+"/A.java: tree saw MARK\n" {
		t.Errorf("by name: exit %d out\n%s\nwant the lint-m row", code, o)
	}
}

// TestShortScanError: Spec.ShortScanError words an unreadable file as awk_lint_each did ("<lint>: cannot scan
// <path>: <reason>"), not as awk_lint_run's awk error; the other files are still scanned and the exit is 3.
func TestShortScanError(t *testing.T) {
	skipIfRoot(t)
	root := tree(t, map[string]string{"A.java": "MARK\n", "U.java": "x\n"})
	u := filepath.Join(root, "U.java")
	if err := os.Chmod(u, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(u, 0o644) })
	sp := javaSpec(fakeRule{"lint-s", "MARK", Fail})
	sp.ShortScanError = true
	s, o, e := stdio()
	if code := Command(sp)([]string{"lint-s", root}, s); code != 3 || o.String() != "FAIL  lint-s  "+root+"/A.java:1  saw: MARK\n" ||
		e.String() != "lint-s: cannot scan "+u+": Permission denied\n" {
		t.Errorf("exit %d out %q err %q", code, o, e)
	}
}

func TestEmptyOK(t *testing.T) {
	sp := javaSpec(fakeRule{"lint-e", "MARK", Fail})
	sp.EmptyOK = true
	empty := tree(t, map[string]string{"README": "x\n"})
	s, o, e := stdio()
	if code := Command(sp)([]string{"lint-e", empty}, s); code != 0 || o.Len() != 0 || e.Len() != 0 {
		t.Errorf("empty: exit %d out %q err %q, want 0 and nothing", code, o, e)
	}
	full := tree(t, map[string]string{"A.java": "MARK\n"})
	s, o, _ = stdio()
	if code := Command(sp)([]string{"lint-e", full}, s); code != 1 || o.String() != "FAIL  lint-e  "+full+"/A.java:1  saw: MARK\n" {
		t.Errorf("full: exit %d out %q", code, o)
	}
}

// flagRule reports its configured n once per file (Spec.IntFlags).
type flagRule struct{ n int }

func (flagRule) ID() string { return "lint-f" }

func (flagRule) Severity() Severity { return Warn }

func (r flagRule) Check(*javasrc.File) ([]Finding, error) {
	return []Finding{{Line: 1, Msg: fmt.Sprintf("n=%d", r.n)}}, nil
}

// TestCommandIntFlags: Spec.IntFlags reach Configure (the last one wins, each one not given at its Default),
// and do not exist for a rule list.
func TestCommandIntFlags(t *testing.T) {
	sp := javaSpec(flagRule{80})
	sp.IntFlags = []IntFlag{{Name: "--max", Default: 80}}
	sp.Configure = func(v map[string]int) Rule { return flagRule{v["--max"]} }
	main := Command(sp, javaSpec(fakeRule{"lint-a", "MARK", Warn}))
	root := tree(t, map[string]string{"A.java": "x\n"})
	row := func(n string) string { return "WARN  lint-f  " + root + "/A.java:1  n=" + n + "\n" }
	for _, tc := range []struct {
		name     string
		args     []string
		code     int
		out, err string
	}{
		{"default", []string{"lint-f", root}, 0, row("80"), ""},
		{"given", []string{"lint-f", "--max", "5", root}, 0, row("5"), ""},
		{"with strict", []string{"lint-f", "--max", "007", "--strict", root}, 1, row("7"), ""},
		{"last wins", []string{"lint-f", "--max", "5", "--max", "0", root}, 0, row("0"), ""},
		{"past int", []string{"lint-f", "--max", "99999999999999999999", root}, 0, row(strconv.Itoa(math.MaxInt)), ""},
		{"not a count", []string{"lint-f", "--max", "-1", root}, 3, "",
			"lint-f: --max needs a non-negative integer\nusage: lint-f.sh <src-root>\n"},
		{"after the root", []string{"lint-f", root, "--max", "5"}, 0, row("5"), ""},
		{"rule list", []string{"lint-f,lint-a", "--max", "5", root}, 3, "",
			"n4lint: unknown option: --max\n" + usage + "\n"},
	} {
		s, o, e := stdio()
		if code := main(tc.args, s); code != tc.code || o.String() != tc.out || e.String() != tc.err {
			t.Errorf("%s: exit %d out %q err %q, want %d %q %q", tc.name, code, o, e, tc.code, tc.out, tc.err)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("IntFlags without Configure: no panic")
		}
	}()
	noConf := javaSpec(flagRule{1})
	noConf.IntFlags = sp.IntFlags
	Command(noConf)
}

// configFake is a Rule that is also a Configurer: it fails Configure when the option names "bad".
type configFake struct {
	fakeRule
	seen *string
}

func (r configFake) Configure(a Args) (Configured, error) {
	*r.seen = a.Last("--map")
	if *r.seen == "bad" {
		return nil, errors.New("lint-c: --map file not found: bad\n")
	}
	return r, nil
}

// TestConfigure: a rule run alone that implements Configurer gets the parsed Args after the root check
// and before the walk; its error is printed verbatim on stderr and exits 3 with no row.
func TestConfigure(t *testing.T) {
	root := tree(t, map[string]string{"A.java": "MARK\n"})
	var seen string
	sp := Spec{Rule: configFake{fakeRule{"lint-c", "MARK", Fail}, &seen}, Options: []string{"--map"},
		Usage: "usage: lint-c.sh [--map <file>] <src>", Select: Selection{Names: []string{"*.java"}}}
	s, o, e := stdio()
	if code := Command(sp)([]string{"lint-c", "--map", "good", root}, s); code != 1 || seen != "good" || o.String() != "FAIL  lint-c  "+root+"/A.java:1  saw: MARK\n" || e.Len() != 0 {
		t.Errorf("good: exit %d seen %q out %q err %q", code, seen, o, e)
	}
	s, o, e = stdio()
	if code := Command(sp)([]string{"lint-c", "--map", "bad", root}, s); code != 3 || o.Len() != 0 || e.String() != "lint-c: --map file not found: bad\n" {
		t.Errorf("bad: exit %d out %q err %q", code, o, e)
	}
	s, _, e = stdio()
	if code := Command(sp)([]string{"lint-c", "--map", "bad", root + "/nope"}, s); code != 3 || e.String() != "lint-c: not a directory: "+root+"/nope\n" {
		t.Errorf("root first: exit %d err %q, want the root error before Configure", code, e)
	}
}

// TestCheckFirst: Spec.CheckFirst prints a finding as `<check>  <SEV>  <path>:<line>  <msg>` (lint-wb-threading's
// rows, which report-module relays as a "swap" member); the empty-root ERROR row keeps the standard shape.
func TestCheckFirst(t *testing.T) {
	root := tree(t, map[string]string{"A.java": "MARK\n"})
	sp := javaSpec(fakeRule{"lint-c", "MARK", Warn})
	sp.CheckFirst = true
	s, o, _ := stdio()
	if code := Command(sp)([]string{"lint-c", root}, s); code != 0 || o.String() != "lint-c  WARN  "+root+"/A.java:1  saw: MARK\n" {
		t.Errorf("row: exit %d out %q", code, o)
	}
	empty := tree(t, map[string]string{"README": "x\n"})
	s, o, _ = stdio()
	if code := Command(sp)([]string{"lint-c", empty}, s); code != 3 || !strings.HasPrefix(o.String(), "ERROR  lint-c  "+empty+"  ") {
		t.Errorf("empty: exit %d out %q", code, o)
	}
}

// TestConfigureValues: every value of a repeatable option reaches Configure, in order, with --strict kept.
func TestConfigureValues(t *testing.T) {
	var seen []string
	sp := Spec{Rule: valuesFake{fakeRule{"lint-r", "MARK", Warn}, &seen}, Options: []string{"--table"},
		Usage: "usage: lint-r.sh [--strict] [--table <p>]... <root>", Select: Selection{Names: []string{"*.java"}}}
	root := tree(t, map[string]string{"A.java": "MARK\n"})
	s, _, _ := stdio()
	if code := Command(sp)([]string{"lint-r", "--strict", "--table", "x", "--table", "y", root}, s); code != 1 || !reflect.DeepEqual(seen, []string{"x", "y"}) {
		t.Errorf("command: exit %d seen %q, want 1 (WARN under --strict) and [x y]", code, seen)
	}
}

type valuesFake struct {
	fakeRule
	seen *[]string
}

func (r valuesFake) Configure(a Args) (Configured, error) {
	*r.seen = a.Values["--table"]
	return r, nil
}

// xmlFake is a Rule whose Check fails with a positioned XML error, as an internal/xmlsrc consumer does.
type xmlFake struct{ fakeRule }

func (xmlFake) Check(f *javasrc.File) ([]Finding, error) {
	return nil, &xmlsrc.Error{Path: f.Path, Line: 3, Col: 1, Msg: "element <a> opened at 2:1 is never closed"}
}

// TestXMLErrorOnce: an *xmlsrc.Error from a rule names its file itself, so the runner prints it once
// ("<lint>: <path>:<line>:<col>: <msg>"), not behind "cannot scan <path>: <rule>:"; exit 3.
func TestXMLErrorOnce(t *testing.T) {
	root := tree(t, map[string]string{"A.java": "x\n"})
	s, o, e := stdio()
	if code := Command(javaSpec(xmlFake{fakeRule{"lint-x", "MARK", Fail}}))([]string{"lint-x", root}, s); code != 3 || o.Len() != 0 ||
		e.String() != "lint-x: "+root+"/A.java:3:1: element <a> opened at 2:1 is never closed\n" {
		t.Errorf("exit %d out %q err %q", code, o, e)
	}
}

// TestCommandOptionalInAll: under --all a Spec.OptionalInAll rule that selects no file of a root is clean for
// it (the other rules still report); run by name or in a rule list it keeps the empty-root ERROR row.
func TestCommandOptionalInAll(t *testing.T) {
	root := tree(t, map[string]string{"A.java": "MARK\n"})
	js := Spec{Rule: fakeRule{"lint-js", "MARK", Warn}, ManyRoots: true, Usage: "u", Select: Selection{Names: []string{"*.js"}},
		OptionalInAll: true}
	main := Command(manyRoots(javaSpec(fakeRule{"lint-a", "MARK", Warn})), js)
	java := "WARN  lint-a  " + root + "/A.java:1  saw: MARK\n"
	empty := "ERROR  lint-js  " + root + "  no *.js sources found (wrong path or empty source tree)\n"
	for _, tc := range []struct {
		args []string
		code int
		out  string
	}{
		{[]string{"--all", root}, 0, java},
		{[]string{"lint-js", root}, 3, empty},
		{[]string{"lint-a,lint-js", root}, 3, java + empty},
	} {
		s, o, e := stdio()
		if code := main(tc.args, s); code != tc.code || o.String() != tc.out || e.Len() != 0 {
			t.Errorf("%q: exit %d out %q err %q, want %d and %q", tc.args, code, o, e, tc.code, tc.out)
		}
	}
}

// joinedFake is a TreeRule that reports how many files it got per call and one SUMMARY row with no path.
type joinedFake struct{ calls *[]int }

func (joinedFake) ID() string         { return "lint-j" }
func (joinedFake) Severity() Severity { return Warn }
func (r joinedFake) CheckTree(files []*javasrc.File) ([]Finding, error) {
	*r.calls = append(*r.calls, len(files))
	return []Finding{{Path: files[0].Path, Line: 1, Msg: "first"}, {Severity: Summary, Msg: fmt.Sprintf("files=%d", len(files))}}, nil
}

// TestJoinedTreeRule: a Spec.Joined TreeRule gets the files of every root in one call after the last root;
// a Summary row prints SUMMARY with no path column and never counts for the exit code, --strict included.
func TestJoinedTreeRule(t *testing.T) {
	a := tree(t, map[string]string{"A.java": "x\n"})
	b := tree(t, map[string]string{"B.java": "x\n", "C.java": "x\n"})
	var calls []int
	sp := treeSpec(joinedFake{&calls})
	sp.Joined = true
	s, o, _ := stdio()
	if code := Run([]Spec{sp}, "lint-j", Args{Roots: []string{a, b}}, s); code != 0 || !reflect.DeepEqual(calls, []int{3}) ||
		o.String() != "WARN  lint-j  "+a+"/A.java:1  first\nSUMMARY  lint-j  files=3\n" {
		t.Errorf("exit %d calls %v out %q", code, calls, o)
	}
	s, _, _ = stdio()
	if code := Run([]Spec{sp}, "lint-j", Args{Strict: true, Roots: []string{a}}, s); code != 1 {
		t.Errorf("--strict with a WARN row: exit %d, want 1", code)
	}
	f := Finding{Rule: "lint-j", Severity: Summary, Msg: "files=0"}
	if got := f.Row(); got != "SUMMARY  lint-j  files=0" {
		t.Errorf("Summary row %q", got)
	}
}

// TestFileOperandRunsOnlyAlone: a rule with a file operand is left out of --all and refused in a rule list.
func TestFileOperandRunsOnlyAlone(t *testing.T) {
	root := tree(t, map[string]string{"A.java": "MARK\n"})
	var calls []int
	ff := treeSpec(joinedFake{&calls})
	ff.ManyRoots, ff.FileOperand, ff.Joined = true, "manual", true
	main := Command(manyRoots(javaSpec(fakeRule{"lint-a", "MARK", Warn})), ff)
	s, o, _ := stdio()
	if code := main([]string{"--all", root}, s); code != 0 || o.String() != "WARN  lint-a  "+root+"/A.java:1  saw: MARK\n" {
		t.Errorf("--all: exit %d out %q, want the lint-a row only", code, o)
	}
	s, o, e := stdio()
	if code := main([]string{"lint-a,lint-j", root}, s); code != 3 || o.Len() != 0 ||
		e.String() != "n4lint: lint-j runs only alone (it takes a manual operand)\n"+usage+"\n" {
		t.Errorf("rule list: exit %d out %q err %q", code, o, e)
	}
	s, o, _ = stdio()
	if code := main([]string{"lint-j", root + "/A.java", root}, s); code != 0 || o.String() != "WARN  lint-j  "+root+"/A.java:1  first\nSUMMARY  lint-j  files=1\n" {
		t.Errorf("alone: exit %d out %q", code, o)
	}
}

// TestJoinedEmptyRoot: a Spec.Joined TreeRule that finds nothing to check over every root (ErrEmptyRoot)
// prints its EmptyError row for each root, as the per-root path prints it for one, and exits 3; its
// findings and the error text never print.
func TestJoinedEmptyRoot(t *testing.T) {
	a := tree(t, map[string]string{"A.java": "x\n"})
	b := tree(t, map[string]string{"B.java": "x\n"})
	sp := treeSpec(treeFake{id: "lint-t", empty: true})
	sp.Joined, sp.EmptyError = true, EmptyRow{Msg: "nothing joined"}
	s, o, e := stdio()
	code := Run([]Spec{sp}, "lint-t", Args{Roots: []string{a, b}}, s)
	want := "ERROR  lint-t  " + a + "  nothing joined\nERROR  lint-t  " + b + "  nothing joined\n"
	if code != 3 || o.String() != want || e.Len() != 0 {
		t.Errorf("exit %d out %q err %q, want 3 and %q", code, o, e, want)
	}
}
