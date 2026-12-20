package cisteps

import "strings"

// FreshPkgs are the gate packages that keep `go test -count=1`, each with why. Go keys its test cache on every file,
// directory and environment variable the test process opens, so a pure-Go test reruns when the tree it reads changes;
// a test that starts a subprocess (bash, git, diff, node) reads files the cache cannot see, and only a fresh run
// notices them. The list is measured: each gate package's test binary run under `strace -f -e trace=execve`
// (2026-12-14), and the rest started no process. TestGateCommandsKeepCountOneOnlyForPackagesThatRunSubprocesses
// keeps it and the commands in step and fails on a cached package that imports os/exec itself.
var FreshPkgs = map[string]string{
	"internal/buildstate":        "diffs the generated files with diff(1) (through internal/gen)",
	"internal/scaffoldmodule":    "runs the module-map.sh it scaffolds",
	"internal/vendorfloor":       "runs node over the vendored JavaScript",
	"internal/checkclientsource": "builds git repositories and runs git over them",
	"internal/cisteps":           "runs git and bash over fixture repositories",
	"internal/n4kit":             "runs shell completion subprocesses",
	"internal/livewrite":         "runs the live-write check scripts (bash, jq, grep)",
	"internal/verifylive":        "runs the fake n4call of the live-write fixtures (bash, jq, grep)",
	"internal/prepush":           "runs git and the pre-push hook",
	"internal/quickref":          "runs bash over the generated quick-reference check",
	"internal/skillinstall":      "runs bash over the skill install scripts",
}

// Command is what runs: the gate's Cmd, the `go test` of its packages, or "step:<glob>" for a ci.yml step replay.
// A Pkgs gate runs its FreshPkgs with -count=1 and the others through the test cache.
func (g Gate) Command() string {
	switch {
	case g.Step != "":
		return "step:" + g.Step
	case g.Cmd != "":
		return g.Cmd
	}
	var fresh, cached []string
	for _, p := range g.Pkgs {
		if _, ok := FreshPkgs[p]; ok {
			fresh = append(fresh, p)
		} else {
			cached = append(cached, p)
		}
	}
	goTest := func(flags string, pkgs []string) string { return "go test " + flags + "./" + strings.Join(pkgs, " ./") }
	switch {
	case len(cached) == 0:
		return "cd go && " + goTest("-count=1 ", fresh)
	case len(fresh) == 0:
		return "cd go && " + goTest("", cached)
	}
	// Both always run and the worse exit wins, as one `go test` of all of them would.
	return "cd go && rc=0; " + goTest("-count=1 ", fresh) + " || rc=$?; " + goTest("", cached) + " || rc=$?; exit $rc"
}
