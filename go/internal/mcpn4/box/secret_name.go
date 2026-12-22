package box

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// secretLetters make a name or a type secret wherever they stand in it, inside a word too.
var secretLetters = []string{"password", "passwd", "passphrase", "contrasena"}

// secretWords make it secret as a word of their own, singular or plural.
var secretWords = map[string]bool{"secret": true, "pwd": true, "psk": true, "apikey": true, "privatekey": true, "clave": true}

// settingWords make a name the setting of a rule about a secret, not the secret.
var settingWords = map[string]bool{"require": true, "required": true, "age": true, "length": true, "expires": true,
	"attempts": true, "enabled": true, "path": true, "per": true, "interval": true, "change": true, "setpoint": true,
	"prompt": true, "field": true, "removed": true, "use": true}

// SecretSlot is the one rule of which slot holds a secret. A known type that is no text decides alone.
// For a text, or a slot of no known type (a load omits the declared type), the type or the name does:
// some Tridium drivers keep a password in a plain string. path is the slot's name, or its path: a
// value child is judged by its parent's name, so callers who know the parent pass it through Judged.
func SecretSlot(path string, typ any) bool {
	t, _ := typ.(string)
	if kind := words(t[strings.LastIndex(t, ":")+1:]); saysSecret(kind) || slices.ContainsFunc(kind, isCredential) {
		return true
	}
	if t != "" && t != "baja:String" && t != "baja:StatusString" {
		return false
	}
	parts := strings.Split(path, "/")
	name := parts[len(parts)-1]
	if name == "value" && len(parts) > 1 {
		name = parts[len(parts)-2]
	}
	w := words(name)
	return saysSecret(w) && w[len(w)-1] != "set" && // passwordSet is a flag
		!slices.ContainsFunc(w, func(x string) bool { return settingWords[x] })
}

// Judged is what of path SecretSlot judges, given the parent of the slot it names: the value child
// of a status string goes by the string's name, that of a component or another struct by its own.
func Judged(path string, parentType any, component bool) string {
	if parentType == "baja:StatusString" || (parentType == nil || parentType == "") && !component {
		return path
	}
	return path[strings.LastIndex(path, "/")+1:]
}

func isCredential(w string) bool { return w == "credential" || w == "credentials" }

func saysSecret(w []string) bool {
	joined := strings.ReplaceAll(strings.Join(w, ""), "ñ", "n")
	if slices.ContainsFunc(secretLetters, func(s string) bool { return strings.Contains(joined, s) }) {
		return true
	}
	for i, x := range w {
		one := strings.TrimSuffix(x, "s")
		if secretWords[x] || secretWords[one] || i > 0 && one == "key" && (w[i-1] == "api" || w[i-1] == "private") {
			return true
		}
	}
	n := len(w)
	if n == 0 {
		return false
	}
	switch w[n-1] {
	case "community", "communities", "token", "tokens":
		return true
	case "pass": // not byPass, lowPass, highPass, bandPass
		return n == 1 || !slices.Contains([]string{"by", "low", "high", "band"}, w[n-2])
	}
	return w[0] == "community" && w[1] != "name"
}

// escaped is a character a slot name cannot hold, as Niagara writes it: $20, $3a, $u2013.
var escaped = regexp.MustCompile(`\$(u[0-9a-fA-F]{4}|[0-9a-fA-F]{2})`)

// words are the words of a slot or type name, lower case: escapes undone, split at separators and
// digits, at a capital after a small letter (userPwd) and before the last of a run of capitals that
// starts a word (SNMPCommunity).
func words(name string) []string {
	name = escaped.ReplaceAllStringFunc(name, func(e string) string {
		n, _ := strconv.ParseUint(strings.TrimPrefix(e[1:], "u"), 16, 32)
		return string(rune(n))
	})
	r := []rune(name)
	var out []string
	start := -1
	for i := 0; i <= len(r); i++ {
		letter := i < len(r) && unicode.IsLetter(r[i])
		cut := !letter || i > 0 && unicode.IsUpper(r[i]) &&
			(unicode.IsLower(r[i-1]) || unicode.IsUpper(r[i-1]) && i+1 < len(r) && unicode.IsLower(r[i+1]))
		if cut && start >= 0 {
			out, start = append(out, strings.ToLower(string(r[start:i]))), -1
		}
		if letter && start < 0 {
			start = i
		}
	}
	return out
}
