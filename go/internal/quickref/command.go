package quickref

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/angeles725/niagara-tools/go/internal/atomicfile"
	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// Exit codes of quickref (the generators' contract).
const (
	ExitOK    = 0 // cards written, or every committed card is current under --check
	ExitStale = 1 // --check: a card is missing, differs from a fresh generation or has no kind
	ExitUsage = 2 // a wrong command line; nothing written
	ExitEnv   = 3 // an environment error (no BUILD-LOOP.md or toolbelt/, an unwritable card); nothing written
)

// DefaultRootEnv names the kit root used when no <kit-root> argument is given; toolbelt/gen-quickref.sh exports it as
// its own ../ directory. Without it the root is build-n4-module-kit under the working directory.
const DefaultRootEnv = "QUICKREF_DEFAULT_ROOT"

const usage = "usage: quickref [--check] [<kit-root>]  (default root: $" + DefaultRootEnv + ", else build-n4-module-kit)\n"

// Main implements `quickref [--check] [<kit-root>]`: it writes <kit-root>/quickref/<kind>.md for every kind, or with
// --check writes nothing and lists each card that is missing, stale or has no kind.
func Main(args []string, s cli.Stdio) int {
	check, root, given := false, s.Env(DefaultRootEnv), false
	if root == "" {
		root = "build-n4-module-kit"
	}
	for _, a := range args {
		switch {
		case a == "--check":
			check = true
		case a == "" || a[0] == '-' || given:
			fmt.Fprint(s.Err, usage)
			return ExitUsage
		default:
			root, given = a, true
		}
	}
	cards, err := Generate(root)
	if err != nil {
		fmt.Fprintf(s.Err, "quickref: %v\n", err)
		return ExitEnv
	}
	if check {
		return checkCards(root, cards, s)
	}
	if err := os.MkdirAll(filepath.Join(root, "quickref"), 0o755); err != nil {
		fmt.Fprintf(s.Err, "quickref: %v\n", err)
		return ExitEnv
	}
	for _, k := range sortedKinds(cards) {
		path := filepath.Join(root, "quickref", k+".md")
		if err := atomicfile.Write(path, []byte(cards[k])); err != nil {
			fmt.Fprintf(s.Err, "quickref: cannot write %s: %v\n", path, err)
			return ExitEnv
		}
	}
	fmt.Fprintf(s.Out, "quickref: wrote %d cards under %s/quickref\n", len(cards), root)
	return ExitOK
}

func sortedKinds(cards map[string]string) []string {
	var out []string
	for k := range cards {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// checkCards compares the committed cards of root with cards; every difference is one line on stderr.
func checkCards(root string, cards map[string]string, s cli.Stdio) int {
	stale := 0
	for _, k := range sortedKinds(cards) {
		got, err := os.ReadFile(filepath.Join(root, "quickref", k+".md"))
		switch {
		case err != nil:
			fmt.Fprintf(s.Err, "quickref: quickref/%s.md is missing\n", k)
		case string(got) != cards[k]:
			fmt.Fprintf(s.Err, "quickref: quickref/%s.md is stale: it differs from a fresh generation\n", k)
		default:
			continue
		}
		stale++
	}
	files, _ := filepath.Glob(filepath.Join(root, "quickref", "*.md"))
	for _, f := range files {
		base := filepath.Base(f)
		if _, ok := cards[base[:len(base)-3]]; !ok {
			fmt.Fprintf(s.Err, "quickref: quickref/%s has no module kind\n", base)
			stale++
		}
	}
	if stale > 0 {
		fmt.Fprintf(s.Err, "quickref: %d card(s) out of date; regenerate: bash build-n4-module-kit/toolbelt/gen-quickref.sh\n", stale)
		return ExitStale
	}
	fmt.Fprintf(s.Out, "quickref: the %d cards under %s/quickref are current\n", len(cards), root)
	return ExitOK
}
