package bajascriptcalls

import "github.com/angeles725/niagara-tools/go/internal/jssrc"

// bajaReceiver: the name before the .set( at i is a Complex the file got from BajaScript: a parameter of a function given to
// then( or as an ok: callback, a variable initialised from an expression that names baja, or a name the file never declares
// (a receiver that is a call result or this is not read).
func (s *scan) bajaReceiver(i int) bool {
	if i < 2 || s.toks[i-2].Kind != jssrc.Ident || s.is(i-3, ".") {
		return false
	}
	b := jssrc.Lookup(s.binds, s.toks[i-2].Text, i)
	switch {
	case b == nil:
		return s.toks[i-2].Text != "this"
	case b.Kind == jssrc.Param:
		return s.is(b.Fn-1, "(") && s.is(b.Fn-2, "then") || s.is(b.Fn-1, ":") && s.is(b.Fn-2, "ok")
	case b.Kind == jssrc.Decl:
		for j := b.Init[0]; j < b.Init[1] && j < len(s.toks); j++ {
			if s.toks[j].Kind == jssrc.Ident && s.toks[j].Text == "baja" {
				return true
			}
		}
	}
	return false
}
