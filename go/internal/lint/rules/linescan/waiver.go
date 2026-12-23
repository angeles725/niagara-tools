package linescan

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// WaivedAbove reports whether the line above the 0-based line is a // comment line (nothing else on it) that marker
// matches. With skipAnnotations the lines that start with @ above line are read past first, so the marker may sit above a
// method's annotations. The comment-only test reads the stripped line, so a line inside a text block never counts; a
// marker that trails code or sits further up does not waive.
func WaivedAbove(f *javasrc.File, line int, marker *regexp.Regexp, skipAnnotations bool) bool {
	above := commentAbove(f, line, skipAnnotations)
	return above != "" && marker.MatchString(above)
}

// ReasonAbove is the reason marker captures in the comment line above the 0-based line, read as WaivedAbove reads it.
func ReasonAbove(f *javasrc.File, line int, marker *regexp.Regexp, skipAnnotations bool) (string, bool) {
	m := marker.FindStringSubmatch(commentAbove(f, line, skipAnnotations))
	if m == nil {
		return "", false
	}
	return strings.TrimSpace(m[1]), true
}

func commentAbove(f *javasrc.File, line int, skipAnnotations bool) string {
	i := line - 1
	for skipAnnotations && i >= 0 && strings.HasPrefix(strings.TrimSpace(f.Raw[i]), "@") {
		i--
	}
	if i < 0 || i >= len(f.Raw) {
		return ""
	}
	above := strings.TrimSpace(f.Raw[i])
	if !strings.HasPrefix(above, "//") || strings.TrimSpace(f.Stripped()[i]) != "" {
		return ""
	}
	return above
}

// Waived reports a marker on the comment line above the 0-based line, or in a comment at the end of the line.
func Waived(f *javasrc.File, line int, marker *regexp.Regexp) bool {
	if WaivedAbove(f, line, marker, false) {
		return true
	}
	return line < len(f.Raw) && marker.MatchString(f.Raw[line]) && !marker.MatchString(f.Stripped()[line])
}

// MarkerAt reads the // comment of 1-based line n, which commentAt finds in the language of the file: marked is marker
// in it, reason its text after marker, commentOnly a line that holds nothing but the comment.
func MarkerAt(raw []string, n int, marker string, commentAt func(string) int) (marked bool, reason string, commentOnly bool) {
	if n < 1 || n > len(raw) {
		return false, "", false
	}
	ln := raw[n-1]
	at := commentAt(ln)
	if at < 0 {
		return false, "", false
	}
	i := strings.Index(ln[at:], marker)
	if i < 0 {
		return false, "", false
	}
	return true, strings.TrimSpace(ln[at+i+len(marker):]), strings.TrimSpace(ln[:at]) == ""
}

// MarkerWaived reports a marker with a reason on 1-based line n, or on the line above when that line holds only the
// comment.
func MarkerWaived(raw []string, n int, marker string, commentAt func(string) int) bool {
	if m, reason, _ := MarkerAt(raw, n, marker, commentAt); m && reason != "" {
		return true
	}
	m, reason, only := MarkerAt(raw, n-1, marker, commentAt)
	return m && reason != "" && only
}

// BareMarkers lists the 1-based lines whose marker has no reason.
func BareMarkers(raw []string, marker string, commentAt func(string) int) []int {
	var out []int
	for n := range raw {
		if m, reason, _ := MarkerAt(raw, n+1, marker, commentAt); m && reason == "" {
			out = append(out, n+1)
		}
	}
	return out
}
