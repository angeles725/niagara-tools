// Package skillfm is the strict read of a skill card's YAML frontmatter. The harness parses the frontmatter of
// every skill/SKILL.md and skill/prompt.md with a strict YAML parser and warns on every start when a card does not
// parse (#1171: a double-quoted description continued at column 0); no CI step parsed it, so nothing noticed (#1175).
//
// The module has no YAML library (go.mod requires nothing), so Check is a decoder for the subset the cards use:
// a block mapping whose values are plain, single- or double-quoted scalars, `>` / `|` block scalars, flow
// collections on one or more lines, and one level of nested mapping or sequence. It refuses what a strict parser
// refuses in that subset (an unclosed quote, a continuation line at the key's column, text after a closing quote,
// `: ` inside a plain scalar, a tab in indentation, a duplicate key) and then requires `description` (and `name`
// of a SKILL.md). A construct outside the subset that is valid YAML (anchors, tags, a non-mapping document) is
// accepted unread, never refused.
package skillfm

import (
	"fmt"
	"regexp"
	"strings"
)

// Problem is one thing wrong with a card's frontmatter; Line is the 1-based line of the file.
type Problem struct {
	Line int
	Msg  string
}

var blockHeader = regexp.MustCompile(`^[|>][+-]?[1-9]?[+-]?[ \t]*(#.*)?$`)

// parser reads the lines between the two --- lines; first is the file line number of lines[0].
type parser struct {
	lines []string
	first int
}

func (p *parser) lineNo(i int) int { return p.first + i }

func (p *parser) fail(i int, format string, a ...any) []Problem {
	return []Problem{{Line: p.lineNo(i), Msg: fmt.Sprintf(format, a...)}}
}

func indentOf(s string) int { return len(s) - len(strings.TrimLeft(s, " ")) }

func blank(s string) bool {
	t := strings.TrimSpace(s)
	return t == "" || strings.HasPrefix(t, "#")
}

// Check returns the problems of the frontmatter of a card's text: at most one syntax problem (what follows it is
// not readable), else a missing description, and for a SKILL.md (needName) a missing name.
func Check(text string, needName bool) []Problem {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if lines[0] != "---" {
		return []Problem{{Line: 1, Msg: "no frontmatter: the file must start with a --- line"}}
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], " \t") == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return []Problem{{Line: 1, Msg: "frontmatter is not closed by a --- line"}}
	}
	p := &parser{lines: lines[1:end], first: 2}
	vals, keyLine, bad := p.mapping()
	if bad != nil {
		return bad
	}
	var out []Problem
	for _, k := range []string{"name", "description"} {
		if k == "name" && !needName {
			continue
		}
		if strings.TrimSpace(vals[k]) == "" {
			line := 1
			if l, ok := keyLine[k]; ok {
				line = l
			}
			out = append(out, Problem{Line: line, Msg: "missing " + k})
		}
	}
	return out
}

// mapping reads the document as a block mapping: the top-level values by key, the line of each key, or the first
// syntax problem.
func (p *parser) mapping() (vals map[string]string, keyLine map[string]int, bad []Problem) {
	vals, keyLine = map[string]string{}, map[string]int{}
	nested := false // the last top-level key had no value: indented entries below it belong to it
	for i := 0; i < len(p.lines); {
		line := p.lines[i]
		if blank(line) {
			i++
			continue
		}
		ind := indentOf(line)
		if strings.HasPrefix(line[ind:], "\t") {
			return nil, nil, p.fail(i, "tab in indentation")
		}
		if ind > 0 && !nested {
			return nil, nil, p.fail(i, "unexpected indented line: it follows a key that already has a value")
		}
		key, val, next, empty, bad := p.entry(i, ind)
		if bad != nil {
			return nil, nil, bad
		}
		if ind == 0 {
			if first, dup := keyLine[key]; dup {
				return nil, nil, p.fail(i, "duplicate key %q (first at line %d)", key, first)
			}
			vals[key], keyLine[key] = val, p.lineNo(i)
			nested = empty
		}
		i = next
	}
	return vals, keyLine, nil
}

// entry reads the `key: value` (or `- item`) entry that starts at line i, indented ind, and returns its key, its
// value, the index of the line after it, and whether it has no value (a nested block may follow).
func (p *parser) entry(i, ind int) (key, val string, next int, empty bool, bad []Problem) {
	content := p.lines[i][ind:]
	rest := ""
	switch {
	case ind > 0 && (content == "-" || strings.HasPrefix(content, "- ")):
		rest = strings.TrimSpace(strings.TrimPrefix(content, "-"))
	default:
		cut := strings.Index(content, ": ")
		if cut < 0 && strings.HasSuffix(content, ":") {
			cut = len(content) - 1
		}
		if cut <= 0 {
			return "", "", 0, false, p.fail(i, "not a `key: value` pair")
		}
		key = strings.Trim(strings.TrimSpace(content[:cut]), `"'`)
		rest = strings.TrimSpace(content[cut+1:])
	}
	if rest == "" || strings.HasPrefix(rest, "#") {
		return key, "", i + 1, true, nil
	}
	val, next, bad = p.value(i, ind, rest)
	return key, val, next, false, bad
}
