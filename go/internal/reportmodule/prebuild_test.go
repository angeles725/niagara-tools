package reportmodule

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// prebuildScript makes go/bin/<tool> current for every tool argument, run in a repository root. go_tool_bin builds a
// missing tool with its own `go build`, one at a time (57 member tools). So the tools the shared cache entry
// (go_tool_cache_root/<srchash>/) lacks are first built by ONE `go build -o <dir>/` (same flags and bytes as
// _go_tool_build) into a private directory of that entry, then each is published with `ln -T`: a hard link on the
// same filesystem, atomic and never replacing an existing name (link(2) fails on any entry, a dangling symlink or a
// symlink to a directory included), so a concurrent publisher always wins. Nothing is published if the sources
// hash differently after the build. A link that fails or is unsupported is skipped: the unchanged go_tool_bin loop
// that follows links go/bin/<tool> and its stamp itself and builds whatever the batch did not publish. A failed
// batch build fails with go's output and publishes nothing. The cleanup removes only the private directory.
const prebuildScript = `. go/go-tool.sh || exit 1
gd="$PWD/go" hash="" croot="" dir=""
miss=()
trap 'case "$dir" in "$croot/$hash/.prebuild."?*) rm -rf -- "$dir" ;; esac' EXIT
if hash="$(go_tool_srchash "$gd")" && [ -n "$hash" ] && croot="$(go_tool_cache_root)" && [ -n "$croot" ] &&
   command -v go >/dev/null 2>&1 && mkdir -p "$croot/$hash" 2>/dev/null; then
  for t in "$@"; do [ -x "$croot/$hash/$t" ] || miss+=("$t"); done
fi
if [ "${#miss[@]}" -gt 0 ] && dir="$(mktemp -d "$croot/$hash/.prebuild.XXXXXX")"; then
  (cd "$gd" && go build -buildvcs=false -o "$dir/" "${miss[@]/#/./cmd/}") || exit 1
  if [ "$(go_tool_srchash "$gd")" = "$hash" ]; then
    for t in "${miss[@]}"; do ln -T -- "$dir/$t" "$croot/$hash/$t" 2>/dev/null || :; done
  fi
fi
for t in "$@"; do go_tool_bin "$gd" "$t" >/dev/null || exit 1; done
`

// prebuildTools runs prebuildScript in repo for tools with env (nil: the host env) and returns its combined output.
func prebuildTools(repo string, env, tools []string) ([]byte, error) {
	cmd := exec.Command("bash", append([]string{"-c", prebuildScript, "prebuild"}, tools...)...)
	cmd.Dir, cmd.Env = repo, env
	return cmd.CombinedOutput()
}

