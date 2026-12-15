package trustalltls

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// classRows: a named class that implements X509TrustManager or ExemptionApprover, extends X509ExtendedTrustManager,
// or implements HostnameVerifier with a verify() that only returns true. The row line is the class name's.
func classRows(toks []javasrc.Token) []row {
	var out []row
	decls := javasrc.Decls(toks)
	for _, c := range javasrc.Classes(toks) {
		if c.Extends == "X509ExtendedTrustManager" {
			out = append(out, row{c.Line + 1, c.Name + " extends X509ExtendedTrustManager: " + whyTM})
		}
		for _, name := range implemented(toks, c) {
			switch name {
			case "X509TrustManager":
				out = append(out, row{c.Line + 1, c.Name + " implements X509TrustManager: " + whyTM})
			case "ExemptionApprover":
				out = append(out, row{c.Line + 1, c.Name + " implements ExemptionApprover: " + whyEA})
			case "HostnameVerifier":
				for _, d := range decls {
					if d.Class == c.Name && d.Name == "verify" && onlyReturnsTrue(toks[d.Body[0]:d.Body[1]]) {
						out = append(out, row{c.Line + 1, c.Name + " implements HostnameVerifier and its verify() always returns true: " + whyHV})
					}
				}
			}
		}
	}
	return out
}

// implemented is the simple names after `implements` in c's header, a qualified name by its last part.
func implemented(toks []javasrc.Token, c javasrc.Class) []string {
	var out []string
	in := false
	for k := c.At; k < c.Body[0]-1 && k < len(toks); k++ {
		switch {
		case toks[k].Text == "implements":
			in = true
		case in && toks[k].Kind == javasrc.TokIdent && (k+1 >= len(toks) || toks[k+1].Text != "."):
			out = append(out, toks[k].Text)
		}
	}
	return out
}

// onlyReturnsTrue: the body holds `return true ;` and no other return.
func onlyReturnsTrue(body []javasrc.Token) bool {
	trues, returns := 0, 0
	for k, t := range body {
		if t.Text != "return" {
			continue
		}
		returns++
		if k+2 < len(body) && body[k+1].Text == "true" && body[k+2].Text == ";" {
			trues++
		}
	}
	return returns > 0 && trues == returns
}

// anonymousRows: `new [pkg.]X509TrustManager() {` (and X509ExtendedTrustManager, ExemptionApprover): an anonymous
// class with a body.
func anonymousRows(toks []javasrc.Token) []row {
	var out []row
	for k, t := range toks {
		if t.Text != "new" || t.Kind != javasrc.TokIdent {
			continue
		}
		j := k + 1
		for j+2 < len(toks) && toks[j].Kind == javasrc.TokIdent && toks[j+1].Text == "." {
			j += 2
		}
		if j+3 >= len(toks) || toks[j+1].Text != "(" || toks[j+2].Text != ")" || toks[j+3].Text != "{" {
			continue
		}
		switch toks[j].Text {
		case "X509TrustManager", "X509ExtendedTrustManager":
			out = append(out, row{t.Line + 1, "anonymous " + toks[j].Text + ": " + whyTM})
		case "ExemptionApprover":
			out = append(out, row{t.Line + 1, "anonymous ExemptionApprover: " + whyEA})
		}
	}
	return out
}

// callRows: setDefaultHostnameVerifier( and setHostnameVerifier( with an always-true verifier, and every
// setExemptionApprover( call (a declaration of a method of that name is not a call).
func callRows(toks []javasrc.Token, n named) []row {
	var out []row
	for k, t := range toks {
		if t.Kind != javasrc.TokIdent || k+1 >= len(toks) || toks[k+1].Text != "(" {
			continue
		}
		switch t.Text {
		case "setDefaultHostnameVerifier", "setHostnameVerifier":
			if alwaysTrue(toks[k+2:closeParen(toks, k+1)], n) {
				out = append(out, row{t.Line + 1, t.Text + "() with a verifier that always returns true: " + whyHV})
			}
		case "setExemptionApprover":
			if k > 0 && (toks[k-1].Text == "." || boundary(toks[k-1].Text)) {
				out = append(out, row{t.Line + 1, "setExemptionApprover() replaces the station's allowed-hosts decision"})
			}
		}
	}
	return out
}

// boundary: the token ends a statement or a block, so a name after it starts a bare call.
func boundary(tok string) bool {
	switch tok {
	case ";", "{", "}", ")":
		return true
	}
	return false
}

// closeParen is the index of the ) that closes the ( at open, or len(toks) when it never closes.
func closeParen(toks []javasrc.Token, open int) int {
	depth := 0
	for k := open; k < len(toks); k++ {
		switch toks[k].Text {
		case "(":
			depth++
		case ")":
			if depth--; depth == 0 {
				return k
			}
		}
	}
	return len(toks)
}

// alwaysTrue: the argument tokens are a name of an always-true verifier declared in the file (n), a lambda whose
// body is `true` or `{ return true; }`, an anonymous class whose
// only returns are `return true;`, or an ALLOW_ALL-style constant.
func alwaysTrue(args []javasrc.Token, n named) bool {
	if n.reference(args) {
		return true
	}
	for k, t := range args {
		switch {
		case t.Text == "-" && k+1 < len(args) && args[k+1].Text == ">":
			body := args[k+2:]
			return len(body) == 1 && body[0].Text == "true" || onlyReturnsTrue(body) && body[0].Text == "{"
		case t.Text == "HostnameVerifier" && k+3 < len(args) && args[k+1].Text == "(" && args[k+2].Text == ")" && args[k+3].Text == "{":
			return onlyReturnsTrue(args[k+3:])
		case t.Kind == javasrc.TokIdent && (t.Text == "NoopHostnameVerifier" || strings.Contains(t.Text, "ALLOW_ALL")):
			return true
		}
	}
	return false
}

// keyStoreRows: KeyStore.getInstance( in a file that also calls .load( with a first argument other than null: the
// store is filled from a file or a module resource. An empty in-memory store (load(null, null)) is not a row.
func keyStoreRows(toks []javasrc.Token) []row {
	loads := false
	for k, t := range toks {
		if t.Text == "load" && k > 0 && toks[k-1].Text == "." && k+2 < len(toks) && toks[k+1].Text == "(" && toks[k+2].Text != "null" {
			loads = true
		}
	}
	if !loads {
		return nil
	}
	var out []row
	for k, t := range toks {
		if t.Text == "KeyStore" && k+3 < len(toks) && toks[k+1].Text == "." && toks[k+2].Text == "getInstance" && toks[k+3].Text == "(" {
			out = append(out, row{t.Line + 1, "KeyStore.getInstance() with a store loaded from a file or resource: the module carries its own key store"})
		}
	}
	return out
}
