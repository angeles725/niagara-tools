package session

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"html"
	"net/url"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// AddSecret makes Scrub hide secret too, in every form a station could echo it in: as it is,
// JSON-escaped (the Go and the Python way), HTML-escaped, URL-escaped and base64. A tool that
// takes a secret of its own for one call (n4_create_user's password) names it here before it sends
// anything. The set is kept for the life of the process; it holds no more than the calls made.
func (c *Context) AddSecret(secret string) {
	if secret == "" {
		return
	}
	for _, form := range secretForms(secret) {
		if form != "" && !c.hides(form) {
			c.hidden = append(c.hidden, form)
		}
	}
	sort.SliceStable(c.hidden, func(i, j int) bool { return len(c.hidden[i]) > len(c.hidden[j]) })
}

func (c *Context) hides(form string) bool {
	for _, h := range c.hidden {
		if h == form {
			return true
		}
	}
	return false
}

// scrubHidden is text with every added secret form replaced by ***, the longest forms first.
func (c *Context) scrubHidden(text string) string {
	for _, form := range c.hidden {
		text = strings.ReplaceAll(text, form, "***")
	}
	return text
}

// secretForms are the spellings of s a reply could carry it in.
func secretForms(s string) []string {
	forms := []string{s, html.EscapeString(s), url.QueryEscape(s), url.PathEscape(s),
		base64.StdEncoding.EncodeToString([]byte(s)), base64.URLEncoding.EncodeToString([]byte(s)),
		base64.RawStdEncoding.EncodeToString([]byte(s)), base64.RawURLEncoding.EncodeToString([]byte(s))}
	if b, err := json.Marshal(s); err == nil {
		forms = append(forms, string(b[1:len(b)-1]))
	}
	var plain bytes.Buffer
	enc := json.NewEncoder(&plain)
	enc.SetEscapeHTML(false)
	if enc.Encode(s) == nil {
		b := bytes.TrimSuffix(plain.Bytes(), []byte("\n"))
		forms = append(forms, string(b[1:len(b)-1]))
	}
	if b, err := pyjson.Marshal(s, pyjson.Options{}); err == nil && len(b) >= 2 {
		forms = append(forms, string(b[1:len(b)-1]))
	}
	return forms
}
