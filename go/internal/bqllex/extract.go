// Package bqllex checks BQL query strings with the lexer the Niagara install ships, com.tridium.bql.compiler.
// BqlTokenizer, on a bare JVM (no station), issue #1556. It reads the queries out of Java and JavaScript string
// literals, bql: ORDs in .bog and .px files, and the code of markdown guides (extract*.go), runs them all through
// one JVM (helper.go) and prints one OK or FAIL row per query. The lexer finds an unterminated string or a stray
// symbol; shape.go adds a from name with no module prefix and a query that ends too early. It is no parser: a wrong
// slot name or a bad expression are not found.
package bqllex

import (
	"path/filepath"
	"regexp"
	"strings"
)

// Query is one BQL text found in a file: the text after "bql:", and the 1-based line its literal starts on. Shape is
// the shape error the tokenizer cannot see (shape.go), or "".
type Query struct {
	File  string
	Line  int
	Text  string
	Shape string
}

// Found is what one file holds: the queries it spells out, and how many it builds at run time (a literal added to
// a variable or a JavaScript ${} substitution), which are counted and never guessed.
type Found struct {
	Queries []Query
	Dynamic int
}

var (
	ordQuery  = regexp.MustCompile(`(?is)(?:^|\|)\s*bql:\s*(select\b.*)$`)
	bareQuery = regexp.MustCompile(`(?is)^\s*(select\s.*\bfrom\b.*)$`)
)

// queryOf is the BQL a literal's text holds: what follows a "bql:" at its start or after a "|" when that is a
// select (prose such as "expected a bql: prefix" is no query), or, with bareOK, a text that is itself a select
// with a from. ok is false for any other text.
func queryOf(text string, bareOK bool) (string, bool) {
	if m := ordQuery.FindStringSubmatch(text); m != nil {
		return strings.TrimSpace(cutOrd(m[1])), true
	}
	if bareOK {
		if m := bareQuery.FindStringSubmatch(text); m != nil {
			return strings.TrimSpace(m[1]), true
		}
	}
	return "", false
}

// cutOrd is the query without the ORD that follows it: everything from the first "|" outside a quoted string
// ("bql:select ... |view:file:ITableToCsv" is a query piped into a view).
func cutOrd(q string) string {
	var quote rune
	for i, c := range q {
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '|':
			return q[:i]
		}
	}
	return q
}

// namesBql is whether a source file speaks of BQL at all, the condition for reading a bare select literal as a query
// (a SQL string in a file that never says bql is not one).
func namesBql(src string) bool { return strings.Contains(strings.ToLower(src), "bql") }

// Extract reads the queries of one file, by its extension: .java and .js (not .min.js) literals, .bog and .px
// attributes, .md code. Any other file holds none.
func Extract(path string, data []byte) Found {
	src := string(data)
	switch name := strings.ToLower(filepath.Base(path)); {
	case strings.HasSuffix(name, ".java"):
		return fromJava(path, src, 0)
	case strings.HasSuffix(name, ".min.js"):
		return Found{}
	case strings.HasSuffix(name, ".js"):
		return fromJS(path, src, 0)
	case strings.HasSuffix(name, ".bog"), strings.HasSuffix(name, ".px"):
		return fromXML(path, data)
	case strings.HasSuffix(name, ".md"):
		return fromMarkdown(path, src)
	}
	return Found{}
}

// Wanted is whether Extract reads a file of this name (the walker lists only these).
func Wanted(name string) bool {
	n := strings.ToLower(name)
	if strings.HasSuffix(n, ".min.js") {
		return false
	}
	for _, e := range []string{".java", ".js", ".bog", ".px", ".md"} {
		if strings.HasSuffix(n, e) {
			return true
		}
	}
	return false
}
