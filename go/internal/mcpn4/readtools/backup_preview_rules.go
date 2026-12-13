package readtools

import (
	"path"
	"regexp"
	"strings"
)

// The files a caller expects in n4_backup_preview: each is in the listing, or the rule that leaves it
// out is named. Only a name the caller gives is explained: no station read lists a folder.

const (
	flagDirectory = "in_excluded_directory"
	flagDatabase  = "history_or_alarm_database_name"
	flagBackup    = "backup_in_name"
	flagPattern   = "excluded_by_pattern"
	flagCaseless  = "excluded_by_pattern_if_case_is_ignored"
	flagNotListed = "not_in_list"
	flagCutList   = "listing_cut"
)

type backupChecked struct{ all, findings []any }

// globMatch is a whole-name glob where * matches any run of characters.
func globMatch(pattern, name string, ignoreCase bool) bool {
	parts := strings.Split(pattern, "*")
	for i, p := range parts {
		parts[i] = regexp.QuoteMeta(p)
	}
	prefix := ""
	if ignoreCase {
		prefix = "(?i)"
	}
	ok, _ := regexp.MatchString(prefix+"^"+strings.Join(parts, ".*")+"$", name)
	return ok
}

// backupExplain checks each expected file against the listing (complete says whether it holds every name).
func backupExplain(expect, lines []string, complete bool, rules backupRuleSet) backupChecked {
	out := backupChecked{all: []any{}, findings: []any{}}
	for _, file := range expect {
		norm := backupNormal(file)
		entry := obj("file", file, "status", "not_in_backup")
		if listed(norm, lines) {
			entry.Set("status", "in_backup")
			out.all = append(out.all, entry)
			continue
		}
		flag, why := backupWhy(norm, complete, rules)
		entry.Set("flag", flag)
		entry.Set("why", why)
		if flag == flagCutList {
			entry.Set("status", "not_decided")
		}
		out.all = append(out.all, entry)
		out.findings = append(out.findings, obj("file", file, "flag", flag, "why", why))
	}
	return out
}

// listed reports whether the listing names the file: the same path, or a path ending in a bare name.
func listed(norm string, lines []string) bool {
	for _, l := range lines {
		n := backupNormal(l)
		if n == norm || !strings.Contains(norm, "/") && strings.HasSuffix(n, "/"+norm) {
			return true
		}
	}
	return false
}

// backupWhy is the flag and the reason a file that is not in the listing is not in it.
func backupWhy(norm string, complete bool, rules backupRuleSet) (string, string) {
	name := path.Base(norm)
	for _, d := range rules.dirs {
		if d != "" && (norm == d || strings.HasPrefix(norm, d+"/")) {
			return flagDirectory, "it is under the excluded directory " + d + " (excludeDirectories)"
		}
	}
	match, folded := "", ""
	for _, p := range rules.patterns {
		if match == "" && globMatch(p, name, false) {
			match = p
		}
		if folded == "" && globMatch(p, name, true) {
			folded = p
		}
	}
	switch {
	case match != "" && (globMatch("*.hdb", name, false) || globMatch("*.adb", name, false)):
		return flagDatabase, "a " + path.Ext(name) + " file outside the history folders is left out by the pattern " + match + " (excludeFiles)"
	case match != "" && strings.Contains(match, "backup"):
		return flagBackup, "its name " + name + " contains 'backup': the pattern " + match + " (excludeFiles) leaves it out"
	case match != "":
		return flagPattern, "its name " + name + " matches the pattern " + match + " (excludeFiles; a whole-name glob where * is any run of characters)"
	case folded != "":
		return flagCaseless, "its name " + name + " matches the pattern " + folded + " only if the name filter ignores case, which was not read"
	case !complete:
		return flagCutList, "no exclude rule explains it, and the listing was not read whole, so it may be among the names not read"
	}
	return flagNotListed, "no exclude rule read explains it: the file may not exist, may sit outside the station directory, or may be left out by a rule this tool does not read"
}
