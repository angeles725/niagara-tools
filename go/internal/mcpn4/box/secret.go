package box

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

const (
	// HiddenKey marks a loaded node whose value a load replaced: no tool holds it.
	HiddenKey = "x-secret"
	// Masked is what stands in place of a secret value.
	Masked = "***"
)

var secretWords = []string{"password", "secret", "credential", "privatekey", "passphrase", "apikey", "community"}

// settingSlots are frozen slots named after passwords that hold a rule or a date, not a secret
// (BGlobalPasswordConfiguration, BUserPasswordConfiguration, BUserService, BWebService, BSnmpNetwork).
var settingSlots = map[string]bool{"passwordHistoryLength": true, "minPasswordChangeInterval": true,
	"lastPasswordChange": true, "secureOnlyPasswordSet": true, "requireHttpsForPasswords": true,
	"checkCommunityOnRequests": true}

// SecretSlot is the one rule of which slot holds a secret: its type names one, or its name does and it is
// a text (some Tridium drivers keep a password in a plain string). A load leaves the type out of a frozen
// slot at its declared type, so without one the name decides too.
func SecretSlot(name string, typ any) bool {
	t, _ := typ.(string)
	return namesSecret(t[strings.LastIndex(t, ":")+1:]) ||
		(t == "" || t == "baja:String") && !settingSlots[name] && namesSecret(name)
}

func namesSecret(s string) bool {
	s = strings.ToLower(s)
	for _, w := range secretWords {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}

// hide is node with the value and display a load carries for a secret slot replaced.
func hide(node *pyjson.Object) *pyjson.Object {
	v, ok := node.Get("v")
	n, _ := node.Get("n")
	name, _ := n.(string)
	t, _ := node.Get("t")
	if !ok || v == "" || !SecretSlot(name, t) {
		return node
	}
	for _, k := range []string{"v", "d"} {
		if _, has := node.Get(k); has {
			node.Set(k, Masked)
		}
	}
	node.Set(HiddenKey, true)
	return node
}

// Recorded is a copy of a journaled value with each secret value masked, and the names of the
// slots it masked. A journal written by an earlier version may hold them.
func Recorded(v any) (any, []string) {
	var found []string
	var walk func(name string, v any) any
	walk = func(name string, v any) any {
		switch x := v.(type) {
		case []any:
			out := make([]any, len(x))
			for i, item := range x {
				out[i] = walk(name, item)
			}
			return out
		case *pyjson.Object:
			if n, _ := x.Get("n"); n != nil {
				name, _ = n.(string)
			}
			t, _ := x.Get("t")
			out := pyjson.NewObject()
			for _, k := range x.Keys() {
				item, _ := x.Get(k)
				if s, ok := item.(string); k == "v" && ok && s != "" && s != Masked && SecretSlot(name, t) {
					found = append(found, name)
					out.Set(k, Masked)
					continue
				}
				out.Set(k, walk(name, item))
			}
			return out
		}
		return v
	}
	return walk("", v), found
}
