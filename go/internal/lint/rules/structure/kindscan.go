package structure

import (
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/modulemap"
)

// declaredKind is the module's declared kind: the value of the first "type:" line of the header of the module
// root's MODULE-MAP.md, read by lint.ReadMapHeader as the modularity line is (the lines before its first table
// row, outside ``` fences; a trailing "# comment" is dropped). No map or no such line is "": no kind, no exemption.
func (s *scan) declaredKind() string {
	m := s.root + "/" + lint.MapFile
	if !lint.IsFile(m) {
		return ""
	}
	return lint.ReadMapHeader(s.lines(m)).Kind
}

// rtPalette is L5 on one -rt part: a palette with at least one named entry. A module declared `type: library`
// may ship no palette (it is depended on, never dragged); a palette it does ship is judged like any other.
func (s *scan) rtPalette(rel, pal string, named bool) {
	switch {
	case !lint.IsFile(pal):
		if s.kind != kindLibrary {
			s.row(lint.Unset, rel, l5Missing)
		}
	case !named:
		s.row(lint.Unset, s.rel(pal), l5Empty)
	}
}

// readEmptyParts keeps the map's empty-part declarations (#1744) and FAILs each refused one at its line.
func (s *scan) readEmptyParts() {
	m := s.root + "/" + lint.MapFile
	if !lint.IsFile(m) {
		return
	}
	for _, d := range modulemap.EmptyParts(s.lines(m)) {
		if d.Problem != "" {
			s.out = append(s.out, lint.Finding{Path: s.rel(m), Line: d.Line, Msg: "L9: empty-part refused: " + d.Problem})
		} else {
			s.empty = append(s.empty, d)
		}
	}
}

// declaredEmpty is the declaration that holds for the part named name. One on a part that has Java or Kotlin
// sources, rc files or types is stale: it WARNs and holds no longer.
func (s *scan) declaredEmpty(dir, name, rel string) (modulemap.EmptyPart, bool) {
	for _, d := range s.empty {
		if !strings.HasSuffix(name, "-"+d.Profile) {
			continue
		}
		count := func(sub, pattern string) int {
			if !lint.IsDir(dir + sub) {
				return 0
			}
			return len(s.files(dir+sub, false, pattern))
		}
		types := 0
		if inc := dir + "/module-include.xml"; lint.IsFile(inc) {
			types = countText(s.lines(inc), "<type ")
		}
		stale := modulemap.EmptyPartContent(count("/src", "*.java")+count("/src", "*.kt"), count("/src/rc", "*")+count("/rc", "*"), types)
		if stale == "" {
			return d, true
		}
		s.row(lint.Warn, rel, "L9: stale declaration ("+lint.MapFile+":"+strconv.Itoa(d.Line)+" empty-part: "+d.Profile+"): "+stale)
		break
	}
	return modulemap.EmptyPart{}, false
}

// emptyPart is L9 on one -wb or -ux part with no Java source and no named palette entry. The -ux part of a
// module declared `type: theme` passes when it holds a style sheet; undeclared, it FAILs as before, and the
// row says how to declare a theme.
func (s *scan) emptyPart(dir, name, rel string) {
	switch ux := strings.HasSuffix(name, "-ux"); {
	case !ux:
		s.row(lint.Unset, rel, l9Empty+")")
	case s.kind != kindTheme:
		s.row(lint.Unset, rel, l9Empty+l9ThemeHint)
	case len(s.files(dir, true, themeSheet)) == 0:
		s.row(lint.Unset, rel, l9Theme)
	}
}
