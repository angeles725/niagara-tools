package quickref

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// kitRoot is a temporary kit root whose quickref/ the test owns; the generation is the real kit's, cached.
func kitRoot(t *testing.T) string {
	t.Helper()
	cards, err := realCards()
	if err != nil {
		t.Fatal(err)
	}
	old := generate
	generate = func(string) (map[string]string, error) { return cards, nil }
	t.Cleanup(func() { generate = old })
	return t.TempDir()
}

func run(root string, args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := Main(append(args, root), cli.Stdio{Out: &out, Err: &errb})
	return code, out.String(), errb.String()
}

func TestWriteThenCheckPasses(t *testing.T) {
	root := kitRoot(t)
	if code, out, errs := run(root); code != ExitOK || !strings.Contains(out, "wrote") || errs != "" {
		t.Fatalf("write: exit %d out %q err %q", code, out, errs)
	}
	if code, out, errs := run(root, "--check"); code != ExitOK || errs != "" || !strings.Contains(out, "current") {
		t.Fatalf("check: exit %d out %q err %q", code, out, errs)
	}
}

func TestCheckFailsOnADriftedCardAndWritesNothing(t *testing.T) {
	root := kitRoot(t)
	run(root)
	card := filepath.Join(root, "quickref", "logic.md")
	b, _ := os.ReadFile(card)
	drifted := append(b, "a hand edit\n"...)
	if err := os.WriteFile(card, drifted, 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs := run(root, "--check")
	if code != ExitStale || out != "" || !strings.Contains(errs, "quickref/logic.md") || !strings.Contains(errs, "stale") {
		t.Fatalf("exit %d out %q err %q, want ExitStale naming quickref/logic.md", code, out, errs)
	}
	if now, _ := os.ReadFile(card); string(now) != string(drifted) {
		t.Error("--check rewrote the card")
	}
	if code, _, _ := run(root); code != ExitOK {
		t.Fatalf("regenerate: exit %d", code)
	}
	if code, _, errs := run(root, "--check"); code != ExitOK {
		t.Fatalf("after regenerating: exit %d %s", code, errs)
	}
}

func TestCheckFailsOnAMissingOrAnUnknownCard(t *testing.T) {
	root := kitRoot(t)
	if code, _, errs := run(root, "--check"); code != ExitStale || !strings.Contains(errs, "quickref/dashboard.md") {
		t.Fatalf("no cards: exit %d err %q", code, errs)
	}
	run(root)
	if err := os.WriteFile(filepath.Join(root, "quickref", "stray.md"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run(root, "--check"); code != ExitStale || !strings.Contains(errs, "quickref/stray.md") {
		t.Fatalf("stray card: exit %d err %q", code, errs)
	}
}

func TestUsageAndEnvErrors(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Main([]string{"--bogus"}, cli.Stdio{Out: &out, Err: &errb}); code != ExitEnv || !strings.Contains(errb.String(), "usage: quickref") {
		t.Errorf("bad flag: exit %d err %q", code, errb.String())
	}
	errb.Reset()
	if code := Main([]string{t.TempDir()}, cli.Stdio{Out: &out, Err: &errb}); code != ExitEnv || errb.Len() == 0 {
		t.Errorf("a root with no BUILD-LOOP.md: exit %d err %q", code, errb.String())
	}
}

// TestCommittedCardsAreCurrent is the CI gate: the cards under build-n4-module-kit/quickref equal a fresh generation.
func TestCommittedCardsAreCurrent(t *testing.T) {
	kitRoot(t) // the cached generation of the real kit stands in for a second one
	var out, errb bytes.Buffer
	if code := Main([]string{"--check", realKit}, cli.Stdio{Out: &out, Err: &errb}); code != ExitOK {
		t.Fatalf("exit %d: %s (regenerate: cd go && go run ./cmd/quickref)", code, errb.String())
	}
}
