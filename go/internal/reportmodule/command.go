// Package reportmodule is report-module, the aggregated conformance report of a Niagara N4 module
// (toolbelt/report-module.sh header: members, rows, summary, exits). It runs every toolbelt member that applies
// to each profile artifact under the module root, then the once-per-module members and triage-console, through
// their toolbelt wrappers, and relays their rows prefixed by the artifact name.
package reportmodule

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/fsutil"
)

// ToolbeltEnv names the toolbelt directory whose members run. toolbelt/report-module.sh sets it to its own
// directory, unresolved, so a stubbed toolbelt copy (tests/helpers/stub-toolbelt.bash) runs its stubs.
const ToolbeltEnv = "REPORT_MODULE_TOOLBELT"

// Main runs report-module; the members inherit the process environment.
func Main(args []string, s cli.Stdio) int { return mainEnv(args, s, os.Environ()) }

// mainEnv is Main with the members' environment given (ToolbeltEnv is taken out of it: the bash members never
// saw it); tests pass a minimal one so no host variable leaks in.
func mainEnv(args []string, s cli.Stdio, environ []string) int {
	o, ok := parseArgs(args)
	if !ok {
		fmt.Fprint(s.Err, usage)
		return ExitUsage
	}
	if line := readyConflict(o); line != "" {
		fmt.Fprint(s.Err, line+"\n"+usage)
		return ExitUsage
	}
	if !fsutil.IsDir(o.root) {
		fmt.Fprintf(s.Err, "report-module: not a directory: %s\n", o.root)
		return ExitEnv
	}
	if o.ready {
		return readyMain(o, s, environ)
	}
	switch {
	case o.wiringMap != "":
		if !fsutil.IsFile(o.wiringMap) {
			fmt.Fprintf(s.Err, "report-module: --wiring-map file not found: %s\n", o.wiringMap)
			return ExitEnv
		}
	case fsutil.IsFile(o.root + "/docs/wiring-map.md"):
		o.wiringMap = o.root + "/docs/wiring-map.md"
	case fsutil.IsFile(o.root + "/../docs/wiring-map.md"):
		o.wiringMap = o.root + "/../docs/wiring-map.md"
	}
	bl, err := loadBaseline(o)
	if err != nil { // never a run that silently ignores the file
		fmt.Fprintf(s.Err, msgCannotRead, strings.TrimRight(o.root, "/")+"/"+baselineName, errText(err))
		return ExitEnv
	}
	artifacts, err := discover(o.root)
	if err != nil {
		fmt.Fprintf(s.Err, "find: '%s': %s\n", o.root, errText(err))
	}
	if dirs := moduleDirsBelow(artifacts); len(dirs) > 0 { // a gradle root: the parts are one level down
		fmt.Fprintf(s.Err, "report-module: %s is a gradle root, not a module root: pass %s\n", o.root, strings.Join(dirs, " or "))
		return ExitEnv
	}
	if len(artifacts) == 0 {
		fmt.Fprintf(s.Err, "report-module: no artifacts found under %s\n", o.root)
		return ExitEnv
	}
	tb := toolbelt(s)
	if !fsutil.IsDir(tb) { // every member would exit 127: refuse before any runs
		fmt.Fprintf(s.Err, "report-module: toolbelt not found: %s\n", tb)
		return ExitEnv
	}
	r := &report{out: s.Out, errw: s.Err, o: o, getenv: s.Env, n: map[string]int{},
		x: runner{tb: tb, env: memberEnv(environ)}, bl: bl}
	artifacts = lintArtifacts(r, artifacts) // a docs/ folder beside the parts is no artifact (retro K4)
	for _, a := range artifacts {
		for _, m := range perArtifact {
			r.step(a, m)
		}
		r.docPartNote(a)
	}
	mod := artifact{"(module)", o.root}
	for _, m := range perModule {
		r.step(mod, m)
	}
	r.inFloor = false
	r.triageConsole()
	r.featureDoc()
	return r.writeBaseline(r.summary(len(artifacts)))
}

// memberEnv is the members' environment: environ without ToolbeltEnv (the bash members never saw it).
func memberEnv(environ []string) []string {
	env := make([]string, 0, len(environ))
	for _, kv := range environ {
		if !strings.HasPrefix(kv, ToolbeltEnv+"=") {
			env = append(env, kv)
		}
	}
	return env
}

// discover lists the profile artifacts like `find -H <root> -mindepth 1 -maxdepth 1 -type d | sort` in the C
// locale: every entry of root (a symlinked root followed) that is a directory, not a symlink and not a
// dot-directory, in byte order, spelled <root>/<name> (no separator added when root already ends in one).
func discover(root string) ([]artifact, error) {
	entries, err := os.ReadDir(root)
	var out []artifact
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") { // a dot-directory (.git, .gradle) is no artifact
			dir := root + "/" + e.Name()
			if strings.HasSuffix(root, "/") {
				dir = root + e.Name()
			}
			out = append(out, artifact{e.Name(), dir})
		}
	}
	return out, err
}

// moduleDirsBelow are the directories among found that are no artifact themselves but hold one: the module
// directories under a gradle root, which this tool is not given (retro build-kit-bench-session Δ10). It is empty
// when any of found is an artifact: the root is then a module root, whatever else it holds.
func moduleDirsBelow(found []artifact) []string {
	var dirs []string
	for _, a := range found {
		if IsModuleArtifact(a.dir) {
			return nil
		}
		subs, _ := discover(a.dir)
		for _, sub := range subs {
			if IsModuleArtifact(sub.dir) {
				dirs = append(dirs, a.dir)
				break
			}
		}
	}
	return dirs
}

// errText is the strerror text of a file error ("Permission denied").
func errText(err error) string {
	if pe, ok := err.(*os.PathError); ok {
		err = pe.Err
	}
	msg := err.Error()
	return strings.ToUpper(msg[:1]) + msg[1:]
}

// toolbelt is the directory of the member wrappers: ToolbeltEnv, else build-n4-module-kit/toolbelt beside the
// go/ module this binary was built in (go/bin/<tool>); "" when the executable cannot be resolved. Main refuses
// one that is not a directory.
func toolbelt(s cli.Stdio) string {
	if d := s.Env(ToolbeltEnv); d != "" {
		return d
	}
	exe, err := os.Executable()
	if err == nil {
		exe, err = filepath.EvalSymlinks(exe)
	}
	if err != nil {
		return ""
	}
	return filepath.Join(filepath.Dir(exe), "..", "..", "build-n4-module-kit", "toolbelt")
}
