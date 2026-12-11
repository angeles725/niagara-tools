package buildmodule

import (
	"os"
	"os/exec"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/findwalk"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// compileOnly is --compile-only: javac the module's Java sources against the jars of <niagara_home>/modules,
// with no gradle, no Slot-o-Matic, no signing and no jar written (the classes go to a temporary directory
// that goes away with the run). It is the fast check before a work-unit commit: a pure JUnit run never
// compiles the Baja adapters, so a helper a refactor deleted fails only at gradle's compile. It reads the
// home and writes nothing there, so any niagara_home will do (a mirror is not required). javac's own
// diagnostics are the output, and the exit is ExitGradle (30, "the compile failed") when it fails.
// [ev: retro client-e-dashboard-live-check Δ30]
func (b *build) compileOnly() int {
	o := b.opt
	if !lint.IsDir(o.root) {
		b.warn(msgRootNotFound, o.root)
		return ExitEnv
	}
	root, ok := absolute(o.root)
	if !ok {
		b.warn(msgRootUnresolved, o.root)
		return ExitEnv
	}
	b.root, b.home = root, o.home
	if jars := modulesJars(b.home); b.home == "" || len(jars) == 0 {
		b.warn(msgCompileNoJars, b.home)
		return ExitEnv
	}
	sources, code := b.compileSources()
	if code != proceed {
		return code
	}
	javac, ok := b.findJavac()
	if !ok {
		b.warn(msgCompileNoJavac, b.java8Dir())
		return ExitEnv
	}
	out, code := b.makeTemp(true)
	if code != 0 {
		return code
	}
	list := out + "/sources.list"
	if err := os.WriteFile(list, []byte(strings.Join(sources, "\n")+"\n"), 0o644); err != nil {
		b.warn(msgFault, err)
		return ExitFault
	}
	b.say(msgCompiling, len(sources), strings.Join(b.profiles, ","), b.home)
	cmd := b.command(javac, append(append([]string{}, compileFlags...), "-cp", compileClassPath(b.home), "-d", out, "@"+list)...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = b.root, b.s.Out, b.s.Err
	if status := b.status(cmd.Path, cmd.Run()); status != 0 {
		b.warn(msgCompileFailed, status)
		return ExitGradle
	}
	b.say(msgCompiled, len(sources))
	return proceed
}

// compileFlags are javac's: Java 8 source and bytecode as the module's toolchain builds it, no annotation
// processing (Slot-o-Matic is gradle's job, not this loop's), no warnings.
var compileFlags = []string{"-source", "8", "-target", "8", "-nowarn", "-proc:none", "-encoding", "UTF-8"}

// compileSources are the .java files under src/ of the selected profiles (--profiles, else every rt, ux, wb
// and doc directory that has some), in profile then path order. code is not proceed when there are none.
func (b *build) compileSources() (sources []string, code int) {
	candidates := autoProfiles
	if b.opt.profiles != "" {
		candidates = splitProfiles(b.opt.profiles)
	}
	for _, p := range candidates {
		dir := b.profileDir(p)
		if !lint.IsDir(dir) {
			if b.opt.profiles != "" {
				b.warn(msgProfileMissing, dir)
				return nil, ExitEnv
			}
			continue
		}
		if found := javaSources(dir + "/src"); len(found) > 0 {
			b.profiles = append(b.profiles, p)
			sources = append(sources, found...)
		}
	}
	if len(sources) == 0 {
		b.warn(msgCompileNoSources, b.root, b.opt.mod)
		return nil, ExitEnv
	}
	return sources, proceed
}

// javaSources are the regular .java files under dir, in bytewise path order.
func javaSources(dir string) []string {
	var found []string
	findwalk.Walk(dir, false, findwalk.NoLimit, func(e findwalk.Entry) bool {
		if !e.Dir && strings.HasSuffix(e.Name, ".java") && isRegular(e.Path) {
			found = append(found, e.Path)
		}
		return true
	}, nil)
	sort.Strings(found)
	return found
}

// compileClassPath is <home>/modules/* plus <home>/bin/ext/*: the NRE annotations (nre.jar) and the servlet API
// (javax.servlet-api-*.jar) that every Baja type and servlet compiles against live in bin/ext, not in modules.
// [ev: live run 2026-12-11 against a 4.15.6 mirror: modules/* alone failed with javax.baja.nre.annotations and
// javax.servlet missing]
func compileClassPath(home string) string {
	return home + "/modules/*" + string(os.PathListSeparator) + home + "/bin/ext/*"
}

// modulesJars are the jars of <home>/modules the class path names.
func modulesJars(home string) []string {
	if home == "" {
		return nil
	}
	entries, _ := os.ReadDir(home + "/modules")
	var jars []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".jar") {
			jars = append(jars, e.Name())
		}
	}
	return jars
}

// java8Dir is $JAVA8, else the default JDK 8 directory, as resolveInputs takes it.
func (b *build) java8Dir() string {
	if dir := b.s.Env("JAVA8"); dir != "" {
		return dir
	}
	return "/usr/lib/jvm/java-8-openjdk-amd64"
}

// findJavac is the JDK 8's javac when it has one, else the javac on PATH.
func (b *build) findJavac() (path string, ok bool) {
	if own := b.java8Dir() + "/bin/javac"; isExecutable(own) {
		return own, true
	}
	path, err := exec.LookPath("javac")
	return path, err == nil
}
