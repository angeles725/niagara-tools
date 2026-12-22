package jssrc

// Whether a / starts a regex depends on the token before it: a keyword (not a property of that name), or,
// after ")" or "}", what the bracket opened. This is a lexer, not a parser, and these shapes are undecided:
// the "}" of a function or class expression, and of an object after ":" in a ternary directly in a block or
// outside any bracket, read as a block; a method named if, while, for or with in a class or object body reads as that
// statement's head; "of", "await" and "yield" used as variable names read as keywords.

// regexAfter are the keywords after which a / starts a regex.
var regexAfter = map[string]bool{"return": true, "typeof": true, "case": true, "do": true, "else": true,
	"in": true, "of": true, "new": true, "delete": true, "void": true, "throw": true, "instanceof": true,
	"yield": true, "await": true}

// headed are the statements whose ")" is followed by a statement, so a / there starts a regex.
var headed = map[string]bool{"if": true, "while": true, "for": true, "with": true}

// bracket is one (, [ or { still open; regex: a / after its closing bracket starts a regex.
type bracket struct {
	op    byte
	regex bool
}

// brackets are the brackets open in one run; first is the index of its first token in the scanner's out.
type brackets struct {
	open  []bracket
	first int
}

// track records op, met before it is emitted.
func (s *scanner) track(b *brackets, op string) {
	switch op {
	case "(":
		b.open = append(b.open, bracket{'(', s.opensHead(b.first)})
	case "[":
		b.open = append(b.open, bracket{'[', false})
	case "{":
		b.open = append(b.open, bracket{'{', s.opensBlock(b)})
	case ")", "]", "}":
		s.closedRegex = false
		if n := len(b.open); n > 0 {
			s.closedRegex, b.open = b.open[n-1].regex, b.open[:n-1]
		}
	}
}

// property reports that the last token is a name after "." or "?.", never a keyword.
func (s *scanner) property(first int) bool {
	n := len(s.out)
	return n-2 >= first && member(s.out[n-2])
}

func member(t Token) bool {
	return t.Kind == Punct && (t.Text == "." || t.Text == "?." || t.Text == "#")
}

// opensHead reports that a ( here opens the head of an if, while, for (await) or with statement.
func (s *scanner) opensHead(first int) bool {
	n := len(s.out)
	if n == first || s.out[n-1].Kind != Ident || s.property(first) {
		return false
	}
	if s.out[n-1].Text == "await" {
		return n-2 >= first && s.out[n-2].Text == "for"
	}
	return headed[s.out[n-1].Text]
}

// opensBlock reports that a { here opens a block or a body, not an object literal.
func (s *scanner) opensBlock(b *brackets) bool {
	n := len(s.out)
	if n == b.first {
		return n == 0 // a substitution starts an expression
	}
	switch t := s.out[n-1]; {
	case t.Kind == Ident:
		operator := t.Text == "default" || regexAfter[t.Text] && t.Text != "do" && t.Text != "else"
		return s.property(b.first) || !operator
	case t.Kind != Punct:
		return true
	case t.Text == ":": // a case or a label, unless inside a literal or a parenthesis
		top := len(b.open) - 1
		return top < 0 || b.open[top].op == '{' && b.open[top].regex
	default:
		return t.Text == ")" || t.Text == ";" || t.Text == "{" || t.Text == "}" || t.Text == "]" || t.Text == "=>"
	}
}

// regexOK reports that the previous token cannot end an expression, so a / here starts a regex.
func (s *scanner) regexOK(first int) bool {
	n := len(s.out)
	if n == first {
		return true
	}
	switch t := s.out[n-1]; t.Kind {
	case Ident:
		return regexAfter[t.Text] && !s.property(first)
	case Number, String, Template, Regex:
		return false
	default:
		switch t.Text {
		case ")", "}":
			return s.closedRegex
		case "]", "++", "--":
			return false
		}
		return true
	}
}
