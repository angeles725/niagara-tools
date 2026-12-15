package cardwidth

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// #1567 F6: cardwidth takes the live-doctrine set from the leaf livedoctrine package; prepush (git and the hook) is
// not in its import graph.
func TestCardwidthDoesNotImportPrepush(t *testing.T) {
	af, err := parser.ParseFile(token.NewFileSet(), "cardwidth.go", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	for _, im := range af.Imports {
		if strings.HasSuffix(im.Path.Value, `/internal/prepush"`) {
			t.Errorf("cardwidth.go imports %s; the live-doctrine set is internal/livedoctrine", im.Path.Value)
		}
	}
}
