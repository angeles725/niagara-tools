package indexed

import (
	"bytes"
	"errors"
	"os"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// Scan runs check over every file of sel under root and returns the findings with their Path set. A root with none is
// lint.ErrEmptyRoot. A file that cannot be read or parsed fails the scan closed (the first such error is returned)
// after the other files were read.
func Scan(root string, sel lint.Selection, check func(*javasrc.File) ([]lint.Finding, error)) ([]lint.Finding, error) {
	paths, err := lint.Walk(root, sel)
	if err != nil {
		return nil, errors.New("cannot list every file under " + root + ": " + err.Error())
	}
	if len(paths) == 0 {
		return nil, lint.ErrEmptyRoot
	}
	var out []lint.Finding
	var first error
	for _, path := range paths {
		fds, err := scanFile(path, check)
		for _, fd := range fds {
			fd.Path = path
			out = append(out, fd)
		}
		if err != nil && first == nil {
			first = err
		}
	}
	return out, first
}

func scanFile(path string, check func(*javasrc.File) ([]lint.Finding, error)) ([]lint.Finding, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("cannot scan " + path + ": " + err.Error())
	}
	lines, _ := javasrc.Lines(bytes.NewReader(data))
	return check(javasrc.NewFile(path, lines))
}

// Nearest is up to three of names within two edits of word, or equal to it ignoring case, or (at four letters or
// more) one that contains the other; closest first, then by name.
func Nearest(word string, names []string) []string {
	type cand struct {
		name string
		d    int
	}
	var cs []cand
	low := strings.ToLower(word)
	for _, name := range names {
		lname := strings.ToLower(name)
		d := distance(low, lname)
		if d > 2 && len(low) >= 4 && len(name) >= 4 && (strings.Contains(lname, low) || strings.Contains(low, lname)) {
			d = 2
		}
		if d <= 2 {
			cs = append(cs, cand{name, d})
		}
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].d < cs[j].d || cs[i].d == cs[j].d && cs[i].name < cs[j].name })
	var out []string
	for i := 0; i < len(cs) && i < 3; i++ {
		out = append(out, cs[i].name)
	}
	return out
}

// distance is the Levenshtein distance of a and b.
func distance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}
