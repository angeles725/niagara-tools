package n4report

import (
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
)

type permissions struct {
	Target    string  `json:"target"`
	Truncated bool    `json:"truncated"`
	Scope     string  `json:"scope"`
	Accounts  []right `json:"accounts"`
}

type right struct {
	User  string `json:"user"`
	Write string `json:"write"`
}

type account struct {
	User    string
	Enabled *bool
	Locked  *bool `json:"locked_out"`
	Flags   []*string
	Bits    *string `json:"permissions_on_target"`
}

var operatorID = regexp.MustCompile(`^[a-zA-Z0-9_$.@-]+$`)

func readPermissions(file string, b snapshot) *permissions {
	var in struct {
		Target struct {
			Ord  string
			Mask []*int `json:"applied_category_mask"`
		} `json:"permissions_on"`
		Truncated *bool
		Users     []account
	}
	if !load(file, &in) || in.Users == nil || in.Truncated == nil {
		return nil
	}
	// A null mask means unknown. A null element must never decode as category zero.
	for _, category := range in.Target.Mask {
		if category == nil || *category < 0 {
			return nil
		}
	}
	target, err := bql.BaseSlot(in.Target.Ord)
	if err != nil || b.byPath[target] == nil {
		return nil
	}
	accounts := make([]right, len(in.Users))
	for i, u := range in.Users {
		if !operatorID.MatchString(u.User) || slices.Contains(u.Flags, nil) {
			return nil
		}
		accounts[i] = right{u.User, u.write(len(in.Target.Mask) > 0)}
	}
	return &permissions{target, *in.Truncated, "target bits only; station, time and effective access unverified", accounts}
}

var permissionBits = regexp.MustCompile(`^r?w?i?R?W?I?$`)

// readPermissions rejects null elements before classifying the account.
func (u account) hasFlag(name string) bool {
	return slices.ContainsFunc(u.Flags, func(flag *string) bool { return *flag == name })
}

func (u account) write(maskKnown bool) string {
	switch {
	case (u.Enabled != nil && !*u.Enabled) || u.hasFlag("disabled"):
		return "disabled"
	case (u.Locked != nil && *u.Locked) || u.hasFlag("locked"):
		return "locked"
	case u.hasFlag("expired"):
		return "expired"
	case !maskKnown || u.Enabled == nil || u.Locked == nil || u.Flags == nil || u.Bits == nil || !permissionBits.MatchString(*u.Bits):
		return "unknown"
	}
	op, admin := strings.Contains(*u.Bits, "w"), strings.Contains(*u.Bits, "W")
	switch {
	case op && admin:
		return "operator+admin"
	case op:
		return "operator"
	case admin:
		return "admin"
	}
	return "none"
}

type trail struct {
	Truncated bool    `json:"truncated"`
	Scope     string  `json:"scope"`
	Excluded  int     `json:"excluded"`
	Events    []event `json:"events"`
}

type event struct {
	Timestamp time.Time `json:"timestamp"`
	Operation string    `json:"operation"`
	Target    string    `json:"target"`
	Slot      string    `json:"slot"`
	User      string    `json:"user"`
}

func readAudit(file string, a, b snapshot) *trail {
	var in struct {
		HistoryID string `json:"history_id"`
		Count     *int   `json:"row_count"`
		Truncated *bool
		Rows      []event
	}
	id, err := bql.ResolveHistoryId(bql.AuditHistoryName, b.Station)
	if err != nil || !load(file, &in) || in.HistoryID != id || in.Truncated == nil ||
		in.Rows == nil || in.Count == nil || *in.Count != len(in.Rows) {
		return nil
	}
	out := &trail{Truncated: *in.Truncated, Events: []event{},
		Scope: "observed paths and snapshot interval only; coverage unverified, not attribution"}
	for _, e := range in.Rows {
		if e.Timestamp.Before(a.Taken) || e.Timestamp.After(b.Taken) || a.byPath[e.Target] == nil && b.byPath[e.Target] == nil ||
			!slices.Contains(bql.AuditOperations, e.Operation) || e.Slot != "" && !slotName.MatchString(e.Slot) ||
			e.User != "" && !operatorID.MatchString(e.User) {
			out.Excluded++
			continue
		}
		if _, err := e.Timestamp.MarshalJSON(); err != nil {
			return nil
		}
		out.Events = append(out.Events, e)
	}
	return out
}
