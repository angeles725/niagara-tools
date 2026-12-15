package n4kit

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func itoa(n int) string { return strconv.Itoa(n) }

func TestTableRowsAreUniqueAndUseKnownClasses(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, r := range Rows {
		key := r.Verb + "/" + itoa(r.Code)
		if seen[key] {
			t.Errorf("duplicate row %s", key)
		}
		seen[key] = true
		if _, ok := classByName(r.Class); !ok {
			t.Errorf("row %s names unknown class %q", key, r.Class)
		}
	}
}

func TestExitCodesPrintsTheTableAndMarkdown(t *testing.T) {
	t.Parallel()
	_, kit := fakeRepo(t)
	code, out, _ := run(t, kit, "exit-codes")
	if code != 0 || !strings.Contains(out, "refused") || !strings.Contains(out, "build") {
		t.Fatalf("exit-codes: %d %q", code, out)
	}
	code, md, _ := run(t, kit, "exit-codes", "--markdown")
	if code != 0 || md != Markdown() || !strings.Contains(md, "| 50 |") {
		t.Errorf("exit-codes --markdown: %d, differs from Markdown()", code)
	}
	if code, _, errs := run(t, kit, "exit-codes", "--bogus"); code != 2 || errs == "" {
		t.Errorf("exit-codes --bogus: %d %q", code, errs)
	}
}

// TestCommittedTableIsCurrent is advisory: it runs only with N4KIT_CHECK=1, so other branches are not blocked.
// Refresh with: toolbelt/n4kit.sh exit-codes --markdown > build-n4-module-kit/EXIT-CODES.md
func TestCommittedTableIsCurrent(t *testing.T) {
	if os.Getenv("N4KIT_CHECK") != "1" {
		t.Skip("advisory: set N4KIT_CHECK=1 to compare build-n4-module-kit/EXIT-CODES.md with the table")
	}
	_, here, _, _ := runtime.Caller(0) // go/internal/n4kit/exitcodes_test.go: the kit is three directories up
	root := filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(here))))
	got, err := os.ReadFile(filepath.Join(root, "build-n4-module-kit", "EXIT-CODES.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != Markdown() {
		t.Errorf("build-n4-module-kit/EXIT-CODES.md is stale: regenerate with n4kit exit-codes --markdown")
	}
}
