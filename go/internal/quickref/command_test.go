package quickref

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

func run(root string, args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := Main(append(args, root), cli.Stdio{Out: &out, Err: &errb})
	return code, out.String(), errb.String()
}

func TestWriteThenCheckPasses(t *testing.T) {
	root := miniKit(t)
	if code, out, errs := run(root); code != ExitOK || !strings.Contains(out, "wrote 9 cards") || errs != "" {
		t.Fatalf("write: exit %d out %q err %q", code, out, errs)
	}
	if code, out, errs := run(root, "--check"); code != ExitOK || errs != "" || !strings.Contains(out, "current") {
		t.Fatalf("check: exit %d out %q err %q", code, out, errs)
	}
}

func TestCheckFailsOnADriftedCardAndWritesNothing(t *testing.T) {
	root := miniKit(t)
	run(root)
	card := filepath.Join(root, "quickref", "logic.md")
	b, _ := os.ReadFile(card)
	drifted := append(b, "a hand edit\n"...)
	if err := os.WriteFile(card, drifted, 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs := run(root, "--check")
	if code != ExitStale || out != "" || !strings.Contains(errs, "quickref/logic.md is stale") ||
		!strings.Contains(errs, "regenerate: bash build-n4-module-kit/toolbelt/gen-quickref.sh") {
		t.Fatalf("exit %d out %q err %q, want ExitStale naming the card and the regenerate command", code, out, errs)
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

// TestACardMovesWhenAGuideDoes is why the drift is advisory: a change to one guide stales the cards of its kind.
func TestACardMovesWhenAGuideDoes(t *testing.T) {
	root := miniKit(t)
	run(root)
	guide := filepath.Join(root, "types", "driver-authoring.md")
	if err := os.WriteFile(guide, []byte("`lint-driver-only.sh` `lint-ui-write.sh`\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errs := run(root, "--check")
	if code != ExitStale || !strings.Contains(errs, "quickref/driver.md is stale") || strings.Contains(errs, "dashboard.md") {
		t.Fatalf("exit %d err %q, want only the driver card stale", code, errs)
	}
}

func TestCheckFailsOnAMissingOrAnUnknownCard(t *testing.T) {
	root := miniKit(t)
	if code, _, errs := run(root, "--check"); code != ExitStale || !strings.Contains(errs, "quickref/dashboard.md is missing") {
		t.Fatalf("no cards: exit %d err %q", code, errs)
	}
	run(root)
	if err := os.WriteFile(filepath.Join(root, "quickref", "stray.md"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run(root, "--check"); code != ExitStale || !strings.Contains(errs, "quickref/stray.md has no module kind") {
		t.Fatalf("stray card: exit %d err %q", code, errs)
	}
}

func TestTheDefaultRootIsTheLauncherOne(t *testing.T) {
	root := miniKit(t)
	var out, errb bytes.Buffer
	s := cli.Stdio{Out: &out, Err: &errb, Getenv: func(n string) string {
		if n == DefaultRootEnv {
			return root
		}
		return ""
	}}
	if code := Main(nil, s); code != ExitOK {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if _, err := os.Stat(root + "/quickref/wb.md"); err != nil {
		t.Error("the cards are not under the default root")
	}
}

func TestUsageAndEnvErrors(t *testing.T) {
	var out, errb bytes.Buffer
	for _, args := range [][]string{{"--bogus"}, {"a", "b"}} {
		errb.Reset()
		if code := Main(args, cli.Stdio{Out: &out, Err: &errb}); code != ExitUsage || !strings.Contains(errb.String(), "usage: quickref") {
			t.Errorf("%v: exit %d err %q", args, code, errb.String())
		}
	}
	errb.Reset()
	if code := Main([]string{t.TempDir()}, cli.Stdio{Out: &out, Err: &errb}); code != ExitEnv || errb.Len() == 0 {
		t.Errorf("a root with no BUILD-LOOP.md: exit %d err %q", code, errb.String())
	}
}
