package stubcompile

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Runner compiles Java files against the stubs with javac.
type Runner struct {
	Javac string
	Flags []string // the Java 8 release flags
	Src   string   // the stubs' src directory, the -sourcepath
	CP    []string // jars the stubs refer to (servlet-api, JUnit)
	Work  string   // scratch directory for class output
}

var diagRE = regexp.MustCompile(`^(.+\.java):(\d+): error: (.*)$`)

// diag is one javac error.
type diag struct {
	File, Msg string
	Line      int
}

// Failure is why a file did not compile: the line of its first error and every distinct message javac gave for it.
type Failure struct {
	Line int
	Msgs []string
}

// Compile compiles files together and reports, per file, the errors that name it. javac does not stop at the first
// broken file (-XDshould-stop), so a parse error in one file does not hide the type errors of the others. Errors
// inside the stubs themselves are counted, never blamed on a file.
func (r *Runner) Compile(files []string) (failed map[string]Failure, stubErrs int, err error) {
	return r.CompileWith(files, nil)
}

// CompileWith is Compile with extra source directories after the stubs on the -sourcepath: the sources of a shared
// module the files import, resolved the way the scaffold wires the dependency (sources, not a jar). javac reads
// copies of the files that carry the members slotomatic would generate (Emulate), and the errors come back under the
// original paths.
func (r *Runner) CompileWith(files, extra []string) (failed map[string]Failure, stubErrs int, err error) {
	failed = map[string]Failure{}
	if len(files) == 0 {
		return failed, 0, nil
	}
	staged, back, extra, err := r.stage(files, extra)
	if err != nil {
		return nil, 0, err
	}
	diags, out, err := r.run(staged, extra)
	if err != nil {
		return nil, 0, err
	}
	for _, d := range diags {
		file, ok := back[d.File]
		if !ok {
			stubErrs++
			continue
		}
		f := failed[file]
		if f.Line == 0 {
			f.Line = d.Line
		}
		if !slices.Contains(f.Msgs, d.Msg) {
			f.Msgs = append(f.Msgs, d.Msg)
		}
		failed[file] = f
	}
	if len(diags) == 0 && strings.Contains(out, "error") {
		return nil, 0, fmt.Errorf("javac failed without naming a file:\n%s", out)
	}
	return failed, stubErrs, nil
}

// run is one javac invocation; a non-zero exit is the normal way errors arrive, so only a failure to start is an error.
func (r *Runner) run(files, extra []string) ([]diag, string, error) {
	classes, err := os.MkdirTemp(r.Work, "classes")
	if err != nil {
		return nil, "", err
	}
	args := append([]string{}, r.Flags...)
	args = append(args, "-proc:none", "-nowarn", "-encoding", "UTF-8", "-Xmaxerrs", "100000",
		"-XDshould-stop.ifError=FLOW", "-XDshouldStopPolicyIfError=FLOW", "-implicit:none",
		"-sourcepath", strings.Join(append([]string{r.Src}, extra...), string(os.PathListSeparator)), "-d", classes)
	if len(r.CP) > 0 {
		args = append(args, "-cp", strings.Join(r.CP, string(os.PathListSeparator)))
	}
	argfile := filepath.Join(classes, "files.txt")
	if err := os.WriteFile(argfile, []byte(strings.Join(files, "\n")+"\n"), 0o644); err != nil {
		return nil, "", err
	}
	cmd := exec.Command(r.Javac, append(args, "@"+argfile)...)
	raw, runErr := cmd.CombinedOutput()
	if _, isExit := runErr.(*exec.ExitError); runErr != nil && !isExit {
		return nil, "", runErr
	}
	return parse(string(raw)), string(raw), nil
}

// parse reads javac's diagnostics; a "cannot find symbol" error takes the symbol line that follows it.
func parse(out string) []diag {
	var ds []diag
	lines := strings.Split(out, "\n")
	for i, l := range lines {
		m := diagRE.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		d := diag{File: m[1], Msg: m[3]}
		fmt.Sscanf(m[2], "%d", &d.Line)
		for k := i + 1; k < len(lines) && k <= i+4 && !diagRE.MatchString(lines[k]); k++ {
			if s := strings.TrimSpace(lines[k]); strings.HasPrefix(s, "symbol:") {
				d.Msg += " (" + strings.TrimSpace(strings.TrimPrefix(s, "symbol:")) + ")"
				break
			}
		}
		ds = append(ds, d)
	}
	return ds
}
