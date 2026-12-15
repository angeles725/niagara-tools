package quickref

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// These tests read the real kit's guides, lints and BUILD-LOOP.md, which every other change to them moves; they
// run only with QUICKREF_CHECK=1 (realCheck). ci-local runs `toolbelt/gen-quickref.sh --check` as a WARN instead.

var (
	once   sync.Once
	cached map[string]string
	genErr error
)

func realCards(t *testing.T) map[string]string {
	t.Helper()
	once.Do(func() { cached, genErr = Generate(realKit) })
	if genErr != nil {
		t.Fatal(genErr)
	}
	return cached
}

func TestRealCardsStayShortNarrowAndLinked(t *testing.T) {
	realCheck(t)
	for k, c := range realCards(t) {
		lines := strings.Split(strings.TrimRight(c, "\n"), "\n")
		if len(lines) > 90 { // dashboard: 85 once the kit-common module and the type-spec and slot-name lints joined it
			t.Errorf("%s: %d lines, want 90 or fewer", k, len(lines))
		}
		for i, l := range lines {
			if utf8.RuneCountInString(l) > width {
				t.Errorf("%s:%d is %d characters: %s", k, i+1, utf8.RuneCountInString(l), l)
			}
		}
		for _, m := range link.FindAllStringSubmatch(c, -1) {
			if _, err := os.Stat(filepath.Join(realKit, "quickref", m[1])); err != nil {
				t.Errorf("%s: link %s does not resolve", k, m[1])
			}
		}
	}
}

// TestCommittedCardsAreCurrent is `quickref --check` over the real kit.
func TestCommittedCardsAreCurrent(t *testing.T) {
	realCheck(t)
	var out, errb bytes.Buffer
	if code := Main([]string{"--check", realKit}, cli.Stdio{Out: &out, Err: &errb}); code != ExitOK {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
}
