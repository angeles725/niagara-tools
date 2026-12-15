package citeresolve

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/citeparse"
)

// CorrectedBlock is the WARN of a live card that cites a corpus block carrying a "Corrected by" note: the
// cited place exists, but the corpus has since corrected a claim of that block, and the card may still teach the
// old one. It is a finding, so --strict fails on it; a baseline entry (cite-corrected-baseline.txt) accepts one.
const CorrectedBlock Status = "CORRECTED_BLOCK"

// baselineFile sits in the kit root: one `<card relative to the kit> <cited block> <correcting block>` per line,
// `#` starts a comment. A baselined correction is accepted, never silent: its row stays RESOLVED and names it.
const baselineFile = "cite-corrected-baseline.txt"

// correction is one correcting block named by one "Corrected by" note, at its line of the cited block.
type correction struct {
	line int
	by   string
	date string // "" when the note carries none
}

var (
	// noteRe is the corpus note `> **Corrected by B1509 (2026-12-14):** …`; the block list may hold several
	// blocks (`B8/B9`, `B10, B11`, `B10 and B11`) and the date is optional. The older `CORRECTED by [B272]`,
	// `§14 corrected by B996` and prose mentions are other forms and no note of this format.
	noteRe = regexp.MustCompile(`^>\s*\*\*Corrected by\s+(B\d+(?:\s*(?:/|,|and)\s*B\d+)*)` +
		`\s*(?:\((\d{4}-\d{2}-\d{2})\))?`)
	blockRe = regexp.MustCompile(`B\d+`)
)

// parseCorrections returns every correcting block of every note in lines, in file order.
func parseCorrections(lines []string) []correction {
	var out []correction
	for i, l := range lines {
		if m := noteRe.FindStringSubmatch(l); m != nil {
			for _, b := range blockRe.FindAllString(m[1], -1) {
				out = append(out, correction{i + 1, b, m[2]})
			}
		}
	}
	return out
}

// flagCorrected turns each RESOLVED corpus cite of a live card whose block holds a "Corrected by" note into a
// CORRECTED_BLOCK row, unless the card also cites every correcting block or the baseline accepts it. A history
// card records what was true when written, so it is never flagged.
func flagCorrected(e *Engine, rows []Row) []Row {
	cited := map[string]map[string]bool{}
	for _, r := range rows {
		if r.Kind == string(citeparse.Corpus) {
			if cited[r.Card] == nil {
				cited[r.Card] = map[string]bool{}
			}
			cited[r.Card][r.Target] = true
		}
	}
	base, berr := e.loadBaseline()
	for i, r := range rows {
		if r.Kind != string(citeparse.Corpus) || r.Status != Resolved || r.Scope != Live {
			continue
		}
		file := filepath.Join(e.roots.Research, "niagara-mental-model-bloque"+strings.TrimPrefix(r.Target, "B")+".md")
		lines, err := e.fs.lines(file)
		if err != nil {
			rows[i].Status, rows[i].Detail = ToolError, err.Error()
			continue
		}
		open, accepted := e.uncited(parseCorrections(lines), cited[r.Card], base, r.Card, r.Target)
		switch {
		case berr != nil && len(open) > 0:
			rows[i].Status, rows[i].Detail = ToolError, berr.Error()
		case len(open) > 0:
			rows[i].Status, rows[i].Detail = CorrectedBlock, correctedDetail(r, filepath.Base(file), open)
		case len(accepted) > 0:
			rows[i].Detail += " [corrected by " + listBlocks(accepted) + ", baselined in " + baselineFile + "]"
		}
	}
	return rows
}

// uncited splits the corrections of the block cited on card: those whose correcting block the card does not cite
// and the baseline does not accept (open), and those only the baseline accepts.
func (e *Engine) uncited(all []correction, cited, base map[string]bool, card, block string) (open, ok []correction) {
	rel := e.baselineCard(card)
	for _, c := range all {
		switch {
		case cited[c.by]:
		case base[rel+" "+block+" "+c.by]:
			ok = append(ok, c)
		default:
			open = append(open, c)
		}
	}
	return open, ok
}

func correctedDetail(r Row, file string, open []correction) string {
	var lines []string
	for _, c := range open {
		lines = append(lines, strconv.Itoa(c.line))
	}
	notes := "note at line " + lines[0]
	if len(lines) > 1 {
		notes = "notes at lines " + strings.Join(lines, ", ")
	}
	return fmt.Sprintf("%s corrected by %s, %s of %s; re-read this claim, or cite %s on this card; was %s: %s",
		r.Target, listBlocks(open), notes, file, strings.Join(blocksOf(open), ", "), r.Status, strings.TrimSpace(r.Detail))
}

// blocksOf is the distinct correcting blocks of cs, in order of first mention.
func blocksOf(cs []correction) []string {
	var out []string
	seen := map[string]bool{}
	for _, c := range cs {
		if !seen[c.by] {
			seen[c.by] = true
			out = append(out, c.by)
		}
	}
	return out
}

// listBlocks renders each distinct correcting block with the date of its first note: `B1509 (2026-12-14), B1510`.
func listBlocks(cs []correction) string {
	var parts []string
	seen := map[string]bool{}
	for _, c := range cs {
		if seen[c.by] {
			continue
		}
		seen[c.by] = true
		part := c.by
		if c.date != "" {
			part += " (" + c.date + ")"
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, ", ")
}

// baselineCard is card relative to the kit root, with `/` separators; the card as given when it is not under it.
func (e *Engine) baselineCard(card string) string {
	abs, _ := filepath.Abs(card)
	kit, _ := filepath.Abs(e.roots.Kit)
	if rel, err := filepath.Rel(kit, abs); err == nil && !strings.HasPrefix(rel, "..") {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(card)
}

// loadBaseline reads the kit's baseline; a missing file is an empty baseline, an unreadable one an error.
func (e *Engine) loadBaseline() (map[string]bool, error) {
	lines, err := e.fs.lines(filepath.Join(e.roots.Kit, baselineFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	base := map[string]bool{}
	for _, l := range lines {
		if f := strings.Fields(l); len(f) == 3 && !strings.HasPrefix(f[0], "#") {
			base[strings.Join(f, " ")] = true
		}
	}
	return base, nil
}
