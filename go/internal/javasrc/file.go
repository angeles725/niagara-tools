package javasrc

import (
	"slices"
	"strings"
)

// File is one Java source file as the lint engine hands it to every rule: its path, raw lines and the
// scanner results, each computed once on first use. Every accessor returns a copy, so what a caller writes
// into it never reaches the next rule.
// It holds scanner-level data only; lint logic belongs in internal/lint.
type File struct {
	Path string   // the path as listed by the walker (rows print it unchanged)
	Raw  []string // the lines as Lines splits them ("\r" kept)

	stripped []string
	comments []string
	end      EndState
	tokens   []Token
	methods  []Method
	scopes   []Method
	scanned  bool // stripped, comments and end are set
	lexed    bool // tokens is set
	parsed   bool // methods is set
	scoped   bool // scopes is set
}

// NewFile wraps raw lines read from path.
func NewFile(path string, raw []string) *File { return &File{Path: path, Raw: raw} }

func (f *File) strip() {
	if !f.scanned {
		f.stripped, f.comments, f.end = StripComments(f.Raw)
		f.scanned = true
	}
}

// Stripped is Strip(Raw): comments blanked, literal text kept, line numbers unchanged.
func (f *File) Stripped() []string { f.strip(); return slices.Clone(f.stripped) }

// Comments is each line's comment text, as StripComments(Raw) returns it.
func (f *File) Comments() []string { f.strip(); return slices.Clone(f.comments) }

// Tokens is Tokens(Stripped()).
func (f *File) Tokens() []Token {
	if !f.lexed {
		f.strip()
		f.tokens = Tokens(f.stripped)
		f.lexed = true
	}
	return slices.Clone(f.tokens)
}

// End is the lexical state Strip ended in.
func (f *File) End() EndState { f.strip(); return f.end }

// Methods is Methods(Stripped()).
func (f *File) Methods() []Method {
	if !f.parsed {
		f.strip()
		f.methods = Methods(f.stripped)
		f.parsed = true
	}
	return slices.Clone(f.methods)
}

// Scopes is Scopes(Stripped()).
func (f *File) Scopes() []Method {
	if !f.scoped {
		f.strip()
		f.scopes = Scopes(f.stripped)
		f.scoped = true
	}
	return slices.Clone(f.scopes)
}

// Damage is why f cannot be read as Java source, "" when it can: a NUL byte, or an end inside a comment or a
// text block (a file cut short). Unbalanced braces are no damage here: the rules read fragments.
func (f *File) Damage() string {
	for _, ln := range f.Raw {
		if strings.IndexByte(ln, 0) >= 0 {
			return "it holds a NUL byte"
		}
	}
	switch f.End() {
	case OpenComment:
		return "it ends inside a /* comment"
	case OpenTextBlock:
		return `it ends inside a """ text block`
	}
	return ""
}
