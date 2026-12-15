package cisteps

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// segments splits a gate's `go test` command into its invocations: "-count=1" ones (fresh) and cached ones.
func segments(cmd string) (fresh, cached []string) {
	for _, part := range strings.Split(strings.TrimPrefix(cmd, "cd go && "), "go test ")[1:] {
		pkgs := strings.Fields(strings.NewReplacer("-count=1", "", "|| rc=$?;", "", "exit $rc", "", "rc=0;", "").Replace(part))
		if strings.Contains(part, "-count=1") {
			fresh = append(fresh, pkgs...)
		} else {
			cached = append(cached, pkgs...)
		}
	}
	return fresh, cached
}

// A package that runs a subprocess reads files the Go test cache cannot see, so it keeps -count=1; a pure-Go one
// uses the cache, which Go keys on every file, directory and environment variable the test opens.
func TestGateCommandsKeepCountOneOnlyForPackagesThatRunSubprocesses(t *testing.T) {
	for _, g := range Gates {
		if len(g.Pkgs) == 0 {
			continue
		}
		fresh, cached := segments(g.Command())
		if len(fresh)+len(cached) != len(g.Pkgs) {
			t.Errorf("%s: %q lists %d packages, the gate has %d", g.Name, g.Command(), len(fresh)+len(cached), len(g.Pkgs))
		}
		for _, p := range fresh {
			if _, ok := FreshPkgs[strings.TrimPrefix(p, "./")]; !ok {
				t.Errorf("%s: %s runs with -count=1 but is not in FreshPkgs", g.Name, p)
			}
		}
		for _, p := range cached {
			if why, ok := FreshPkgs[strings.TrimPrefix(p, "./")]; ok {
				t.Errorf("%s: %s uses the test cache but is fresh: %s", g.Name, p, why)
			}
		}
	}
	for _, want := range []string{"internal/cisteps", "internal/skillinstall"} {
		if _, ok := FreshPkgs[want]; !ok {
			t.Errorf("%s execs bash in its tests and must keep -count=1", want)
		}
	}
	if got, want := (Gate{Pkgs: []string{"internal/filesize"}}).Command(), "cd go && go test ./internal/filesize"; got != want {
		t.Errorf("a pure-Go gate: %q, want %q", got, want)
	}
	if got, want := (Gate{Pkgs: []string{"internal/cisteps"}}).Command(), "cd go && go test -count=1 ./internal/cisteps"; got != want {
		t.Errorf("a fresh gate: %q, want %q", got, want)
	}
	mixed := (Gate{Pkgs: []string{"internal/cisteps", "internal/filesize"}}).Command()
	if want := "cd go && rc=0; go test -count=1 ./internal/cisteps || rc=$?; go test ./internal/filesize || rc=$?; exit $rc"; mixed != want {
		t.Errorf("a mixed gate: %q, want %q", mixed, want)
	}
}

// FreshPkgs only names gate packages, and a gate package that is not in it imports os/exec nowhere in its own sources
// (a subprocess started through another package is what FreshPkgs' reasons record, measured with strace).
func TestFreshPkgsNameGatePackagesAndCachedOnesImportNoExec(t *testing.T) {
	inGate := map[string]bool{}
	for _, g := range Gates {
		for _, p := range g.Pkgs {
			inGate[p] = true
			if _, fresh := FreshPkgs[p]; fresh {
				continue
			}
			files, _ := filepath.Glob(filepath.Join(goRoot, p, "*.go"))
			for _, f := range files {
				af, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
				if err != nil {
					t.Fatal(err)
				}
				for _, im := range af.Imports {
					if im.Path.Value == `"os/exec"` {
						t.Errorf("%s imports os/exec but %s is not in FreshPkgs", f, p)
					}
				}
			}
		}
	}
	for p := range FreshPkgs {
		if !inGate[p] {
			t.Errorf("FreshPkgs names %s, which no gate runs", p)
		}
		if _, err := os.Stat(filepath.Join(goRoot, p)); err != nil {
			t.Error(err)
		}
	}
}
