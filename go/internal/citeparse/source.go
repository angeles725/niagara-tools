package citeparse

import (
	"regexp"
	"strings"
)

var (
	className  = regexp.MustCompile(`^[A-Z][A-Za-z0-9_$]*$`)
	jarVersion = regexp.MustCompile(`^\d+(?:\.\d+){3}$`)
	aliasEq    = regexp.MustCompile("`([A-Z]{1,3})=([\\w./-]+)`")
	aliasDir   = regexp.MustCompile("`([A-Z]{1,3})/` = `([\\w./-]+)`")
	aliasCited = regexp.MustCompile("`([\\w./-]+)`, cited `([A-Z]{1,3}):`")
	aliasHelp  = regexp.MustCompile("\\b([A-Z]{1,3})\\s+=\\s+niagara-help\\s+(\\d+(?:\\.\\d+)+)\\s+`([\\w./-]+)`")
	copyWords  = map[string]bool{"vineflower": true, "decompiled": true, "extracted": true}
)

// maxAliasDepth bounds the expansion of an alias defined by another (`V=R/vineflower`).
const maxAliasDepth = 3

// aliases reads the per-card path aliases: `V=dir`, `G/` = `dir`, (`file`, cited `CL:`), and a legend
// GD = niagara-help <ver> `dir/`, that may wrap a line.
func aliases(lines []string, fenced []bool) map[string]string {
	m := map[string]string{}
	var prose []string
	for i, l := range lines {
		if fenced[i] {
			continue
		}
		prose = append(prose, l)
		for _, re := range []*regexp.Regexp{aliasEq, aliasDir} {
			for _, s := range re.FindAllStringSubmatch(l, -1) {
				m[s[1]] = strings.TrimSuffix(s[2], "/")
			}
		}
		for _, s := range aliasCited.FindAllStringSubmatch(l, -1) {
			m[s[2]] = s[1]
		}
	}
	for _, s := range aliasHelp.FindAllStringSubmatch(strings.Join(prose, " "), -1) {
		m[s[1]] = "niagara-help/versions/" + s[2] + "/" + strings.TrimSuffix(s[3], "/")
	}
	return m
}

// expand rewrites `X/rest` to `<alias X>/rest` and a bare `X` to its alias, through aliases of aliases,
// and an ASCII `...` segment to the `…` ellipsis.
func expand(path string, aliases map[string]string) string {
	for i := 0; i < maxAliasDepth; i++ {
		head, rest, slash := strings.Cut(path, "/")
		a, ok := aliases[head]
		if !ok {
			break
		}
		if path = a; slash {
			path = a + "/" + rest
		}
	}
	if rest, ok := strings.CutPrefix(path, ".../"); ok {
		path = "…/" + rest
	}
	return strings.ReplaceAll(path, "/.../", "/…/")
}

// sourceClause reads a clause that names a source file: code, javap, devguide, guide, niagara-help, mem,
// or a path relative to a root (with lines, a § heading, or test names that must appear in it).
func sourceClause(c, word, rest string, aliases map[string]string) []Pointer {
	f := strings.Fields(rest)
	switch word {
	case "code":
		return codeClause(c, f, rest, aliases)
	case "vineflower":
		if len(f) == 0 || !looksPath(strings.Trim(f[0], "`")) {
			return unparsed(c, "no file named")
		}
		return []Pointer{inTarget("", pathPointer(Vineflower, rest, aliases, c))}
	case "devguide", "guide":
		if len(f) == 0 {
			return unparsed(c, "no file named")
		}
		return []Pointer{pathPointer(Kind(word), rest, aliases, c)}
	case "niagara-help":
		if len(f) < 2 {
			return unparsed(c, "niagara-help needs <version> <path>")
		}
		p := pathPointer(Help, strings.Join(f[1:], " "), aliases, c)
		p.Version = f[0]
		return []Pointer{p}
	case "javap":
		return javapClause(c, f)
	case "mem", "memory":
		if len(f) == 0 {
			return unparsed(c, "no memory named")
		}
		return []Pointer{{Kind: Mem, Target: strings.TrimSuffix(f[0], ".md"), Notes: f[1:], Raw: c}}
	}
	if looksPath(word) {
		if why := notAPath(word); why != "" {
			return unparsed(c, why)
		}
		return []Pointer{pathPointer(Path, c, aliases, c)}
	}
	return unparsed(c, "kind not covered")
}

// codeClause reads `code <path>`, `code <module> <Class|path>`, `code javap <jar>` and the decompiled form
// `code <module> vineflower <path>`; f is rest's fields.
func codeClause(c string, f []string, rest string, aliases map[string]string) []Pointer {
	for i := range f {
		f[i] = strings.Trim(f[i], "`,;")
	}
	if len(f) >= 3 && copyWords[f[1]] && looksPath(f[2]) {
		p := inTarget(f[0], pathPointer(Vineflower, strings.Join(f[2:], " "), aliases, c))
		if f[1] != "vineflower" {
			p.Kind, p.File = Code, f[1]+"/"+p.File
		}
		return []Pointer{p}
	}
	switch {
	case len(f) == 0:
		return unparsed(c, "no file named")
	case f[0] == "javap":
		return javapClause(c, f[1:])
	case strings.Contains(f[0], ".jar!"):
		return []Pointer{jarEntry(c, f[0], f[1:])}
	case strings.Contains(f[0], "!"):
		return unparsed(c, "archive entry")
	case len(f) >= 2 && !strings.ContainsAny(f[0], "/.:") && className.MatchString(f[1]):
		return []Pointer{{Kind: Code, Target: f[0], File: f[1] + ".java", Notes: f[2:], Raw: c}}
	case len(f) >= 2 && !strings.ContainsAny(f[0], "/.:") && looksPath(f[1]):
		return []Pointer{inTarget(f[0], pathPointer(Code, strings.Join(f[1:], " "), aliases, c))}
	}
	return []Pointer{inTarget("", pathPointer(Code, rest, aliases, c))}
}

// javapClause reads `javap <x.jar>[!entry][ <version>]`, the tag form of the prose "javap of `x.jar`": the
// jar is checked, what javap printed is not. A class name with no jar names nothing to check.
func javapClause(c string, f []string) []Pointer {
	if len(f) == 0 {
		return unparsed(c, "no jar named")
	}
	jar := strings.Trim(f[0], "`,;")
	switch {
	case strings.Contains(jar, ".jar!"):
		return []Pointer{jarEntry(c, jar, f[1:])}
	case !strings.HasSuffix(jar, ".jar"):
		return unparsed(c, "no jar named")
	}
	p := Pointer{Kind: Javap, Target: jar, Notes: f[1:], Raw: c}
	if len(f) > 1 && jarVersion.MatchString(f[1]) {
		p.Version, p.Notes = f[1], f[2:]
	}
	return []Pointer{p}
}

// jarEntry reads `x.jar!entry[:ranges]` as the jar and the entry in it.
func jarEntry(c, word string, notes []string) Pointer {
	jar, entry, _ := strings.Cut(word, ".jar!")
	entry, lines := splitLines(strings.TrimPrefix(entry, "/"))
	return Pointer{Kind: Jar, Target: jar + ".jar", File: entry, Lines: lines, Notes: notes, Raw: c}
}
