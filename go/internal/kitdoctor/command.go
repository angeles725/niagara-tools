package kitdoctor

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

const usage = `usage: kit-doctor [--json] [--strict] [--kit DIR] [--jvm-dir DIR] [--niagara-home DIR]...
                  [--niagara-root DIR]... [--timeout DURATION]
One row per check: PASS, WARN or FAIL, and the fix. Exit: 0 every row passes (WARN rows too, unless --strict) ·
1 any FAIL row · 2 usage.
Rows: Java 8 toolchain · Niagara installs found · signing configuration (the profile files exist and are readable:
stat only, content never read) · disk and GOCACHE budget · git hooks · skills drift · gh auth (exit code only).
`

type listFlag []string

func (l *listFlag) String() string { return strings.Join(*l, ",") }
func (l *listFlag) Set(v string) error {
	if v == "" {
		return fmt.Errorf("empty path")
	}
	*l = append(*l, v)
	return nil
}

// Main is the kit-doctor command on the real host.
func Main(args []string, s cli.Stdio) int { return Command(System())(args, s) }

// Command is kit-doctor over base; a flag overrides the matching field of base.
func Command(base Host) cli.Main {
	return func(args []string, s cli.Stdio) int {
		h := base
		if env := s.Env("NIAGARA_HOME"); env != "" {
			h.Homes = append(append([]string{}, h.Homes...), env)
		}
		var jsonOut, strict bool
		var homes, roots listFlag
		fs := flag.NewFlagSet("kit-doctor", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		fs.BoolVar(&jsonOut, "json", false, "")
		fs.BoolVar(&strict, "strict", false, "")
		fs.StringVar(&h.Kit, "kit", h.Kit, "")
		fs.StringVar(&h.JvmDir, "jvm-dir", h.JvmDir, "")
		fs.DurationVar(&h.Timeout, "timeout", h.Timeout, "")
		fs.Var(&homes, "niagara-home", "")
		fs.Var(&roots, "niagara-root", "")
		if err := fs.Parse(args); err != nil {
			if err == flag.ErrHelp {
				fmt.Fprint(s.Out, usage)
				return 0
			}
			return usageError(s, err.Error())
		}
		if fs.NArg() > 0 || h.Kit == "" || h.Timeout <= 0 {
			return usageError(s, "unexpected argument, empty --kit or a timeout that is not positive")
		}
		h.Homes = append(h.Homes, homes...)
		if len(roots) > 0 {
			h.Roots = roots
		}
		rows := CheckAll(h)
		if jsonOut {
			if err := RenderJSON(s.Out, rows, strict); err != nil {
				return usageError(s, err.Error())
			}
		} else {
			RenderText(s.Out, rows)
		}
		return ExitCode(rows, strict)
	}
}

func usageError(s cli.Stdio, msg string) int {
	fmt.Fprintf(s.Err, "kit-doctor: %s\n%s", msg, usage)
	return 2
}
