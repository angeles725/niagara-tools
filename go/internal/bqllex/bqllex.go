package bqllex

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// The exit codes (the contract of toolbelt/bql-lex.sh).
const (
	exitFail    = 1 // some query did not lex
	exitUsage   = 2
	exitInstall = 3 // no install, or no jar in it: never a pass
	exitJVM     = 4 // no java or javac, or the JVM did not run the helper
)

const usage = "usage: bql-lex [--niagara-home <dir>] [--query <bql>]... [<file|dir>...]\n"

type options struct {
	home    string
	queries []string
	paths   []string
}

func parse(args []string) (options, string) {
	var o options
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--niagara-home" || a == "--query":
			if i+1 >= len(args) {
				return o, a + " needs a value"
			}
			i++
			if a == "--query" {
				o.queries = append(o.queries, args[i])
			} else {
				o.home = args[i]
			}
		case strings.HasPrefix(a, "-") && a != "-":
			return o, "unknown option " + a
		default:
			o.paths = append(o.paths, a)
		}
	}
	if len(o.queries)+len(o.paths) == 0 {
		return o, "no query and no path"
	}
	return o, ""
}

// collect reads every query of the paths (a directory is walked, build/, node_modules/ and dot-directories not
// entered) after the --query arguments; a path that is not there is a usage error.
func collect(o options) (qs []Query, dynamic int, err error) {
	for i, q := range o.queries {
		qs = append(qs, Query{File: "<arg>", Line: i + 1, Text: q, Shape: shapeError(q, use{whole: true})})
	}
	add := func(path string) error {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f := Extract(path, data)
		qs, dynamic = append(qs, f.Queries...), dynamic+f.Dynamic
		return nil
	}
	for _, p := range o.paths {
		st, err := os.Stat(p)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: no such file or directory", p)
		}
		if !st.IsDir() {
			if err := add(p); err != nil {
				return nil, 0, err
			}
			continue
		}
		err = filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case d.IsDir() && path != p && skipDir(d.Name()):
				return fs.SkipDir
			case d.Type().IsRegular() && Wanted(d.Name()):
				return add(path)
			}
			return nil
		})
		if err != nil {
			return nil, 0, err
		}
	}
	return qs, dynamic, nil
}

func skipDir(name string) bool {
	return name == "build" || name == "node_modules" || strings.HasPrefix(name, ".")
}

// Main is the bql-lex command; it returns the exit code.
func Main(args []string, s cli.Stdio) int {
	o, bad := parse(args)
	if bad != "" {
		fmt.Fprintf(s.Err, "bql-lex: %s\n%s", bad, usage)
		return exitUsage
	}
	if o.home == "" {
		o.home = s.Env("NIAGARA_HOME")
	}
	cp, err := classpath(o.home)
	if err != nil {
		fmt.Fprintf(s.Err, "bql-lex: %v\n", err)
		return exitInstall
	}
	java, javac, err := jvm(s.Env("JAVA_HOME"))
	if err != nil {
		fmt.Fprintf(s.Err, "bql-lex: %v\n", err)
		return exitJVM
	}
	qs, dynamic, err := collect(o)
	if err != nil {
		fmt.Fprintf(s.Err, "bql-lex: %v\n", err)
		return exitUsage
	}
	return runBatch(s, java, javac, cp, qs, dynamic)
}

func cacheRoot(s cli.Stdio) string {
	if d := s.Env("XDG_CACHE_HOME"); d != "" {
		return d
	}
	return filepath.Join(s.Env("HOME"), ".cache")
}
