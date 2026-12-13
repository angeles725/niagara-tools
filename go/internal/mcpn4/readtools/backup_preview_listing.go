package readtools

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/spy"
)

// The exclude lists and the file listing of n4_backup_preview.

const backupMaxText = 200000 // runes of page text kept: a listing is one line per file

var backupHeading = regexp.MustCompile(`List Station Backup Files \[(\d+)\]`)

// backupRules are the effective rules read from the four exclude slots, and the reply's exclude item.
type backupRuleSet struct {
	patterns []string // excludeFiles
	dirs     []string // excludeDirectories, normalized
}

func backupRules(v *serviceView) (backupRuleSet, *pyjson.Object) {
	rules, out := backupRuleSet{}, pyjson.NewObject()
	for _, s := range backupSlots {
		value, note := v.value(s[1])
		text, ok := value.(string)
		entry := obj("slot", s[1], "value", nil)
		switch {
		case !ok:
			entry.Set("note", nonEmpty(note, "the station returned no text for the slot"))
		default:
			entry.Set("value", text)
			items := splitList(text)
			if s[0] == "directories" || s[0] == "offline_directories" {
				entry.Set("list", strs(items))
			} else {
				entry.Set("patterns", strs(items))
			}
			switch s[0] {
			case "files":
				rules.patterns = items
			case "directories":
				for _, d := range items {
					rules.dirs = append(rules.dirs, backupNormal(d))
				}
			}
		}
		out.Set(s[0], entry)
	}
	return rules, out
}

// splitList is a semicolon or line separated list without empty entries.
func splitList(text string) []string {
	var out []string
	for _, part := range strings.FieldsFunc(text, func(r rune) bool { return r == ';' || r == '\n' }) {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// backupNormal is a file ORD or path without its scheme and the ^, ~, ! and / that start it.
func backupNormal(s string) string {
	return strings.TrimLeft(strings.TrimPrefix(strings.TrimSpace(s), "file:"), "^~!/")
}

// backupListing reads the BackupService's spy page and returns the listing item and every file line it holds.
func (t *Tools) backupListing(name string, top, timeout int) (*pyjson.Object, []string, error) {
	route, _, err := spy.ComponentRoute("/Services/" + name)
	if err != nil {
		return nil, nil, toolError("%s", err.Error())
	}
	got, page, err := t.spyFetch(route, spy.Limits{MaxText: backupMaxText}, box.MaxSpyBytes, timeout)
	if err != nil {
		return nil, nil, err
	}
	if page == nil {
		return obj("status", notChecked, "path", route, "reason", fmt.Sprintf("the spy page answered %v (http %v)", lookup(got, "status"),
			lookup(got, "http_status"))), nil, nil
	}
	loc := backupHeading.FindStringSubmatchIndex(page.Text)
	if loc == nil {
		reason := "the page has no 'List Station Backup Files' entry"
		for _, l := range page.Links {
			if strings.Contains(strings.ToLower(l.Name), "backup files") {
				reason = "the 'List Station Backup Files' entry is a link, and a link is never followed (it may act): " + l.Path
			}
		}
		return obj("status", notChecked, "path", route, "reason", reason), nil, nil
	}
	count, _ := strconv.Atoi(page.Text[loc[2]:loc[3]])
	var lines []string
	for _, line := range strings.Split(page.Text[loc[1]:], "\n") {
		if l := strings.TrimSpace(line); l != "" {
			lines = append(lines, l)
		}
	}
	lines = lines[:min(len(lines), count)] // text after the listing is not part of it
	listing := obj("status", spyOK, "path", route, "count", count, "names", strs(lines[:min(top, len(lines))]), "truncated", len(lines) > top,
		"complete", len(lines) == count)
	if len(lines) > top {
		listing.Set("truncated_note", fmt.Sprintf("the page lists %d files; the first %d are returned (top)", count, top))
	}
	if len(lines) < count {
		listing.Set("incomplete_note", fmt.Sprintf("the page text held %d of %d names (the read was cut), so a file missing from it is not proof it is left out", len(lines), count))
	}
	return listing, lines, nil
}
