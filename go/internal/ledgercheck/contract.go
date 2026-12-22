package ledgercheck

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// contract is what the template fixes for every client ledger.
type contract struct {
	sections []string // the template's `## ` headings, in order
	header   []string // the Versions table header cells
	statuses []string // the Status vocabulary
	sample   []string // the template's sample Versions row, whose <...> cells are placeholders
	legacy   []string // the header of a ledger without the optional Niagara column (nil: the template has none)
	legacyS  []string // the sample row of such a ledger
}

var (
	placeholder = regexp.MustCompile(`^<[^<>|]+>$`)
	backticked  = regexp.MustCompile("`([^`]+)`")
	isoDate     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

// readContract reads the template's sections, Versions header and Status vocabulary.
func readContract(path string) (contract, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return contract{}, fmt.Errorf("cannot read template %s: %v", path, err)
	}
	text := string(b)
	lines := strings.Split(text, "\n")
	var c contract
	for _, l := range lines {
		if strings.HasPrefix(l, "## ") {
			c.sections = append(c.sections, strings.TrimSpace(l))
		}
	}
	if at := tableAfter(lines, "## Versions"); at >= 0 {
		c.header = cells(lines[at])
	}
	if len(c.header) == 0 {
		return contract{}, errors.New("template has no Versions table: " + path)
	}
	for _, r := range versionRows(lines) {
		if sameCells(cells(lines[r]), c.header) || separator(cells(lines[r])) {
			continue
		}
		c.sample = cells(lines[r])
		break
	}
	c.legacy, c.legacyS = withoutNiagara(c.header, c.sample)
	const lead = "`Status` is one of"
	if i := strings.Index(text, lead); i >= 0 {
		rest := text[i+len(lead):]
		if end := strings.Index(rest, "."); end >= 0 {
			for _, m := range backticked.FindAllStringSubmatch(rest[:end], -1) {
				c.statuses = append(c.statuses, m[1])
			}
		}
	}
	if len(c.statuses) == 0 {
		return contract{}, errors.New("template has no \"`Status` is one of\" sentence: " + path)
	}
	return c, nil
}
