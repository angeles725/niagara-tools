package stubgen

import "strings"

func pkgOf(internal string) string {
	if i := strings.LastIndex(internal, "/"); i >= 0 {
		return internal[:i]
	}
	return ""
}

// ctors writes every constructor a client or a subclass can see, including package-private ones (a same-package
// subclass calls them). A class with none gets a private one, so javac does not add a public default.
func (e *emitter) ctors(c *Class, simple string, inner bool, ind string) {
	n := 0
	call, extra := e.superCall(c)
	for _, m := range c.Methods {
		if m.Name != "<init>" || m.Access&(accSynthetic|accPrivate) != 0 {
			continue
		}
		ms := ParseMethod(orDesc(m.Sig, m.Desc))
		if m.Sig == "" && inner && len(ms.Params) > 0 {
			ms.Params = ms.Params[1:] // the enclosing instance is not a declared parameter
		}
		e.annots(m.Annots, ind)
		mods := visibility(m.Access)
		if ms.TypeParams != "" {
			mods += ms.TypeParams + " "
		}
		throws := throwsClause(ms.Throws, mergeNames(m.Throws, extra))
		e.b.WriteString(ind + mods + simple + "(" + params(ms.Params, m.Access&accVarargs != 0) + ")" +
			throws + " { " + call + "throw new UnsupportedOperationException(); }\n")
		n++
	}
	if n == 0 {
		e.b.WriteString(ind + "private " + simple + "()" + throwsClause(nil, extra) + " { " + call +
			"throw new UnsupportedOperationException(); }\n")
	}
}

func mergeNames(a, b []string) []string {
	out := append([]string(nil), a...)
	for _, x := range b {
		dup := false
		for _, y := range out {
			dup = dup || x == y
		}
		if !dup {
			out = append(out, x)
		}
	}
	return out
}

// superCall picks the constructor of the superclass a stub constructor must call, since javac inserts an implicit
// super() that fails to compile when the superclass has none without arguments. It returns "" when the implicit one
// works. Otherwise it is the accessible constructor with the fewest parameters, every argument cast to its erased
// type so overloads stay unambiguous; extra lists the checked exceptions that constructor declares, which the stub
// constructor must declare too.
func (e *emitter) superCall(c *Class) (call string, extra []string) {
	sup := e.ix[c.Super]
	if sup == nil || kindOf(sup.Access) != kClass {
		return "", nil
	}
	var best *Member
	for i, m := range sup.Methods {
		if m.Name != "<init>" || m.Access&(accSynthetic|accPrivate) != 0 {
			continue
		}
		if m.Access&(accPublic|accProtected) == 0 && pkgOf(sup.Name) != pkgOf(c.Name) {
			continue
		}
		if best == nil || len(ParseMethod(m.Desc).Params) < len(ParseMethod(best.Desc).Params) {
			best = &sup.Methods[i]
		}
	}
	if best == nil || e.isInner(sup) {
		return "", nil
	}
	ps := ParseMethod(best.Desc).Params
	if len(ps) == 0 {
		return "", best.Throws
	}
	args := make([]string, len(ps))
	for i, t := range ps {
		args[i] = "(" + t + ") " + zeroOf(t)
	}
	return "super(" + strings.Join(args, ", ") + "); ", best.Throws
}

// isInner: a non-static member class takes an enclosing instance, which a stub cannot supply to super().
func (e *emitter) isInner(c *Class) bool {
	for _, in := range c.Inner {
		if in.Inner == c.Name {
			return in.Access&accStatic == 0
		}
	}
	return false
}

// zeroOf is the default value of a source type.
func zeroOf(t string) string {
	switch t {
	case "boolean":
		return "false"
	case "byte", "short", "char", "int", "long", "float", "double":
		return "0"
	}
	return "null"
}
