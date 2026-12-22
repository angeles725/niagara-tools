package silentprotection

import (
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// index is what the bash passes 0, 0b and 1 computed over every file before the per-file check.
type index struct {
	surfSlots   []slot   // awk split of the sorted unique surface slot names
	effectSlots []slot   // awk split of the sorted unique effect slot names
	surfFields  []string // fields written to a surface slot, sorted unique
	surfList    string   // surfFields joined as the bash SURF_WRITE_FIELDS (in_list)
	alarmList   string   // alarm class names joined as the bash ALARM_CLASSES (in_list)
}

func buildIndex(files []*javasrc.File) *index {
	var surf, effect []string
	for _, f := range files {
		properties(f.Raw, func(name, flags string) {
			// bash: IFS='|' read -r pname pflags splits "<name>|<flags>" at its first '|'
			if i := strings.IndexByte(name, '|'); i >= 0 {
				name, flags = name[:i], name[i+1:]+"|"+flags
			}
			if name == "" {
				return
			}
			if allowlisted(name) && (strings.Contains(flags, "SUMMARY") || strings.Contains(flags, "OPERATOR")) {
				surf = append(surf, name)
			} else {
				effect = append(effect, name)
			}
		})
	}
	ix := &index{surfSlots: slots(awkSplit(joinSorted(surf))), effectSlots: slots(awkSplit(joinSorted(effect)))}
	fields := map[string]bool{}
	for _, f := range files {
		ix.surfaceWrites(f.Raw, fields)
	}
	for fld := range fields {
		ix.surfFields = append(ix.surfFields, fld)
	}
	ix.surfList = joinSorted(ix.surfFields)
	sort.Strings(ix.surfFields)
	var alarms []string
	for _, f := range files {
		if cn := alarmClass(f.Stripped()); cn != "" {
			alarms = append(alarms, cn)
		}
	}
	ix.alarmList = joinSorted(alarms)
	return ix
}

// properties is pass 0: every @NiagaraProperty annotation of the raw lines (comments included), single-
// or multi-line, closed when its parentheses balance; it calls emit with the name and the flags text.
// One annotation is read at a time, so a second one starting on the line that closes the first is missed.
func properties(raw []string, emit func(name, flags string)) {
	in, first := false, false
	var buf, name string
	depth, paren := 0, false
	count := func(s string) {
		depth += strings.Count(s, "(") - strings.Count(s, ")")
		paren = paren || strings.Contains(s, "(")
	}
	for _, ln := range raw {
		if !in && strings.Contains(ln, "@NiagaraProperty") {
			in, buf, name, first = true, ln, "", true
			depth, paren = 0, false
			count(ln)
		}
		if in && !first {
			buf += " " + ln
			count(" " + ln)
		}
		if !in {
			continue
		}
		first = false
		if name == "" {
			if m := propName.FindStringSubmatch(buf); m != nil {
				name = m[1]
			}
		}
		if depth <= 0 && paren {
			flags := ""
			if loc := propFlags.FindStringIndex(buf); loc != nil {
				flags = flagsVal.FindString(buf[loc[1]:])
			}
			if name != "" {
				emit(name, flags)
			}
			in, buf, name = false, "", ""
		}
	}
}

// allowlisted is the bash surface-name allowlist, matched on the lower-cased name.
func allowlisted(name string) bool {
	n := lint.ASCIILower(name)
	if strings.Contains(n, "skip") {
		return true
	}
	for _, s := range []string{"alarm", "fault", "reason", "status", "mismatch", "stuck", "available", "fallback"} {
		if strings.HasSuffix(n, s) {
			return true
		}
	}
	return false
}

// surfaceWrites is pass 1 over raw lines (comments included): the field named by the argument of every
// get<Slot>().setValue(<arg>) and set<Slot>(<arg>) of a surface slot.
func (ix *index) surfaceWrites(raw []string, fields map[string]bool) {
	for _, ln := range raw {
		for _, s := range ix.surfSlots {
			pos := strings.Index(ln, s.setValueCall)
			if pos >= 0 {
				arg := stripBlanks(cutAt(ln[pos+len(s.setValueCall):], ")"))
				if m := dotIdent.FindString(arg); m != "" {
					fields[m[1:]] = true
				} else if identOnly.MatchString(arg) {
					fields[arg] = true
				}
			}
			if pos2 := strings.Index(ln, s.setCall); pos2 >= 0 && pos < 0 {
				arg2 := stripBlanks(cutAt(ln[pos2+len(s.setCall):], ",)"))
				if identOnly.MatchString(arg2) {
					fields[arg2] = true
				}
			}
		}
	}
}

// alarmClass is pass 0b: the first declared class name of a file that carries a console alarm, Pattern A
// (BAlarmSourceExt or BAlarmRecord) or Pattern B (implements BIAlarmSource on one line, plus
// newOffnormalAlarm or new AlarmSupport(), or "" otherwise. It reads the comment-stripped lines.
func alarmClass(stripped []string) string {
	cn := ""
	var ha, bi, bn, bc bool
	for _, s := range stripped {
		if cn == "" {
			if m := className.FindStringSubmatch(s); m != nil {
				cn = m[1]
			}
		}
		ha = ha || strings.Contains(s, "BAlarmSourceExt") || strings.Contains(s, "BAlarmRecord")
		bi = bi || (strings.Contains(s, "implements") && strings.Contains(s, "BIAlarmSource"))
		bn = bn || strings.Contains(s, "newOffnormalAlarm")
		bc = bc || strings.Contains(s, "new AlarmSupport(")
	}
	if cn != "" && (ha || (bi && (bn || bc))) {
		return cn
	}
	return ""
}

// slot is a slot name and the accessor texts the checks look for, built once per run.
type slot struct {
	name         string
	setValue     string // get<Name>().setValue
	setValueCall string // get<Name>().setValue(
	setCall      string // set<Name>(
	setFalse     string // get<Name>().setValue(false)
	setFalseSp   string // get<Name>().setValue( false )
}

func slots(names []string) []slot {
	out := make([]slot, len(names))
	for i, n := range names {
		g := "get" + cap1(n) + "().setValue"
		out[i] = slot{name: n, setValue: g, setValueCall: g + "(", setCall: "set" + cap1(n) + "(",
			setFalse: g + "(false)", setFalseSp: g + "( false )"}
	}
	return out
}
