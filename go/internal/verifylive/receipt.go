package verifylive

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/atomicfile"
	"github.com/angeles725/niagara-tools/go/internal/buildstatefields"
)

// ReceiptKey is the optional envelope field the receipt is written into (BUILD-STATE.src.md § How to read).
const ReceiptKey = "live_verify"

const maxSummary = 200

// receiptLine is `live_verify: <ts> <station> ok|fail <summary>`; the summary is one line without `#`, which every
// envelope reader takes for a comment.
func receiptLine(ts, station string, ok bool, summary string) string {
	word := "fail"
	if ok {
		word = "ok"
	}
	if s := oneLine(summary); len(s) > maxSummary {
		summary = s[:maxSummary-3] + "..."
	} else {
		summary = s
	}
	return fmt.Sprintf("%s: %s %s %s %s", ReceiptKey, ts, station, word, summary)
}

// summarize is the receipt's summary of the rows: what passed, or what failed.
func summarize(rows []result) (ok bool, summary string) {
	var failed []string
	counts := map[string]int{}
	for _, r := range rows {
		counts[r.status]++
		if r.status == fail {
			failed = append(failed, r.name+": "+r.detail)
		}
	}
	if len(failed) > 0 {
		return false, strings.Join(failed, "; ")
	}
	summary = fmt.Sprintf("%d checks passed", counts[pass])
	if counts[skip] > 0 {
		summary += fmt.Sprintf(", %d skipped", counts[skip])
	}
	return true, summary
}

const errNoEnvelope = "no build-state.v1 envelope names module %s"

// recordFile is the file the receipt goes into: --build-state, else <module root>/BUILD-STATE.md.
func (o *options) recordFile() string {
	if o.buildState != "" {
		return o.buildState
	}
	root := o.root
	if root == "" {
		root = "."
	}
	return filepath.Join(root, "BUILD-STATE.md")
}

// writeReceipt puts line into the envelope of module in file: a live_verify line there is replaced in place, else the
// line goes before the envelope's closing marker. The file must exist and hold exactly one envelope of the module;
// any other byte is kept.
func writeReceipt(file, module, line string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	out, err := withReceipt(string(data), module, line)
	if err != nil {
		return err
	}
	return atomicfile.Write(file, []byte(out))
}

func withReceipt(text, module, line string) (string, error) {
	lines := strings.SplitAfter(text, "\n")
	var mine [][2]int // the open and close line of each envelope of the module
	open := -1
	for i, ln := range lines {
		switch strings.TrimRight(ln, "\r\n") {
		case buildstatefields.OpenMarker:
			open = i
		case buildstatefields.CloseMarker:
			if open >= 0 && inEnvelope(lines[open+1:i], module) {
				mine = append(mine, [2]int{open, i})
			}
			open = -1
		}
	}
	switch len(mine) {
	case 0:
		return "", fmt.Errorf(errNoEnvelope, module)
	case 1:
	default:
		return "", fmt.Errorf("module %s has %d build-state.v1 envelopes: keep one", module, len(mine))
	}
	first, last := mine[0][0], mine[0][1]
	var have []int
	for i := first + 1; i < last; i++ {
		if strings.HasPrefix(lines[i], ReceiptKey+":") {
			have = append(have, i)
		}
	}
	switch {
	case len(have) > 1:
		return "", fmt.Errorf("the envelope of %s gives %s twice", module, ReceiptKey)
	case len(have) == 1:
		lines[have[0]] = line + eolOf(lines[have[0]], "\n")
	default:
		eol := eolOf(lines[last], eolOf(lines[last-1], "\n")) // the marker's own, else the line before it
		lines[last] = line + eol + lines[last]
	}
	return strings.Join(lines, ""), nil
}

func eolOf(line, def string) string {
	if strings.HasSuffix(line, "\r\n") {
		return "\r\n"
	}
	if strings.HasSuffix(line, "\n") {
		return "\n"
	}
	return def
}

// inEnvelope is true when the body lines hold `module: <module>` at column 0.
func inEnvelope(body []string, module string) bool {
	for _, ln := range body {
		key, val, ok := strings.Cut(strings.TrimRight(ln, "\r\n"), ":")
		if i := strings.IndexByte(val, '#'); i >= 0 {
			val = val[:i]
		}
		if ok && key == "module" && strings.TrimSpace(val) == module {
			return true
		}
	}
	return false
}
