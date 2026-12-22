package foldaudit

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	// The token harvest of the bash tool: grep -ohE over every corpus file.
	tokenRe = regexp.MustCompile(`\[ev: retro ([A-Za-z0-9][A-Za-z0-9._-]*)`)
	// Every retro tag, [ev: ...] or [deferred: ...], for the alias check (#419).
	citeRe  = regexp.MustCompile(`\[(?:ev|deferred): retro ([A-Za-z0-9][A-Za-z0-9._-]*)`)
	deltaRe = regexp.MustCompile(`\[(?:ev|deferred): retro ([A-Za-z0-9][A-Za-z0-9._-]* Δ[A-Za-z]{0,2}[0-9]+)\]`)
	// INDEX row filters.
	datedRe = regexp.MustCompile(`[0-9]{4}-[0-9]{2}-[0-9]{2}[^|]*\.md`)
	fileRe  = regexp.MustCompile(`[A-Za-z0-9._-]+\.md`)
	stemRe  = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}-`)
)

// minToken is the length floor below which a harvested stem token never credits a row; it removes
// template placeholders such as [ev: retro X].
const minToken = 6

// harvest collects the citation tokens of the corpus: stem tokens for the stem check and, when
// enabled, "<stem> Δ<k>" entries from [ev: ...] and [deferred: ...] markers for the Δ check, plus
// every tag's file:line for the alias check.
type harvest struct {
	tokens   map[string]bool
	deltas   map[string]bool
	withDelt bool
	cites    []cite
}

// cite is one retro tag of the corpus, once per token per line.
type cite struct {
	path  string
	line  int
	token string
}

func newHarvest(withDeltas bool) *harvest {
	return &harvest{tokens: map[string]bool{}, deltas: map[string]bool{}, withDelt: withDeltas}
}

// harvestCorpus scans every *.md under root except INDEX.md, anything under a retros/ directory and a
// generated BUILD-STATE.md (one with a BUILD-STATE.src.md beside it: not committed, so a local copy may be
// stale, and its content is that source plus ledger.d/, both scanned), otherwise reproducing
// `find "$root" -name '*.md' ! -path '*/retros/*' ! -name INDEX.md`: symlinks are not
// descended (a symlinked root without a trailing slash yields nothing), symlinked files are read
// through, and unreadable entries are skipped silently.
func harvestCorpus(root string, withDeltas bool) *harvest {
	h := newHarvest(withDeltas)
	st, err := os.Lstat(root)
	if err != nil || !st.IsDir() {
		return h
	}
	walk(root, strings.HasSuffix(root, "/"), h)
	return h
}

func walk(dir string, slashed bool, h *harvest) {
	entries, _ := os.ReadDir(dir) // a partial listing is still scanned, as find does
	for _, e := range entries {
		p := dir + "/" + e.Name()
		if slashed {
			p = dir + e.Name()
		}
		if e.IsDir() {
			walk(p, false, h)
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(name, ".md") || name == "INDEX.md" || strings.Contains(p, "/retros/") {
			continue
		}
		// Mutation: F16 -- scanning the generated BUILD-STATE.md lets a stale local copy supply a citation
		if name == "BUILD-STATE.md" {
			if _, err := os.Stat(filepath.Join(filepath.Dir(p), "BUILD-STATE.src.md")); err == nil {
				continue
			}
		}
		if b, err := os.ReadFile(p); err == nil {
			h.add(p, b)
		}
	}
}
