package stubcompile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Probe reports which of names the JDK imports of the preamble do not supply, by compiling a file that mentions each
// of them with those imports alone (the stubs are not on its source path) and reading javac's "cannot find symbol".
func (r *Runner) Probe(names []string) (missing map[string]bool, err error) {
	missing = map[string]bool{}
	if len(names) == 0 {
		return missing, nil
	}
	var b strings.Builder
	b.WriteString("package stubprobe;\n")
	for _, p := range preamblePackages {
		if strings.HasPrefix(p, "java.") {
			b.WriteString("import " + p + ".*;\n")
		}
	}
	b.WriteString("class Probe {\n")
	for i, n := range names {
		fmt.Fprintf(&b, "  %s f%d;\n", n, i)
	}
	b.WriteString("}\n")
	dir, err := os.MkdirTemp(r.Work, "probe")
	if err != nil {
		return nil, err
	}
	file := filepath.Join(dir, "Probe.java")
	if err := os.WriteFile(file, []byte(b.String()), 0o644); err != nil {
		return nil, err
	}
	empty, err := os.MkdirTemp(r.Work, "nosrc")
	if err != nil {
		return nil, err
	}
	diags, _, err := (&Runner{Javac: r.Javac, Flags: r.Flags, Src: empty, Work: r.Work}).run([]string{file}, nil)
	if err != nil {
		return nil, err
	}
	for _, d := range diags {
		if i := strings.Index(d.Msg, "(class "); strings.HasPrefix(d.Msg, "cannot find symbol") && i >= 0 {
			missing[strings.TrimSuffix(d.Msg[i+len("(class "):], ")")] = true
		}
	}
	return missing, nil
}
