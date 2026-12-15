package stubgen

import (
	"flag"
	"fmt"
	"path/filepath"
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/stubcompile"
)

// Exit codes of stub-gen.
const (
	ExitOK     = 0 // the stubs were written
	ExitFailed = 1 // the install could not be read or the output not written
	ExitUsage  = 2 // a flag is wrong or missing
)

var versionRE = regexp.MustCompile(`\d+(?:\.\d+)+`)

// Main implements `stub-gen --install <niagara-dir> [--out <dir>] [--version <v>] [--compile] [--javac <path>]`.
func Main(args []string, s cli.Stdio) int {
	fs := flag.NewFlagSet("stub-gen", flag.ContinueOnError)
	fs.SetOutput(s.Err)
	install := fs.String("install", "", "the Niagara install root (holds modules/); read only")
	out := fs.String("out", "", "stubs directory (default <cache>/niagara-tools/stubs/<version>)")
	version := fs.String("version", "", "version for the default --out (default: read from the install directory name)")
	compile := fs.Bool("compile", false, "also compile the stubs into stubs.jar (best effort)")
	javac := fs.String("javac", "javac", "the javac to compile with")
	if fs.Parse(args) != nil {
		return ExitUsage
	}
	if *install == "" || fs.NArg() != 0 {
		fmt.Fprintln(s.Err, "usage: stub-gen --install <niagara-dir> [--out <dir>] [--version <v>] "+
			"[--compile] [--javac <path>]")
		return ExitUsage
	}
	if *out == "" {
		v := *version
		if v == "" {
			v = versionRE.FindString(filepath.Base(filepath.Clean(*install)))
		}
		if v == "" {
			fmt.Fprintln(s.Err, "stub-gen: no version in the install directory name; pass --version or --out")
			return ExitUsage
		}
		*out = filepath.Join(stubcompile.StubsRoot(s), v)
	}
	res, err := Generate(Options{Install: *install, Out: *out, Compile: *compile, Javac: *javac})
	if err != nil {
		fmt.Fprintf(s.Err, "stub-gen: %v\n", err)
		return ExitFailed
	}
	fmt.Fprintf(s.Out, "stub-gen: %d jars, %d classes read (%d duplicates skipped), %d stub types written to %s\n",
		res.Jars, res.Classes, res.Duplicates, res.Written, *out)
	return ExitOK
}
