package session

import (
	"encoding/base64"
	"encoding/json"
	"html"
	"net/url"
	"strings"
	"testing"
)

// A per-call secret is hidden in every spelling a station could echo it in, next to the session's own.
func TestAddSecretHidesEverySpellingOfIt(t *testing.T) {
	const password = `Qu"art<z>&Maple\4821 é`
	ctx, _ := newContext(Config{})
	ctx.SetSecret("session-pw")
	ctx.AddSecret(password)
	ctx.AddSecret("") // nothing to hide
	quoted, _ := json.Marshal(password)
	for name, form := range map[string]string{"plain": password, "json": strings.Trim(string(quoted), `"`),
		"html": html.EscapeString(password), "url": url.QueryEscape(password),
		"base64": base64.StdEncoding.EncodeToString([]byte(password)), "ascii json": `Qu\"art<z>&Maple\\4821 é`} {
		text := ctx.Scrub("station says: " + form + " and session-pw")
		if strings.Contains(text, form) || strings.Contains(text, "session-pw") || !strings.Contains(text, "***") {
			t.Errorf("%s: %q", name, text)
		}
	}
	if got := ctx.Scrub("nothing to hide here"); got != "nothing to hide here" {
		t.Errorf("Scrub changed %q", got)
	}
}

func TestScrubWithoutAnySecretIsTheText(t *testing.T) {
	ctx, _ := newContext(Config{})
	if got := ctx.Scrub("as it is"); got != "as it is" {
		t.Errorf("Scrub = %q", got)
	}
}
