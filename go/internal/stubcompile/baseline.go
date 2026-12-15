package stubcompile

import (
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
)

// Baseline maps the key of a unit that fails today to the reason; a failure outside it is new and fails the gate.
type Baseline map[string]string

const baselineHead = `# stub-compile baseline: the template sources, fixture sources and guide snippets that do not
# compile against the stubs today, each with why. A failure NOT listed here fails the gate; an entry that
# compiles now is reported as stale (remove it). Regenerate with: stub-compile --update-baseline (review the
# diff: a new entry is a new debt).
# Format: <key> | <reason>   key = file:<repo path> or snippet:<guide path>:<hash of the snippet text>
`

// ReadBaseline reads the file; a missing file is an empty baseline.
func ReadBaseline(path string) (Baseline, error) {
	b := Baseline{}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return b, nil
	}
	if err != nil {
		return nil, err
	}
	for _, l := range strings.Split(string(data), "\n") {
		if l = strings.TrimSpace(l); l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		key, reason, ok := strings.Cut(l, " | ")
		if !ok || strings.TrimSpace(reason) == "" {
			return nil, fmt.Errorf("%s: %q: want `<key> | <reason>`", path, l)
		}
		b[strings.TrimSpace(key)] = strings.TrimSpace(reason)
	}
	return b, nil
}

// msgSep joins the messages of one entry; a unit's reason is every distinct javac message it gave.
const msgSep = " || "

// Fresh returns the messages of a failing unit the baseline does not know: all of them when the unit has no entry,
// the ones its entry lacks when it has one, none when the entry covers it.
func (b Baseline) Fresh(id string, msgs []string) (fresh []string, known bool) {
	old, known := b[id]
	for _, m := range msgs {
		if !known || !slices.Contains(strings.Split(old, msgSep), m) {
			fresh = append(fresh, m)
		}
	}
	return fresh, known
}

// Write stores the baseline sorted by key.
func (b Baseline) Write(path string) error {
	keys := make([]string, 0, len(b))
	for k := range b {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var sb strings.Builder
	sb.WriteString(baselineHead)
	for _, k := range keys {
		sb.WriteString(k + " | " + b[k] + "\n")
	}
	return os.WriteFile(path, []byte(sb.String()), 0o644)
}