// shq quotes s for a POSIX shell.
func shq(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func shell(dir string, env []string, body string) ([]byte, error) {
	cmd := exec.Command("bash", "-c", body)
	cmd.Dir, cmd.Env = dir, env
	return cmd.CombinedOutput()
}

// pfx is a Go module (root/go with cmd/<tool> per name, "broken" not compiling, and the repository's go-tool.sh)
// with its own cache root and a PATH whose `go` logs each call and, after a build, runs hook once if it exists.
type pfx struct{ root, log, hook string }

func prebuildFixture(t *testing.T, tools ...string) (pfx, []string) {
	t.Helper()
	if testing.Short() {
		t.Skip("runs go build")
	}
	real, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go on PATH")
	}
	gocache, err := exec.Command(real, "env", "GOCACHE").Output()
	must(t, err)
	repo, err := filepath.Abs("../../..")
	must(t, err)
	dir := filepath.Join(t.TempDir(), "a dir's")
	f := pfx{filepath.Join(dir, "repo"), filepath.Join(dir, "go.log"), filepath.Join(dir, "hook")}
	gd, wrap := filepath.Join(f.root, "go"), filepath.Join(dir, "path")
	must(t, os.MkdirAll(wrap, 0o755))
	must(t, os.MkdirAll(gd, 0o755))
	must(t, os.Symlink(filepath.Join(repo, "go", "go-tool.sh"), filepath.Join(gd, "go-tool.sh")))
	must(t, os.WriteFile(filepath.Join(gd, "go.mod"), []byte("module example.com/fx\n\ngo 1.21\n"), 0o644))
	for _, n := range tools {
		body := "package main\n\nfunc main() { println(\"" + n + "\") }\n"
		if n == "broken" {
			body = "package main\n\nfunc main() { undefined() }\n"
		}
		must(t, os.MkdirAll(filepath.Join(gd, "cmd", n), 0o755))
		must(t, os.WriteFile(filepath.Join(gd, "cmd", n, "main.go"), []byte(body), 0o644))
	}
	done := shq(f.hook + ".done")
	script(t, wrap, "go", "#!/bin/sh\nprintf '%s\\n' \"$*\" >> "+shq(f.log)+"\n"+shq(real)+" \"$@\" || exit\n"+
		"[ \"$1\" != build ] || [ ! -x "+shq(f.hook)+" ] || [ -e "+done+" ] || { : > "+done+"; "+shq(f.hook)+"; }\n", 0o755)
	return f, append(os.Environ(), "XDG_CACHE_HOME="+filepath.Join(dir, "cache"), "GOCACHE="+strings.TrimSpace(string(gocache)),
		"PATH="+wrap+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// builds is every `go build` the fixture's go ran since the log was last removed.
func (f pfx) builds(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(f.log)
	if os.IsNotExist(err) {
		return nil
	}
	must(t, err)
	var out []string
	for _, ln := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if strings.HasPrefix(ln, "build ") {
			out = append(out, ln)
		}
	}
	return out
}

// entry is the cache entry directory of the fixture's sources now.
func (f pfx) entry(t *testing.T, env []string) string {
	t.Helper()
	out, err := shell(f.root, env, `. go/go-tool.sh && printf '%s/%s' "$(go_tool_cache_root)" "$(go_tool_srchash "$PWD/go")"`)
	if err != nil {
		t.Fatalf("hashing the fixture: %v\n%s", err, out)
	}
	return string(out)
}

// published fails unless go/bin/<n> links to entry/<n>, its stamp names that entry and no private dir is left.
func (f pfx) published(t *testing.T, entry string, names ...string) {
	t.Helper()
	for _, n := range names {
		if link, err := os.Readlink(filepath.Join(f.root, "go", "bin", n)); err != nil || link != filepath.Join(entry, n) {
			t.Errorf("go/bin/%s links to %q (%v), want %s", n, link, err, filepath.Join(entry, n))
		}
		stamp, err := os.ReadFile(filepath.Join(f.root, "go", "bin", "."+n+".srchash"))
		if err != nil || strings.TrimSpace(string(stamp)) != filepath.Base(entry) {
			t.Errorf("stamp of %s is %q (%v), want %s", n, stamp, err, filepath.Base(entry))
		}
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(entry), "*", ".prebuild.*")); len(left) != 0 {
		t.Errorf("private build dirs left: %q", left)
	}
}

func (f pfx) prebuild(t *testing.T, env []string, tools ...string) {
	t.Helper()
	if out, err := prebuildTools(f.root, env, tools); err != nil {
		t.Fatalf("prebuild: %v\n%s", err, out)
	}
}

// TestPrebuildBuildsEveryMissingToolInOneGoBuild: a cold cache gets every tool from ONE `go build`, published as
// go_tool_bin would and byte-identical to the binary _go_tool_build makes alone; a warm run builds nothing.
func TestPrebuildBuildsEveryMissingToolInOneGoBuild(t *testing.T) {
	f, env := prebuildFixture(t, "alpha", "beta")
	entry := f.entry(t, env)
	f.prebuild(t, env, "alpha", "beta")
	if got := f.builds(t); len(got) != 1 || !strings.Contains(got[0], "./cmd/alpha ./cmd/beta") {
		t.Fatalf("want one go build of both tools, got %q", got)
	}
	f.published(t, entry, "alpha", "beta")
	solo := filepath.Join(t.TempDir(), "alpha")
	if out, err := shell(f.root, env, `. go/go-tool.sh && _go_tool_build "$PWD/go" alpha `+shq(solo)); err != nil {
		t.Fatalf("serial build: %v\n%s", err, out)
	}
	a, err := os.ReadFile(filepath.Join(entry, "alpha"))
	must(t, err)
	b, err := os.ReadFile(solo)
	must(t, err)
	if string(a) != string(b) {
		t.Errorf("the batch binary differs from the one _go_tool_build makes alone")
	}
	must(t, os.Remove(f.log))
	f.prebuild(t, env, "alpha", "beta")
	if got := f.builds(t); len(got) != 0 {
		t.Errorf("a warm run built %q", got)
	}
}

