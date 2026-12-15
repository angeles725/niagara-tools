package wsplacement

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// WSP2 (retro wymx-planta3-module Δ5): a frozen component property gets no wsAnnotation either. A type that
// declares a property of a component type, by @NiagaraProperty(type = "B<Name>") or by a newProperty(flags,
// new B<Name>(), ...) slot, and mentions no wsAnnotation, BWsAnnotation or WsGrid anywhere in the file leaves
// those children to Workbench's diagonal stagger, which WSP1 (an add( call) never sees. One row per type, at the
// first such property. A property type is a component unless it is a value type WSP1 already excludes, a
// primitive (boolean, double, ...) or a `<module>:<Type>` spec (not resolved: a false negative, never a WARN).
// Only a type that extends a generic component base (ownerBase: BComponent, BAbstractService, BFolder) is read: the
// frozen children of a driver or other framework type (BNNetwork, BNDevice, ...) are laid out by its manager.
// A B<Name> whose own source sits beside the file (same package directory) and extends a value base (BStruct,
// BSimple, BEnum, BFrozenEnum) is a value, not a child, and is skipped (#1636). A type defined elsewhere is not
// read, so a non-component type with a B-name can still WARN and the reviewer confirms: the row is advisory.

var (
	niagaraProperty = rx(`@NiagaraProperty[[:space:]]*\(`)
	attrName        = regexp.MustCompile(`\bname[[:space:]]*=[[:space:]]*"([^"]*)"`)
	attrType        = regexp.MustCompile(`\btype[[:space:]]*=[[:space:]]*"([^"]*)"`)
	classType       = regexp.MustCompile(`^B[A-Z][A-Za-z0-9_]*$`)
	ownerBase       = regexp.MustCompile(`\bclass[[:space:]]+[A-Za-z_][A-Za-z0-9_]*[[:space:]]+extends[[:space:]]+(BComponent|BAbstractService|BFolder|BUnrestrictedFolder)\b`)
	valueBase       = regexp.MustCompile(`\bclass[[:space:]]+B[A-Za-z0-9_]*[[:space:]]+extends[[:space:]]+` +
		`(BStruct|BSimple|BEnum|BFrozenEnum)\b`)
	newPropertyDecl = regexp.MustCompile(`Property[[:space:]]+([A-Za-z_][A-Za-z0-9_]*)[[:space:]]*=[[:space:]]*newProperty[[:space:]]*\([^,()]*,[[:space:]]*new[[:space:]]+(B[A-Z][A-Za-z0-9_]*)`)
)

// frozenProp is one frozen component property: its slot name ("?" when unnamed), its type and its line.
type frozenProp struct {
	name, typ string
	line      int
}

// frozenComponents are the frozen component properties of a file, in line order, and whether the file mentions
// a placement word (a code line, comments blanked).
func frozenComponents(text []string) (props []frozenProp, placed bool) {
	for _, l := range text {
		if guard.MatchString(l) {
			placed = true
		}
	}
	joined := strings.Join(text, "\n")
	lineAt := func(off int) int { return 1 + strings.Count(joined[:off], "\n") }
	for _, loc := range niagaraProperty.FindAllStringIndex(joined, -1) {
		body := annotationBody(joined, loc[1])
		t := attrType.FindStringSubmatch(body)
		if t == nil || !classType.MatchString(t[1]) || valueType.MatchString(t[1]) {
			continue
		}
		name := "?"
		if n := attrName.FindStringSubmatch(body); n != nil {
			name = n[1]
		}
		props = append(props, frozenProp{name, t[1], lineAt(loc[0])})
	}
	for _, m := range newPropertyDecl.FindAllStringSubmatchIndex(joined, -1) {
		if t := joined[m[4]:m[5]]; !valueType.MatchString(t) {
			props = append(props, frozenProp{joined[m[2]:m[3]], t, lineAt(m[0])})
		}
	}
	sort.SliceStable(props, func(i, j int) bool { return props[i].line < props[j].line })
	return props, placed
}

// annotationBody is the text of an annotation's argument list that opens just before text[from]: up to its
// closing parenthesis, parentheses inside a "..." literal not counted.
func annotationBody(text string, from int) string {
	depth, quote := 0, false
	for j := from; j < len(text); j++ {
		switch c := text[j]; {
		case quote:
			if c == '\\' {
				j++
			} else if c == '"' {
				quote = false
			}
		case c == '"':
			quote = true
		case c == '(':
			depth++
		case c == ')':
			if depth == 0 {
				return text[from:j]
			}
			depth--
		}
	}
	return text[from:]
}

// frozenFinding is the WSP2 row of a file, or false when it has no frozen component property or places them.
func frozenFinding(f *javasrc.File, text []string) (lint.Finding, bool) {
	props, placed := frozenComponents(text)
	props = withoutSiblingValues(filepath.Dir(f.Path), props)
	if len(props) == 0 || placed || !ownerBase.MatchString(strings.Join(text, "\n")) {
		return lint.Finding{}, false
	}
	typ := strings.TrimSuffix(filepath.Base(f.Path), ".java")
	noun := "properties"
	if len(props) == 1 {
		noun = "property"
	}
	return lint.Finding{Line: props[0].line, Msg: fmt.Sprintf("WSP2: %s declares %d frozen component %s (first: %s, type %s)"+
		" and never mentions wsAnnotation or WsGrid -- Workbench stacks frozen children on the diagonal; place them at"+
		" started()/stationStarted() with a grid position, added if absent with Flags.READONLY, in slot order"+
		" (types/logic-authoring.md §Wire-sheet placement)", typ, len(props), noun, props[0].name, props[0].typ)}, true
}
