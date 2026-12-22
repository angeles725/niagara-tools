package puretest

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// These tests write fake javac and java scripts and run them, so none may use t.Parallel (a script
// still open for writing in another goroutine's fork cannot be executed: ETXTBSY).

const testClass = "com.example.demo.AdderTest"

// fixture is a module part (<dir>/rt) with one test, a home whose gradle cache holds both jars, and a
// PATH of fake tools that record how they were called.
type fixture struct {
	t        *testing.T
	dir      string // canonical
	rt       string
	junit    string
	hamcrest string
	out, err string
	kitJava  string // the value of RUN_PURE_TEST_KIT_JAVA the run sees ("" = unset)
	userHome string // the value of GRADLE_USER_HOME the run sees ("" = unset)
	noTmpdir bool   // the run sees no TMPDIR in its environment (the process's own is still set, so nothing leaves the fixture)
	banner   string // what the fake javac prints for -version, without being logged ("" is a JDK 8's)
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{t: t, dir: dir, rt: dir + "/rt", banner: "javac 1.8.0_402",
		junit:    dir + "/home/.gradle/caches/a/junit-4.13.2.jar",
		hamcrest: dir + "/home/.gradle/wrapper/b/hamcrest-core-1.3.jar"}
	f.write("rt/src/com/example/demo/Adder.java", "")
	f.write("rt/srcTest/test/com/example/demo/AdderTest.java", "package com.example.demo;\n")
	f.write("home/.gradle/caches/a/junit-4.13.2.jar", "")
	f.write("home/.gradle/wrapper/b/hamcrest-core-1.3.jar", "")
	f.write("tmp/.keep", "")
	f.tool("javac", 0)
	f.tool("java", 0)
	t.Setenv("PATH", dir+"/bin")
	t.Setenv("TMPDIR", dir+"/tmp")
	return f
}

func (f *fixture) write(rel, content string) {
	f.t.Helper()
	p := filepath.Join(f.dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o755); err != nil {
		f.t.Fatal(err)
	}
}

// tool installs a fake <name> on PATH: it prints a line on stdout and one on stderr, appends its working
// directory and arguments to <dir>/<name>.log, leaves a file in the directory after -d, and exits code.
func (f *fixture) tool(name string, code int) {
	version := ""
	if name == "javac" { // a javac asked its version answers it and logs only in javac-probe.log: javac.log is the compile calls
		version = `if [ "$1" = -version ]; then echo -version >> '` + f.dir + `/javac-probe.log'; echo "` + strings.TrimSpace(f.banner+" ") + `" ` + f.bannerStream() + `; exit 0; fi` + "\n"
	}
	f.write("bin/"+name, `#!/bin/sh
`+version+`echo "`+name+` stdout"; echo "`+name+` stderr" >&2
{ printf '%s' "$(/bin/pwd -P)"; for a; do printf ' <%s>' "$a"; done; echo; } >> '`+f.dir+`/`+name+`.log'
while [ $# -gt 1 ]; do [ "$1" = -d ] && : > "$2/Compiled.class"; shift; done
exit `+string(rune('0'+code))+"\n")
}

// bannerStream is the redirection the fake javac prints its banner with: JDK 8 writes it to stderr, 9 and later to stdout.
func (f *fixture) bannerStream() string {
	if strings.HasPrefix(f.banner, "javac 1.") || f.banner == "" {
		return ">&2"
	}
	return ""
}

// jdk makes the fake javac report banner (for example "javac 21.0.12") for -version.
func (f *fixture) jdk(banner string) {
	f.t.Helper()
	f.banner = banner
	f.tool("javac", 0)
}

// call is what the fake tool logged ("" when it never ran).
func (f *fixture) call(name string) string {
	b, _ := os.ReadFile(f.dir + "/" + name + ".log")
	return string(b)
}

// run runs the tool and returns its exit code; f.out and f.err hold what it and its children printed.
func (f *fixture) run(args ...string) int {
	var out, errb bytes.Buffer
	code := Main(args, cli.Stdio{Out: &out, Err: &errb, Getenv: func(k string) string {
		if k == "HOME" {
			return f.dir + "/home"
		}
		if k == kitJavaEnv {
			return f.kitJava
		}
		if k == "GRADLE_USER_HOME" {
			return f.userHome
		}
		if k == "TMPDIR" && !f.noTmpdir {
			return os.Getenv("TMPDIR") // the process's own, as the real run sees it
		}
		return ""
	}})
	f.out, f.err = out.String(), errb.String()
	return code
}

// stops runs the tool on the fixture's test and expects it to end before javac with code and one message.
func (f *fixture) stops(name string, code int, message string, args ...string) {
	f.t.Helper()
	if got := f.run(args...); got != code || f.out != "" || f.err != "run-pure-test: "+message+"\n" {
		f.t.Errorf("%s: exit %d stdout %q stderr %q, want %d and %q", name, got, f.out, f.err, code, message)
	}
	if calls := f.call("javac") + f.call("java"); calls != "" {
		f.t.Errorf("%s: a tool ran: %s", name, calls)
	}
}

// tempDir is the directory javac was given after -d.
func (f *fixture) tempDir() string {
	_, after, _ := strings.Cut(f.call("javac"), "<-d> <")
	dir, _, _ := strings.Cut(after, ">")
	return dir
}