// TestPrebuildNeverReplacesAnEntry: an entry already in the cache is not rebuilt, and one a concurrent publisher
// writes while the batch builds (the hook) is kept, not overwritten; go/bin links to the winner's entry.
func TestPrebuildNeverReplacesAnEntry(t *testing.T) {
	f, env := prebuildFixture(t, "alpha", "beta", "gamma")
	entry := f.entry(t, env)
	if out, err := shell(f.root, env, `. go/go-tool.sh && go_tool_bin "$PWD/go" alpha`); err != nil {
		t.Fatalf("seeding alpha: %v\n%s", err, out)
	}
	before, err := os.Stat(filepath.Join(entry, "alpha"))
	must(t, err)
	script(t, filepath.Dir(f.hook), filepath.Base(f.hook), "#!/bin/sh\nprintf winner > "+shq(filepath.Join(entry, "beta"))+
		" && chmod +x "+shq(filepath.Join(entry, "beta"))+"\n", 0o755)
	must(t, os.Remove(f.log))
	f.prebuild(t, env, "alpha", "beta", "gamma")
	if got := f.builds(t); len(got) != 1 || strings.Contains(got[0], "alpha") || !strings.Contains(got[0], "./cmd/beta ./cmd/gamma") {
		t.Errorf("want one go build of beta and gamma, got %q", got)
	}
	if after, err := os.Stat(filepath.Join(entry, "alpha")); err != nil || !os.SameFile(before, after) {
		t.Errorf("the existing alpha entry was replaced (%v)", err)
	}
	if b, err := os.ReadFile(filepath.Join(entry, "beta")); err != nil || string(b) != "winner" {
		t.Errorf("the concurrent beta entry was overwritten: %.20q (%v)", b, err)
	}
	f.published(t, entry, "alpha", "beta", "gamma")
}

// TestPrebuildPublishesNothingForSourcesEditedDuringTheBuild: a source edited while the batch builds (the hook)
// leaves the old hash's entry empty; go_tool_bin then builds and links the new sources.
func TestPrebuildPublishesNothingForSourcesEditedDuringTheBuild(t *testing.T) {
	f, env := prebuildFixture(t, "alpha", "beta")
	old := f.entry(t, env)
	src := filepath.Join(f.root, "go", "cmd", "alpha", "main.go")
	script(t, filepath.Dir(f.hook), filepath.Base(f.hook), "#!/bin/sh\necho '// edited' >> "+shq(src)+"\n", 0o755)
	f.prebuild(t, env, "alpha", "beta")
	for _, n := range []string{"alpha", "beta"} {
		if _, err := os.Lstat(filepath.Join(old, n)); err == nil {
			t.Errorf("a binary of the pre-edit sources was published as %s", filepath.Join(old, n))
		}
	}
	f.published(t, f.entry(t, env), "alpha", "beta")
}

// TestPrebuildFailsWithTheBuildOutputAndPublishesNothing: a tool that does not compile fails the prebuild with go's
// message, and no tool of that batch reaches the cache or go/bin.
func TestPrebuildFailsWithTheBuildOutputAndPublishesNothing(t *testing.T) {
	f, env := prebuildFixture(t, "alpha", "broken")
	entry := f.entry(t, env)
	out, err := prebuildTools(f.root, env, []string{"alpha", "broken"})
	if err == nil || !strings.Contains(string(out), "undefined") {
		t.Fatalf("want a failure with go's message, got %v\n%s", err, out)
	}
	left, _ := filepath.Glob(filepath.Join(entry, "*"))
	private, _ := filepath.Glob(filepath.Join(entry, ".prebuild.*"))
	if left = append(left, private...); len(left) != 0 {
		t.Errorf("a failed batch left %q", left)
	}
	if _, err := os.Lstat(filepath.Join(f.root, "go", "bin", "alpha")); err == nil {
		t.Errorf("go/bin/alpha was published by a failed batch")
	}
}
