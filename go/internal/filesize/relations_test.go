package filesize

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	modulePath = "github.com/angeles725/niagara-tools/go/"
	rulesDir   = "internal/lint/rules/"
)

// allowed are the imports that break a relation on purpose, each with its reason.
var allowed = map[string]string{
	"internal/lint/rules/apiinventory -> internal/lint/rules/deprecatedapi":         "one list of deprecated names",
	"internal/lint/rules/intrinsiclock -> internal/lint/rules/asyncblock":           "one list of blocking calls",
	"internal/lint/rules/platformcall -> internal/lint/rules/postpermission":        "one definition of handler and check",
	"internal/lint/rules/servlet -> internal/lint/rules/servletwriteguard":          "one reader of servlet writes",
	"internal/lint/rules/servletwriteguard -> internal/lint/rules/ordtargetcontext": "one reader of resolved targets",
	"internal/n4report -> internal/mcpn4/bql":                                       "the BQL text parser, which knows no station",
}

// readers are the shared readers: they know no rule and no command.
var readers = regexp.MustCompile(`^internal/(javasrc|jssrc|xmlsrc|ktssrc|htmltext|props|typeindex|lint)$`)

// TestTheTreeKeepsItsRelations: a shared reader imports no rule and no command, a rule imports no other rule, and
// nothing outside MCP-N4 imports it (go/BASE.md). The compiler already refuses a cycle.
func TestTheTreeKeepsItsRelations(t *testing.T) {
	root := filepath.Join("..", "..")
	imports, isRule := map[string][]string{}, map[string]bool{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "testdata" || d.Name() == "bin") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, src, parser.ImportsOnly)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, filepath.Dir(path))
		if err != nil {
			return err
		}
		pkg := filepath.ToSlash(rel)
		if strings.HasPrefix(pkg, rulesDir) && strings.Contains(string(src), "\nfunc Spec() lint.Spec") {
			isRule[pkg] = true
		}
		for _, im := range f.Imports {
			if to, ok := strings.CutPrefix(strings.Trim(im.Path.Value, `"`), modulePath); ok {
				imports[pkg] = append(imports[pkg], to)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(isRule) < 50 || len(imports) < 200 {
		t.Fatalf("read %d rules and %d packages: the tree was not found", len(isRule), len(imports))
	}
	mcp := func(p string) bool { return strings.HasPrefix(p, "internal/mcpn4") }
	used := map[string]bool{}
	for from, tos := range imports {
		for _, to := range tos {
			broken := ""
			switch {
			case readers.MatchString(from) && (strings.HasPrefix(to, rulesDir) || strings.HasPrefix(to, "cmd/")):
				broken = "a shared reader knows no rule and no command"
			case isRule[from] && isRule[to]:
				broken = "a rule takes helpers from linescan or another helper package, not from a rule"
			case mcp(to) && !mcp(from) && !strings.HasPrefix(from, "cmd/"):
				broken = "the kit does not depend on MCP-N4"
			}
			edge := from + " -> " + to
			if used[edge] = true; broken != "" && allowed[edge] == "" {
				t.Errorf("%s: %s (go/BASE.md)", edge, broken)
			}
		}
	}
	for edge := range allowed {
		if !used[edge] {
			t.Errorf("allowed[%q] is no import any more: delete it", edge)
		}
	}
}
