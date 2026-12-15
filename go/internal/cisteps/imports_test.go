package cisteps

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// #1567 F6: cisteps reads the live-doctrine set from the leaf livedoctrine package, not from prepush (a package that
// runs git and the pre-push hook, and pulls its own dependencies in).
func TestCistepsDoesNotImportPrepush(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		af, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, im := range af.Imports {
			if strings.HasSuffix(im.Path.Value, `/internal/prepush"`) {
				t.Errorf("%s imports %s; the live-doctrine set is internal/livedoctrine", f, im.Path.Value)
			}
		}
	}
}

// A change to the live-doctrine definition re-runs the cardwidth gate (it decides which cards that gate measures).
func TestChangedLiveDoctrineDefinitionRunsTheCardwidthGate(t *testing.T) {
	for _, g := range SelectGates([]string{"go/internal/livedoctrine/livedoctrine.go"}) {
		if g.Name == "go test ./internal/cardwidth" {
			return
		}
	}
	t.Error("a changed go/internal/livedoctrine file does not select the cardwidth gate")
}
