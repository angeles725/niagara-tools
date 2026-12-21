package typeindex

import (
	"encoding/xml"
	"slices"
	"strings"
)

// The flags of javax.baja.sys.Flags in bit order: the letter at i of flagLetters is flagNames[i].
const flagLetters = "rthsandcoxfApRmLN1234"

var flagNames = []string{"READONLY", "TRANSIENT", "HIDDEN", "SUMMARY", "ASYNC", "NO_RUN", "DEFAULT_ON_CLONE",
	"CONFIRM_REQUIRED", "OPERATOR", "EXECUTE_ON_CHANGE", "FAN_IN", "NO_AUDIT", "COMPOSITE", "REMOVE_ON_CLONE",
	"METADATA", "LINK_TARGET", "NON_CRITICAL", "USER_DEFINED_1", "USER_DEFINED_2", "USER_DEFINED_3",
	"USER_DEFINED_4"}

// noFlags is Slot.Flags of a slot whose source states an empty set.
const noFlags = "-"

// FlagNames names the flags of Slot.Flags; a letter the list does not know is its own name.
func FlagNames(letters string) []string {
	var out []string
	for _, l := range strings.TrimPrefix(letters, noFlags) {
		if i := strings.IndexRune(flagLetters, l); i >= 0 {
			out = append(out, flagNames[i])
		} else {
			out = append(out, string(l))
		}
	}
	return out
}

// inBitOrder is Slot.Flags of a set of letters, so that both sources write one spelling.
func inBitOrder(letters []rune) string {
	if len(letters) == 0 {
		return noFlags
	}
	rank := func(l rune) int {
		if i := strings.IndexRune(flagLetters, l); i >= 0 {
			return i
		}
		return len(flagLetters)
	}
	slices.SortStableFunc(letters, func(a, b rune) int { return rank(a) - rank(b) })
	return string(slices.Compact(letters))
}

// bajadocFlags is Slot.Flags of a slot element: unknown without a flags attribute.
func bajadocFlags(t xml.StartElement) string {
	for _, a := range t.Attr {
		if a.Name.Local == "flags" {
			return inBitOrder([]rune(a.Value))
		}
	}
	return ""
}

// sourceFlags is Slot.Flags of an annotation's flags expression: 0 or Flags constants joined by "|". Anything else,
// and an annotation that states none, is unknown.
func sourceFlags(expr string) string {
	if expr == "0" {
		return noFlags
	}
	var letters []rune
	for _, term := range strings.Split(expr, "|") {
		name, ok := strings.CutPrefix(strings.TrimPrefix(strings.TrimSpace(term), "javax.baja.sys."), "Flags.")
		i := slices.Index(flagNames, name)
		if !ok || i < 0 {
			return ""
		}
		letters = append(letters, rune(flagLetters[i]))
	}
	return inBitOrder(letters)
}
