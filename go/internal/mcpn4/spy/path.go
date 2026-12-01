package spy

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

// PathError is a path refused before any request.
// Rule is RuleToken or RuleAction when the path was refused as a state change, else empty; Name
// is then the clean name of the page or link without any token value.
type PathError struct{ Msg, Rule, Name string }

func (e *PathError) Error() string { return e.Msg }

func refuse(path, why string) error {
	return &PathError{Msg: fmt.Sprintf("refusing spy path %q: %s; give a path below the spy root such as "+
		"\"metrics\" or \"util/JMX Info\" (empty for the index)", path, why)}
}

// refuseAction is the refusal of a path that changes the station: it names the rule and the way
// out. The reply never carries a token value, so the path is shown without it; clean is the
// path as cleanNames returns it.
func refuseAction(path, clean, rule, why string) error {
	name := withoutToken(clean)
	return &PathError{Rule: rule, Name: name, Msg: fmt.Sprintf("refusing spy path %q: %s; this tool only reads, so give "+
		"a path below the spy root that is a page, not an action, such as \"metrics\" or \"util/JMX Info\"", withoutToken(path), why)}
}

// CleanPath is path as the segments below the spy root joined by "/" ("" is the index), or the
// refusal: only plain names may be read, so a path can neither leave the spy root nor carry a
// query, and a state change is never fetched: neither a tokened link name (a segment holding
// "$3ftoken$3d", the CSRF token a 4.14 station writes into the link of every action, in any
// letter case, wherever it sits) nor a page of the census of action pages (actionRules).
func CleanPath(path string) (string, error) {
	clean, err := cleanNames(path)
	if err != nil {
		return "", err
	}
	if hasToken(clean) {
		return "", refuseAction(path, clean, RuleToken, "rule "+RuleToken+": a name holding "+tokenMarker+" (the CSRF token of an action link) changes the station")
	}
	if group := actionGroup(clean); group != "" {
		return "", refuseAction(path, clean, RuleAction, "rule "+RuleAction+": it is an action page ("+group+") that changes the station")
	}
	return clean, nil
}

// cleanNames is CleanPath without the action pages rule: what may be named, not fetched.
func cleanNames(path string) (string, error) {
	if len(path) > MaxPathLen {
		return "", refuse(strings.ToValidUTF8(path[:40], "?")+"...", fmt.Sprintf("longer than %d bytes", MaxPathLen))
	}
	if !utf8.ValidString(path) {
		return "", refuse(strings.ToValidUTF8(path, "?"), "it is not valid UTF-8")
	}
	for _, r := range path {
		if unicode.IsControl(r) {
			return "", refuse(path, "it holds a control character")
		}
	}
	for _, rule := range refusedChars {
		if rule.chars == ":" && isTypePage(path) {
			continue
		}
		if strings.ContainsAny(path, rule.chars) {
			return "", refuse(path, "it holds "+rule.why)
		}
	}
	if strings.Contains(path, "//") {
		return "", refuse(path, "it holds an empty segment")
	}
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return "", nil
	}
	for _, seg := range strings.Split(trimmed, "/") {
		switch {
		case strings.TrimSpace(seg) != seg:
			return "", refuse(path, "a segment starts or ends with a space")
		case strings.Trim(seg, ".") == "":
			return "", refuse(path, "it holds a '.' or '..' segment")
		}
	}
	return trimmed, nil
}

// isTypePage reports whether path names a registry type page: exactly typePagesPath and one
// module:Type segment (outer slashes aside). Nothing else may hold a ':', so neither a scheme
// nor an ORD, nor a further segment after the type spec, passes through this exemption.
func isTypePage(path string) bool {
	dir, spec, ok := strings.Cut(strings.Trim(path, "/"), typePagesPath+"/")
	return ok && dir == "" && typeSpecSegment.MatchString(spec)
}

// URLPath is the URL of the page at a clean path: every segment escaped, under Root.
func URLPath(clean string) string {
	if clean == "" {
		return Root
	}
	segs := strings.Split(clean, "/")
	for i, s := range segs {
		segs[i] = escape(s)
	}
	return Root + strings.Join(segs, "/")
}

// escape is a segment with every byte outside A-Z a-z 0-9 _ . - ~ as %XX: the path travels in
// the query part of the URL, where '+' and ',' would not survive as themselves.
func escape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || strings.IndexByte("_.-~", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// IsURLPath reports whether urlPath is one URLPath builds: the only URLs a spy read may GET.
func IsURLPath(urlPath string) bool {
	rest, ok := strings.CutPrefix(urlPath, Root)
	if !ok {
		return false
	}
	plain, err := url.PathUnescape(rest)
	if err != nil {
		return false
	}
	clean, err := CleanPath(plain)
	return err == nil && URLPath(clean) == urlPath
}

// underRoot is what an href names below the spy root, unescaped; ok is false when the href
// leaves the root.
func underRoot(href string) (string, bool) {
	for _, root := range linkRoots {
		if rest, found := strings.CutPrefix(href, root); found {
			plain, err := url.PathUnescape(rest)
			return strings.Trim(plain, "/"), err == nil
		}
	}
	return "", false
}

// linkPath is the clean spy path a link leads to; ok is false when it leaves the spy root or
// names what CleanPath refuses. A link refused as a state change (a tokened name or an action
// page) comes back as refused, named without its token value.
func linkPath(href string) (clean string, refused *RefusedLink, ok bool) {
	plain, ok := underRoot(href)
	if !ok {
		return "", nil, false
	}
	clean, err := CleanPath(plain)
	var pe *PathError
	if errors.As(err, &pe) && pe.Rule != "" {
		return "", &RefusedLink{Path: pe.Name, Rule: pe.Rule}, false
	}
	return clean, nil, err == nil
}

// actionPath is the clean spy path a form posts to, without the query or fragment its action
// carries (a CSRF value, for example); ok is false when the action leaves the spy root or does
// not clean to a path. An action page is named here: naming it is not fetching it.
func actionPath(action string) (string, bool) {
	for _, root := range linkRoots {
		rest, found := strings.CutPrefix(action, root)
		if !found {
			continue
		}
		if cut := strings.IndexAny(rest, "?#"); cut >= 0 {
			rest = rest[:cut]
		}
		plain, err := url.PathUnescape(rest)
		if err != nil {
			return "", false
		}
		clean, err := cleanNames(plain)
		return withoutToken(clean), err == nil && clean != ""
	}
	return "", false
}
