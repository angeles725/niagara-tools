package readtools

import (
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The reads of one user's password aging and sessions from the answers of users_policy.go.

// passwordConfigType is the type of the component the aging ORD must be answered with
// (com.tridium.user.BUserPasswordConfiguration, a BComponent of module baja; the spec is
// unverified on a live station).
const passwordConfigType = ":UserPasswordConfiguration"

// loadedComponent is the loaded nodes of res when its root passes accept (the root's handle and
// type); else the reason it did not. A station answers the ORD of a slot with its nearest
// component, so a passwordConfig that did not answer as itself would come back as the
// authenticator or the user, whose slots of the same name (the user's own expiration) or whose
// omitted slots (read as defaults) must never stand for the password's.
func loadedComponent(res box.LoadResult, accept func(handle, kind any) bool) (*pyjson.Object, string) {
	if res.Err != nil {
		return nil, res.Err.Error()
	}
	root := box.Node(res.Nodes, "")
	h, _ := root.Get("h")
	k, _ := root.Get("t")
	if !accept(h, k) {
		return nil, "the station answered with another component than the one asked for"
	}
	return res.Nodes, ""
}

// agingOf is the password_aging entry (expiration text or null, never_expires, and the forced
// reset); nil with the reason when unread. A null expiration is the type default: never expires.
func agingOf(res box.LoadResult) (*pyjson.Object, string) {
	nodes, why := loadedComponent(res, func(_, kind any) bool {
		return strings.HasSuffix(pyjson.Str(kind), passwordConfigType)
	})
	if nodes == nil {
		return nil, why
	}
	text, ok := slotText(nodes, "expiration", "null")
	force, ok2 := slotText(nodes, "forceResetAtNextLogin", "false")
	if !ok || !ok2 {
		return nil, "a slot holds a value that is not a plain scalar"
	}
	var expiration, never any
	if _, parsed := bql.ParseAbsTime(text); parsed {
		expiration, never = text, false
	} else if t := strings.TrimSpace(text); t == "" || strings.EqualFold(t, "null") {
		never = true
	}
	return obj("expiration", expiration, "never_expires", never,
		"force_reset_at_next_login", strings.EqualFold(force, "true")), ""
}

// sessionsOf is the sessions entry (the auto logoff settings and allow_concurrent_sessions); nil
// with the reason when unread.
func sessionsOf(res box.LoadResult, user any) (*pyjson.Object, string) {
	nodes, why := loadedComponent(res, func(handle, _ any) bool {
		return pyjson.Truthy(handle) && pyjson.Truthy(user) && box.PyEqual(handle, user)
	})
	if nodes == nil {
		return nil, why
	}
	var text [4]string
	for i, s := range [][2]string{{"autoLogoffSettings/autoLogoffEnabled", "true"}, {"autoLogoffSettings/useDefaultAutoLogoffPeriod", "true"},
		{"autoLogoffSettings/autoLogoffPeriod", strconv.Itoa(defaultPeriodMs)}, {"allowConcurrentSessions", "true"}} {
		var ok bool
		if text[i], ok = slotText(nodes, s[0], s[1]); !ok {
			return nil, "a slot holds a value that is not a plain scalar"
		}
	}
	var period any
	if f, err := strconv.ParseFloat(strings.TrimSpace(text[2]), 64); err == nil {
		period = int64(f)
	}
	on := func(s string) bool { return !strings.EqualFold(strings.TrimSpace(s), "false") }
	return obj("auto_logoff_enabled", on(text[0]), "use_default_auto_logoff_period", on(text[1]),
		"auto_logoff_period_ms", period, "allow_concurrent_sessions", on(text[3])), ""
}

// slotText is the value of the slot at path as text, def when the load omitted it (the type
// default); false when it is not a plain scalar (never echoed).
func slotText(nodes *pyjson.Object, path, def string) (string, bool) {
	node := box.Node(nodes, path)
	if node == nil {
		return def, true
	}
	if !scalarValue(node) {
		return "", false
	}
	if v, ok := node.Get("v"); ok {
		return pyjson.Str(v), true
	}
	return def, true
}
