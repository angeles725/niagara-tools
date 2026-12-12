package buildmodule

import (
	"strings"
	"testing"
)

// javacArgs reads an @argfile the way javac does: white space separates arguments, a double-quoted argument keeps its
// white space and a backslash escapes the next character inside it, and # outside quotes starts a comment.
func javacArgs(text string) []string {
	var args []string
	var cur strings.Builder
	has, quoted, comment := false, false, false
	flush := func() {
		if has {
			args = append(args, cur.String())
		}
		cur.Reset()
		has = false
	}
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case comment:
			comment = c != '\n'
		case quoted && c == '\\' && i+1 < len(text):
			i++
			cur.WriteByte(text[i])
		case c == '"':
			quoted, has = !quoted, true
		case quoted:
			cur.WriteByte(c)
		case c == '#':
			flush()
			comment = true
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			flush()
		default:
			cur.WriteByte(c)
			has = true
		}
	}
	flush()
	return args
}

// A source, home or class directory whose path holds a space (or a #) is one argument of javac: the sources reach it
// through an argfile in which an unquoted path would split at the space, and the class path and -d are argv entries.
func TestCompileOnlyPathsWithSpacesAndHashes(t *testing.T) {
	f := newFixture(t)
	f.javac("")
	f.home = f.dir + "/nia home"
	f.write(f.home+"/modules/baja.jar", "x")
	f.env["TMPDIR"] = f.dir + "/tmp dir"
	f.mkdir(f.dir + "/tmp dir")
	f.write(f.root+"/Foo/Foo-ux/src/com/my pkg/BUx.java", "")
	f.write(f.root+"/Foo/Foo-ux/src/com/c#d/BHash.java", "")
	f.write(f.root+"/Foo/Foo-ux/src/com/q\"e/BQuote.java", "")
	code := f.run("--compile-only", f.root, "Foo", f.home)
	f.wants("paths with spaces", code, ExitOK, "==> compile-only: 4 source file(s) compile")
	want := []string{
		f.root + "/Foo/Foo-rt/src/com/x/BFoo.java",
		f.root + "/Foo/Foo-ux/src/com/c#d/BHash.java",
		f.root + "/Foo/Foo-ux/src/com/my pkg/BUx.java",
		f.root + "/Foo/Foo-ux/src/com/q\"e/BQuote.java",
	}
	got := javacArgs(f.read(f.dir + "/javac.sources"))
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("javac reads the sources as\n%q\nwant\n%q", got, want)
	}
	call := f.call("javac")
	for _, w := range []string{"<-cp> <" + f.home + "/modules/*:" + f.home + "/bin/ext/*>", "<-d> <" + f.dir + "/tmp dir/"} {
		if !strings.Contains(call, w) {
			t.Errorf("javac call %q lacks %q", call, w)
		}
	}
}

// A path without a space, quote, backslash or # is written to the argfile as it is.
func TestCompileOnlyPlainPathsStayUnquoted(t *testing.T) {
	if got := argFile([]string{"/a/b.java", "/c d/e.java"}); got != "/a/b.java\n\"/c d/e.java\"\n" {
		t.Errorf("argFile = %q", got)
	}
}
