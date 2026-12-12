package readtools

import (
	"errors"
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/ord"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// n4_users_audit, password aging and sessions (#1193): per user, besides the allowlisted BUser
// slots, the two non-secret slots of the authenticator's passwordConfig (expiration and
// forceResetAtNextLogin, BUserPasswordConfiguration.java:58-63) and the user's autoLogoffSettings
// and allowConcurrentSessions (BUser.java:240-241, BAutoLogoffSettings.java:39-45). Nothing else
// of the authenticator is read: the passwordConfig is asked for by the ORD of its expiration slot,
// which the station answers with that component (live retro row M3), and only the two named slots
// are taken from the answer. Every value a load omits is the type default, as for userSafeSlots.

// The flags of the two reads, as data.
const (
	flagNeverExpires = "password_never_expires"
	flagLogoffOff    = "auto_logoff_off"
)

// The ORD tails read under each user, and the defaults of an omitted slot.
const (
	agingTail         = "authenticator/passwordConfig/expiration"
	sessionsTail      = "autoLogoffSettings"
	defaultPeriodMs   = 900000 // BAutoLogoffSettings.autoLogoffPeriod: 15 minutes
	policyNameListMax = 5
)

// userSessionSlots are the BUser slots read through sessionsTail, so they are not masked.
var userSessionSlots = map[string]bool{"autoLogoffSettings": true, "allowConcurrentSessions": true}

// Notes of the reply, as data.
const (
	noteNoAging  = "password aging unavailable for %d of %d users (%s%s): %s"
	noteNoLogoff = "auto logoff unavailable for %d of %d users (%s%s): %s"
)

// userPolicy is what the two reads of one user found; a nil object is a read that failed.
type userPolicy struct {
	aging, sessions *pyjson.Object
	flags           []string
}

// usersPolicies reads password aging and sessions of each of names (the users of nodes).
func (t *Tools) usersPolicies(nodes *pyjson.Object, names []string) (map[string]userPolicy, []any, error) {
	out, notes := map[string]userPolicy{}, []any{}
	if len(names) == 0 {
		return out, notes, nil
	}
	agingOrds, sessionOrds := make([]string, len(names)), make([]string, len(names))
	for i, name := range names {
		user, err := ord.ChildOrd(userServiceOrd, name)
		if err != nil {
			return nil, nil, err
		}
		agingOrds[i], _ = ord.JoinOrd(user, agingTail)
		sessionOrds[i], _ = ord.JoinOrd(user, sessionsTail)
	}
	aging, err := t.loadOrds(agingOrds, 1)
	if err != nil {
		return nil, nil, err
	}
	sessions, err := t.loadOrds(sessionOrds, 2)
	if err != nil {
		return nil, nil, err
	}
	var agingGone, logoffGone []string
	var agingWhy, logoffWhy string
	for i, name := range names {
		handle, _ := box.Node(nodes, name).Get("h")
		p := userPolicy{}
		var why string
		if p.aging, why = agingOf(aging[i]); p.aging == nil {
			agingGone, agingWhy = append(agingGone, name), firstText(agingWhy, why)
		} else if get(p.aging, "never_expires") == true {
			p.flags = append(p.flags, flagNeverExpires)
		}
		if p.sessions, why = sessionsOf(sessions[i], handle); p.sessions == nil {
			logoffGone, logoffWhy = append(logoffGone, name), firstText(logoffWhy, why)
		} else if get(p.sessions, "auto_logoff_enabled") == false {
			p.flags = append(p.flags, flagLogoffOff)
		}
		out[name] = p
	}
	for _, g := range []struct {
		format, why string
		gone        []string
	}{{noteNoAging, agingWhy, agingGone}, {noteNoLogoff, logoffWhy, logoffGone}} {
		if len(g.gone) > 0 {
			shown, more := g.gone[:min(len(g.gone), policyNameListMax)], ""
			if len(g.gone) > len(shown) {
				more = ", ..."
			}
			notes = append(notes, fmt.Sprintf(g.format, len(g.gone), len(names), strings.Join(shown, ", "), more, g.why))
		}
	}
	return out, notes, nil
}

func firstText(first, next string) string {
	if first != "" {
		return first
	}
	return next
}

// loadOrds is the load of every ord at depth: one frame per box.MaxFrameMessages ords when the
// client can batch, else one LoadTree each. An ord's own failure is its Err; a failed call (a
// transport or auth failure) fails the audit.
func (t *Tools) loadOrds(ords []string, depth int) ([]box.LoadResult, error) {
	client := t.Ctx.Session.Client
	if l, ok := client.(treeLoader); ok {
		res, err := l.LoadMany(ords, depth, box.LoadOptions{})
		if err != nil {
			return nil, err
		}
		return res, nil
	}
	out := make([]box.LoadResult, len(ords))
	for i, o := range ords {
		out[i].Nodes, out[i].Err = client.(Client).LoadTree(o, depth, box.LoadOptions{})
		var be *box.Error
		if errors.As(out[i].Err, &be) && be.IsAuth() {
			return nil, out[i].Err
		}
	}
	return out, nil
}

// applyPolicy adds the two reads of one user to its reply entry.
func applyPolicy(entry *pyjson.Object, p userPolicy) {
	flags := get(entry, "flags").([]any)
	for _, f := range p.flags {
		flags = append(flags, f)
	}
	entry.Set("password_aging", orNil(p.aging))
	entry.Set("sessions", orNil(p.sessions))
	entry.Set("flags", flags)
}

// orNil is o, or an untyped nil for a read that failed.
func orNil(o *pyjson.Object) any {
	if o == nil {
		return nil
	}
	return o
}
