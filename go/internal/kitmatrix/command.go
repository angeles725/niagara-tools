// Package kitmatrix generates the kit's two matrices, matrices/module-types.md and matrices/niagara-versions.md,
// from the JSON data beside them, refuses data the tree does not bear out, and looks up the CVE rows of a version.
package kitmatrix

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/gen"
	"github.com/angeles725/niagara-tools/go/internal/scaffoldmodule"
)

const (
	tool = "kit-matrix"
	// DefaultRootEnv is the kit root a toolbelt wrapper exports.
	DefaultRootEnv = "KIT_MATRIX_DEFAULT_ROOT"
)

const usage = `usage: kit-matrix [--check] [<kit-root>]
       kit-matrix cve <version> [<kit-root>]
  Writes matrices/module-types.md and matrices/niagara-versions.md from the .json files beside them;
  --check writes nothing and fails when a table is stale or the data does not match the tree.
  cve prints the CVE rows that apply to an exact version such as 4.14.0.162. No match is not proof of safety.
  exit: 0 written, fresh, or a CVE row applies; 1 stale or invalid data, or no CVE row matched; 2 usage;
        3 a missing data file, directory or kit root
`

var typeList = regexp.MustCompile(`\[--type <([^>]+)>\]`)

// scaffoldTypes is the --type list scaffold-module's usage prints.
func scaffoldTypes() []string {
	var usageText bytes.Buffer
	scaffoldmodule.Main(nil, cli.Stdio{Out: io.Discard, Err: &usageText, Getenv: func(string) string { return "" }})
	m := typeList.FindStringSubmatch(usageText.String())
	if m == nil {
		return nil
	}
	return strings.Split(m[1], "|")
}

// Main is the kit-matrix command.
func Main(args []string, s cli.Stdio) int {
	types := scaffoldTypes()
	if len(types) == 0 {
		fmt.Fprintf(s.Err, "%s: scaffold-module's usage lists no --type\n", tool)
		return gen.ExitEnv
	}
	return run(args, s, types)
}

// run is Main with the scaffold types given.
func run(args []string, s cli.Stdio, types []string) int {
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprint(s.Out, usage)
		return gen.ExitOK
	}
	if len(args) > 0 && args[0] == "cve" {
		return runCVE(args[1:], s)
	}
	check, root, ok := gen.ParseArgsUsage(tool, DefaultRootEnv, "[--check] [<kit-root>]", args, s)
	if !ok {
		fmt.Fprint(s.Err, usage)
		return gen.ExitUsage
	}
	return generate(root, check, types, s)
}

func runCVE(args []string, s cli.Stdio) int {
	root := s.Env(DefaultRootEnv)
	if len(args) == 2 {
		root = args[1]
	}
	var parts int
	if len(args) > 0 {
		if _, ok := parseVersion(args[0]); ok {
			parts = strings.Count(args[0], ".") + 1
		}
	}
	if parts < 3 || len(args) > 2 || root == "" {
		fmt.Fprint(s.Err, usage)
		return gen.ExitUsage
	}
	var d versionData
	code := readData(root, versionsStem, &d, s)
	if code == gen.ExitOK {
		code = report(checkVersions(d, root), s)
	}
	if code != gen.ExitOK {
		return code
	}
	if lookup(d, args[0], s.Out) == 0 {
		return gen.ExitStale
	}
	return gen.ExitOK
}
