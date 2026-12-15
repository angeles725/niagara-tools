package typeindex

import (
	"errors"
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

const usage = `usage: type-index [build] --niagara-home <dir> [--bajadoc <dir>]... [--source <dir>] [--out <dir>]
       type-index check [--version <v>] [--index-dir <dir>]
       type-index slots [--version <v>] [--index-dir <dir>] [--kind property|action|topic] <module:Type>`

// Exit codes: 0 done, 3 usage or environment, ExitNoIndex (4) no index for the version asked.
const exitEnv = 3

// Main is the type-index command. build (the default) reads an install into <out>/<version>.json (<out> is Dir, the
// cache outside the repository); check says whether an index of a version exists (exit 4 when not); slots lists the
// slots of a type with their kind, type, default and declaring class, tab-separated, one per line (--kind action is
// the list #1271 needs).
func Main(args []string, s cli.Stdio) int {
	cmd := "build"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		cmd, args = args[0], args[1:]
	}
	o, err := parseFlags(args)
	if err != nil || o.rest == nil && cmd == "slots" || cmd != "build" && cmd != "check" && cmd != "slots" {
		if err != nil {
			fmt.Fprintf(s.Err, "type-index: %v\n", err)
		}
		fmt.Fprintln(s.Err, usage)
		return exitEnv
	}
	dir := o.single("--index-dir", o.single("--out", Dir(s.Env)))
	switch cmd {
	case "build":
		return runBuild(o, dir, s)
	case "check":
		return withIndex(o, dir, s, func(x *Index) int {
			fmt.Fprintf(s.Out, "type-index: %s: %d types in %d modules\n", x.Version, len(x.Types), len(x.Modules))
			return 0
		})
	}
	return withIndex(o, dir, s, func(x *Index) int { return slots(x, o, s) })
}

type flags struct {
	vals map[string][]string
	rest []string
}

func (f flags) single(name, def string) string {
	if v := f.vals[name]; len(v) > 0 {
		return v[len(v)-1]
	}
	return def
}

func parseFlags(args []string) (flags, error) {
	f := flags{vals: map[string][]string{}}
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "--niagara-home", "--bajadoc", "--source", "--out", "--index-dir", "--version", "--kind":
			if i+1 == len(args) {
				return f, fmt.Errorf("%s needs a value", a)
			}
			f.vals[a] = append(f.vals[a], args[i+1])
			i++
		default:
			if strings.HasPrefix(a, "-") {
				return f, fmt.Errorf("unknown option: %s", a)
			}
			f.rest = append(f.rest, a)
		}
	}
	return f, nil
}

func runBuild(o flags, dir string, s cli.Stdio) int {
	home := o.single("--niagara-home", "")
	if home == "" || dir == "" || len(o.rest) > 0 {
		fmt.Fprintln(s.Err, usage)
		return exitEnv
	}
	x, st, err := BuildStats(Sources{Home: home, Bajadoc: o.vals["--bajadoc"], Source: o.single("--source", "")})
	if err != nil {
		fmt.Fprintf(s.Err, "type-index: %v\n", err)
		return exitEnv
	}
	path, err := Save(dir, x)
	if err != nil {
		fmt.Fprintf(s.Err, "type-index: %v\n", err)
		return exitEnv
	}
	if st.Skipped > 0 {
		fmt.Fprintf(s.Err, "type-index: %d bajadoc files could not be parsed and were left out\n", st.Skipped)
	}
	fmt.Fprintf(s.Out, "type-index: %s: %d types in %d modules, %d classes, %d slots "+
		"(%d properties, %d actions, %d topics), %d defaults, %d lexicon keys -> %s\n",
		x.Version, st.Types, st.Modules, st.Classes, st.Properties+st.Actions+st.Topics,
		st.Properties, st.Actions, st.Topics, st.Defaults, st.Keys, path)
	return 0
}

func withIndex(o flags, dir string, s cli.Stdio, fn func(*Index) int) int {
	v := o.single("--version", "")
	if v == "" {
		fmt.Fprintln(s.Err, "type-index: --version <v> is required")
		fmt.Fprintln(s.Err, usage)
		return exitEnv
	}
	x, err := Open(dir, v)
	if errors.Is(err, ErrNotAvailable) {
		fmt.Fprintf(s.Err, "type-index: %v\n", err)
		return ExitNoIndex
	}
	if err != nil {
		fmt.Fprintf(s.Err, "type-index: %v\n", err)
		return exitEnv
	}
	return fn(x)
}

func slots(x *Index, o flags, s cli.Stdio) int {
	if len(o.rest) != 1 {
		fmt.Fprintln(s.Err, usage)
		return exitEnv
	}
	class, ok := x.Class(o.rest[0])
	if !ok {
		fmt.Fprintf(s.Err, "type-index: %s is not in the index of %s\n", o.rest[0], x.Version)
		return exitEnv
	}
	for _, n := range x.SlotsOf(class, o.single("--kind", "")) {
		fmt.Fprintf(s.Out, "%s\t%s\t%s\t%s\t%s\n", n.Name, n.Kind, n.Type, n.Default, n.Class)
	}
	return 0
}
