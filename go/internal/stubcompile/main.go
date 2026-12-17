// Package stubcompile is the gate that compiles the kit's template and fixture Java sources, and the java snippets
// of build-n4-module-kit/types/*.md, against the signature-only stubs stub-gen writes from a Niagara install. An
// invented or misspelled Baja API fails here, where CI has no install to compile against.
package stubcompile

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// Exit codes of stub-compile.
const (
	ExitOK      = 0 // every unit compiles, or is in the baseline
	ExitFailed  = 1 // a failure beyond the baseline
	ExitUsage   = 2 // a flag is wrong
	ExitNoStubs = 3 // stubs (or the JUnit jar) not available: nothing was checked, which is never a pass
	ExitNoJavac = 4 // no javac to compile with
)

const kitDir = "build-n4-module-kit"

// Main implements `stub-compile [--root <repo>] [--stubs <dir>|--version <v>] [--baseline <file>]
// [--update-baseline] [--javac <path>]`.
func Main(args []string, s cli.Stdio) int {
	fs := flag.NewFlagSet("stub-compile", flag.ContinueOnError)
	fs.SetOutput(s.Err)
	root := fs.String("root", ".", "the repository root (holds "+kitDir+")")
	stubs := fs.String("stubs", "", "the stubs directory (default <cache>/niagara-tools/stubs/<newest version>)")
	version := fs.String("version", s.Env("KIT_STUB_VERSION"), "the stubs version under the cache directory")
	baseline := fs.String("baseline", "", "baseline file (default <root>/"+kitDir+"/stub-compile-baseline.txt)")
	update := fs.Bool("update-baseline", false, "rewrite the baseline to the failures of this run")
	javac := fs.String("javac", "javac", "the javac to compile with")
	if fs.Parse(args) != nil || fs.NArg() != 0 {
		return ExitUsage
	}
	dir, ok := FindStubs(*stubs, StubsRoot(s), *version)
	if !ok {
		fmt.Fprintf(s.Err, "stub-compile: stubs not available, run stub-gen (looked in %q; see %s/build-verify.md)\n",
			dir, kitDir)
		return ExitNoStubs
	}
	cp, missing := Classpath(dir, s.Env)
	if missing != "" {
		fmt.Fprintf(s.Err, "stub-compile: stubs not available: %s not found\n", missing)
		return ExitNoStubs
	}
	if _, err := exec.LookPath(*javac); err != nil {
		fmt.Fprintf(s.Err, "stub-compile: no javac: %v\n", err)
		return ExitNoJavac
	}
	flags, err := ReleaseFlags(*javac)
	if err != nil {
		fmt.Fprintf(s.Err, "stub-compile: %v\n", err)
		return ExitNoJavac
	}
	// Each group starts a short-lived JVM. Avoid optimizing long-running code
	// and sizing GC workers for the entire host. Probe once: older JVMs or
	// a user-selected collector may reject these options. Never retry a compile.
	vm := []string{"-J-XX:TieredStopAtLevel=1", "-J-XX:+UseSerialGC", "-J-XX:ActiveProcessorCount=2"}
	if out, err := exec.Command(*javac, append(vm, "-version")...).CombinedOutput(); err == nil && versionRE.Match(out) {
		flags = append(vm, flags...)
	}
	abs, _ := filepath.Abs(*root)
	if *baseline == "" {
		*baseline = filepath.Join(abs, kitDir, "stub-compile-baseline.txt")
	}
	work, err := os.MkdirTemp("", "stub-compile")
	if err != nil {
		fmt.Fprintf(s.Err, "stub-compile: %v\n", err)
		return ExitFailed
	}
	defer os.RemoveAll(work)
	r := &Runner{Javac: *javac, Flags: flags, Src: filepath.Join(dir, "src"), CP: cp, Work: work}
	return check(abs, dir, *baseline, *update, r, s)
}
