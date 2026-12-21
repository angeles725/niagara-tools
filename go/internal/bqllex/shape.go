package bqllex

import (
	"regexp"
	"strings"
)

// use is how a text reaches BQL, which decides how much of its shape can be judged.
type use struct {
	ord    bool // behind "bql:", so certainly a query
	whole  bool // the text is the whole query: nothing can be added to it
	prefix bool // the argument of a builder: more text follows it
	sql    bool // the file imports java.sql, so a bare select may be SQL
}

var (
	bqlWord = regexp.MustCompile(`'[^']*'|"[^"]*"|[(),]|[=!<>]+|[^\s'"(),=!<>]+|['"]`)
	name    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	// listed is a projection prose does not write: "*" or a comma list of terms.
	listed = regexp.MustCompile(`(?is)^select\s+(?:top\s+\d+\s+)?(?:\*|` + term + `(?:\s*,\s*` + term + `)+)\s+from\s`)
)

const term = `[\w.:$]+(?:\([^()]*\))?(?:\s+as\s+(?:'[^']*'|\w+))?`

var dangling = map[string]bool{"where": true, "and": true, "or": true, "not": true, "from": true, "select": true,
	"like": true, "in": true, ",": true, "=": true, "!=": true, "<": true, ">": true, "<=": true, ">=": true}

// extentWords are the words that are no extent name after "from".
var extentWords = map[string]bool{"where": true, "order": true, "having": true, "stop": true, "from": true,
	"select": true, "openalarms": true, "ackpendingalarms": true}

// shapeError is what the tokenizer cannot see: a from extent that is a plain name, or a query that ends too early.
// It answers "" whenever the text may be a sketch, a template, prose or a part of a longer query.
func shapeError(q string, u use) string {
	if m := ordQuery.FindStringSubmatch(q); m != nil { // --query may be a whole ORD
		q, u.ord = cutOrd(m[1]), true
	}
	if holder.MatchString(q) || !(u.ord || u.whole || listed.MatchString(q) && !u.sql) {
		return ""
	}
	w := bqlWord.FindAllString(q, -1)
	for i := 0; i+1 < len(w); i++ {
		n := w[i+1]
		if !strings.EqualFold(w[i], "from") || !name.MatchString(n) || extentWords[strings.ToLower(n)] {
			continue
		}
		if i+2 < len(w) && strings.HasPrefix(w[i+2], ":") || u.prefix && i+2 == len(w) {
			continue
		}
		return "from " + n + ": not a BQL extent: write module:Type (e.g. control:NumericPoint), " +
			"a history path /station/history, openAlarms or ackPendingAlarms"
	}
	if !u.whole || len(w) == 0 {
		return ""
	}
	last := strings.ToLower(w[len(w)-1])
	if last == "by" && len(w) > 1 && strings.EqualFold(w[len(w)-2], "order") {
		last = "order by"
	} else if !dangling[last] || last == "in" && len(w) > 1 && strings.EqualFold(w[len(w)-2], "by") { // a slot
		return ""
	}
	return `incomplete query: nothing follows "` + last + `"`
}
