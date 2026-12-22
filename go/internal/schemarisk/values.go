package schemarisk

import (
	"slices"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// option is one @Range of a @NiagaraEnum: the tag a .bog saves and its ordinal as written, else its position.
type option struct{ tag, ordinal string }

// options is the range that the @NiagaraEnum arguments give; false when none, or a tag, is not read.
func options(args []javasrc.Token) ([]option, bool) {
	var out []option
	for i, t := range args {
		if t.Text != "Range" || javasrc.AnnotationStart(args, i) < 0 {
			continue
		}
		in := arguments(args, i)
		tag := literal(argument(in, "value"))
		if len(in) == 1 {
			tag = literal(in[0].Text)
		}
		if tag == "" {
			return nil, false
		}
		ordinal := argument(in, "ordinal")
		if ordinal == "" {
			ordinal = strconv.Itoa(len(out))
		}
		out = append(out, option{tag, ordinal})
	}
	return out, len(out) > 0
}

// optionChanges classifies the range of one enum type: a .bog saves a value by its tag, so only a tag that is
// gone loses it (a renamed one is gone and added); a new ordinal changes what Fox sends, not what is saved.
func optionChanges(before, after []option) []Change {
	now := map[string]string{}
	for _, o := range after {
		now[o.tag] = o.ordinal
	}
	var out []Change
	for _, o := range before {
		switch ordinal, kept := now[o.tag]; {
		case !kept:
			out = append(out, Change{"remove_or_rename_enum_tag", o.tag})
		case ordinal != o.ordinal:
			out = append(out, Change{"renumber_enum_ordinals", o.tag})
		}
	}
	for _, o := range after {
		if !slices.ContainsFunc(before, func(b option) bool { return b.tag == o.tag }) {
			out = append(out, Change{"add_enum_tag", o.tag})
		}
	}
	return out
}

// unreadFlags is the Flags of a slot whose declaration says nothing that can be read.
const unreadFlags = "?"

// flagNames are the constants of javax.baja.sys.Flags.
var flagNames = strings.Fields("READONLY TRANSIENT HIDDEN SUMMARY ASYNC NO_RUN DEFAULT_ON_CLONE CONFIRM_REQUIRED " +
	"OPERATOR EXECUTE_ON_CHANGE FAN_IN NO_AUDIT COMPOSITE REMOVE_ON_CLONE METADATA LINK_TARGET NON_CRITICAL " +
	"USER_DEFINED_1 USER_DEFINED_2 USER_DEFINED_3 USER_DEFINED_4")

// text is the expression e, its tokens joined by blanks.
func text(e []javasrc.Token) string {
	words := make([]string, len(e))
	for i, t := range e {
		words[i] = t.Text
	}
	return strings.Join(words, " ")
}

// transient reports whether the flags expression names TRANSIENT: the station does not save such a value.
func transient(flags string) bool { return slices.Contains(strings.Fields(flags), "TRANSIENT") }

// readable reports whether the flags expression is made of Flags constants only, or 0.
func readable(flags string) bool {
	words := strings.Fields(flags)
	for i, w := range words {
		qualifier := i+1 < len(words) && words[i+1] == "."
		if !qualifier && !strings.Contains(".|()+0", w) && !slices.Contains(flagNames, w) {
			return false
		}
	}
	return true
}

// flagChange is the change kind of one property's flags, "" when its value is saved as before: TRANSIENT is new,
// or the new flags differ and cannot be read.
func flagChange(before, after string) string {
	switch {
	case transient(before):
	case transient(after):
		return "add_transient"
	case before != after && !readable(after):
		return "UNKNOWN"
	}
	return ""
}

// fieldFlags is the flags expression of a field initializer: the first argument of its newProperty call, else
// all of it; unreadFlags for a field that is assigned elsewhere.
func fieldFlags(init []javasrc.Token) string {
	for i, t := range init {
		if t.Text == "newProperty" && i+1 < len(init) && init[i+1].Text == "(" {
			return text(expression(init[i+2:]))
		}
	}
	if len(init) == 0 {
		return unreadFlags
	}
	return text(init)
}

// arguments are the tokens between the parentheses that follow toks[i], none when there are none.
func arguments(toks []javasrc.Token, i int) []javasrc.Token {
	if i+1 < len(toks) && toks[i+1].Text == "(" {
		if shut := javasrc.CloseOf(toks, i+1); shut < len(toks) {
			return toks[i+2 : shut]
		}
	}
	return nil
}

// expression is the start of toks up to the first comma, or unopened bracket, that is not nested.
func expression(toks []javasrc.Token) []javasrc.Token {
	depth := 0
	for i, t := range toks {
		switch t.Text {
		case "(", "{":
			depth++
		case ")", "}":
			depth--
		}
		if depth < 0 || depth == 0 && t.Text == "," {
			return toks[:i]
		}
	}
	return toks
}

// parameter is the expression that the annotation arguments give to param itself, not to a nested annotation.
func parameter(args []javasrc.Token, param string) []javasrc.Token {
	depth := 0
	for i, t := range args {
		switch t.Text {
		case "(", "{":
			depth++
		case ")", "}":
			depth--
		case param:
			if depth == 0 && i+1 < len(args) && args[i+1].Text == "=" {
				return expression(args[i+2:])
			}
		}
	}
	return nil
}

// argument is the value that the annotation arguments give to param; "" when they give none or it is more than
// one token.
func argument(args []javasrc.Token, param string) string {
	if e := parameter(args, param); len(e) == 1 {
		return e[0].Text
	}
	return ""
}
