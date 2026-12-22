package buildstatefields

import (
	"fmt"
	"os"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/buildstate"
	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/gen"
	"github.com/angeles725/niagara-tools/go/internal/retroindex"
)

// freshness checks a GENERATED INDEX and a GENERATED BUILD-STATE file (line 1 = gen.GeneratedLine)
// against what the kit at <retros-dir>/.. generates now, in process. The generated files are not
// committed, so the callers (CI, .githooks/pre-push) pass fresh `kit-state` output from a temp dir:
// either file may live anywhere. A hand-written file (test fixtures) skips its check, except in a kit with
// a ledger.d/ (the generated model): it takes neither a hand-written BUILD-STATE file nor a hand-written
// INDEX, since either would skip its freshness check.
func freshness(state, retrodir, index, indexText string, s cli.Stdio) (string, int) {
	root := abs(retrodir + "/..")
	ledgerKit := gen.IsDir(root + "/ledger.d")
	// 3. generated INDEX freshness. A generator's diagnostics are sweep output; its result is compared here.
	// Mutation: GRI-sweep -- skipping the freshness call lets a deltas/module header drift pass the gate
	// Mutation: GRI-hand -- accepting a hand-written INDEX in a ledger.d/ kit skips this check unseen
	switch generated := strings.HasPrefix(indexText, gen.GeneratedLine); {
	case !generated && ledgerKit:
		return "a ledger.d/ kit takes the GENERATED INDEX (toolbelt/kit-state.sh retro-index), not " + index, ExitFail
	case generated:
		want, code := retroindex.Generate(root, s.Err)
		if code != ExitOK {
			return "the retro headers under " + retrodir + " do not generate an INDEX", ExitFail
		}
		if strings.TrimRight(indexText, "\n") != strings.TrimRight(want, "\n") {
			return index + " is stale vs the retro headers; regenerate it with toolbelt/kit-state.sh retro-index", ExitFail
		}
	}

	// 4. generated kit ledger freshness.
	// Mutation: GBS-sweep -- skipping this call lets a fragment land without its regenerated BUILD-STATE.md
	text, err := os.ReadFile(state)
	if err != nil {
		return fmt.Sprintf("cannot read BUILD-STATE file: %s: %v", state, err), ExitEnv
	}
	switch generated := strings.HasPrefix(string(text), gen.GeneratedLine); {
	case generated:
		want, code := buildstate.Generate(root, s.Err)
		if code != ExitOK {
			return "ledger.d/ and " + buildstate.SourceName + " under " + root + " do not generate a BUILD-STATE.md", ExitFail
		}
		if string(text) != want {
			return state + " is stale vs ledger.d/ and " + buildstate.SourceName + "; regenerate it with toolbelt/kit-state.sh build-state", ExitFail
		}
	case ledgerKit:
		return "a ledger.d/ kit takes the GENERATED BUILD-STATE.md (toolbelt/kit-state.sh build-state), not " + state, ExitFail
	}
	return "", ExitOK
}
