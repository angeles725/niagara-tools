package box

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// secretWords make a name or a type secret wherever they stand in it.
var secretWords = map[string]bool{"password": true, "passwd": true, "pwd": true, "passphrase": true,
	"secret": true, "psk": true, "apikey": true, "privatekey": true}

// secretEndings make it secret when they are its last word: readWriteCommunity, not communityName.
var secretEndings = map[string]bool{"community": true, "token": true}

// secretPairs are two words that make it secret together: apiKey, authPass, but neither key nor byPass.
var secretPairs = map[string]bool{"api key": true, "private key": true, "auth pass": true, "user pass": true, "login pass": true}

// settingSlots are slots named after passwords that hold a rule, a date or a switch, not a secret
// (BGlobalPasswordConfiguration, BUserPasswordConfiguration, BUserService).
var settingSlots = map[string]bool{"passwordHistoryLength": true, "minPasswordChangeInterval": true,
	"lastPasswordChange": true, "secureOnlyPasswordSet": true, "removedManualPassword": true,
	"useExtendedMasterSecret": true}

// SecretSlot is the one rule of which slot holds a secret: its type names one, or its name does and it is
// a text (some Tridium drivers keep a password in a plain string). A load leaves the type out of a frozen
// slot at its declared type, so without one the name decides too. path is the slot's name, or its path:
// the value child of a status string is judged by the string's name.
func SecretSlot(path string, typ any) bool {
	t, _ := typ.(string)
	if kind := words(t[strings.LastIndex(t, ":")+1:]); saysSecret(kind) || has(kind, "credential", "credentials") {
		return true
	}
	if t != "" && t != "baja:String" {
		return false
	}
	parts := strings.Split(path, "/")
	name := parts[len(parts)-1]
	if name == "value" && len(parts) > 1 {
		name = parts[len(parts)-2]
	}
	return !settingSlots[name] && saysSecret(words(name))
}

func saysSecret(w []string) bool {
	for i, x := range w {
		if secretWords[x] || i > 0 && secretPairs[w[i-1]+" "+x] || x == "pass" && len(w) == 1 {
			return true
		}
	}
	return len(w) > 0 && secretEndings[w[len(w)-1]]
}

func has(w []string, any ...string) bool {
	for _, x := range w {
		for _, a := range any {
			if x == a {
				return true
			}
		}
	}
	return false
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
