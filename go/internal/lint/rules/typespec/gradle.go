package typespec

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

const depGuide = " (types/module-wiring.md § 4.9)"

// The dependency forms of a part build script (types/module-wiring.md § 1): api(":baja"), api(":control-rt"),
// project(":mymod-rt"), and the floor forms ":baja:4.14.0" and "Tridium:alarm-rt:4.12". A third-party coordinate
// ("group:artifact:1.0") has a group other than Tridium and is not read.
var (
	depRe  = regexp.MustCompile(`"(?:Tridium)?:([A-Za-z][A-Za-z0-9_-]*)(?::([0-9][0-9.]*))?"`)
	nameRe = regexp.MustCompile(`moduleName\.set\(\s*"([^"]+)"`)
)

// dependency is one declared module with the floor written beside it ("" when none) and its line.
type dependency struct {
	module, floor string
	line          int
}

// script is a part build script (one with a moduleManifest block): the module it makes and what it declares.
type script struct {
	module string
	deps   []dependency
}

// declares says whether the script names the module (the -rt/-ux/-wb part of it, whichever).
func (s *script) declares(module string) bool {
	for _, d := range s.deps {
		if part.ReplaceAllString(d.module, "$1") == module {
			return true
		}
	}
	return false
}

// readScript parses the lines of a *.gradle.kts; ok is false for a script with no moduleManifest (a root script).
func readScript(lines []string) (s script, ok bool) {
	for i, line := range lines {
		if at := strings.Index(line, "//"); at >= 0 && strings.Count(line[:at], `"`)%2 == 0 {
			line = line[:at]
		}
		ok = ok || strings.Contains(line, "moduleManifest")
		if m := nameRe.FindStringSubmatch(line); m != nil {
			s.module = m[1]
		}
		for _, m := range depRe.FindAllStringSubmatch(line, -1) {
			s.deps = append(s.deps, dependency{m[1], m[2], i + 1})
		}
	}
	return s, ok
}

// scriptOf is the build script of the part that holds path: the part scripts of the nearest directory above it that
// has any, merged; nil when there is none within six levels. The answer is kept per directory of path.
func (st *state) scriptOf(path string) *script {
	start, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return nil
	}
	if s, seen := st.scripts[start]; seen {
		return s
	}
	var found *script
	for dir, i := start, 0; i < 6 && found == nil && dir != filepath.Dir(dir); i, dir = i+1, filepath.Dir(dir) {
		found = partScripts(dir)
	}
	st.scripts[start] = found
	return found
}

// partScripts merges the part scripts (*.gradle.kts with a moduleManifest) of dir; nil when it has none.
func partScripts(dir string) (merged *script) {
	files, _ := filepath.Glob(filepath.Join(dir, "*.gradle.kts"))
	for _, g := range files {
		data, err := os.ReadFile(g)
		if err != nil {
			continue
		}
		lines, _ := javasrc.Lines(strings.NewReader(string(data)))
		if s, ok := readScript(lines); ok {
			if merged == nil {
				merged = &script{}
			}
			merged.module = s.module
			merged.deps = append(merged.deps, s.deps...)
		}
	}
	return merged
}

// undeclared is the finding for a type of a registry module that the part's build script does not declare: javac
// finds a type only through a declared dependency (the flat-file repositories carry no transitive ones), and the
// module.xml the plugin writes lists only the declared ones. baja and nre come with the plugins; the module's own
// types and its own sibling parts are not judged; a file with no build script above it is not judged.
func (r rule) undeclared(path, module, typ string, line int) (lint.Finding, bool) {
	s := r.st.scriptOf(path)
	if s == nil || module == "baja" || module == "nre" || module == s.module || r.own.Types[module] != nil ||
		s.declares(module) {
		return lint.Finding{}, false
	}
	name := module
	if p := r.x.Modules[module].Profile; p != "" {
		name += "-" + p
	}
	return lint.Finding{Line: line, Severity: lint.Warn, Msg: module + ":" + typ + " is a type of module " +
		module + ", which the build script of this part does not declare (api(\":" + name + "\"))" + depGuide}, true
}

// gradle judges the floors a part script writes against the version of the module the index says the target
// provides: a floor above it cannot load there (FAIL); a floor below its major.minor leaves the API added since
// unchecked (WARN). A dependency written with no floor takes the plugin's and is not judged.
func (r rule) gradle(f *javasrc.File) (out []lint.Finding) {
	s, ok := readScript(f.Raw)
	if !ok {
		return nil // a root script's dependencies are no part's floor
	}
	for _, d := range s.deps {
		mod := part.ReplaceAllString(d.module, "$1")
		have := r.x.Modules[mod].Version
		if d.floor == "" || have == "" {
			continue
		}
		fd := lint.Finding{Line: d.line, Severity: lint.Warn}
		switch cmp := compareFloor(d.floor, have); {
		case cmp > 0:
			fd.Severity = lint.Fail
			fd.Msg = d.module + " floor " + d.floor + " is above " + have + ", the " + mod + " version of the " +
				r.x.Version + " install: the module cannot load there"
		case cmp < 0:
			fd.Msg = d.module + " floor " + d.floor + " is below " + have + ", the " + mod + " version of the " +
				r.x.Version + " install: API added since " + d.floor + " is not checked, pin the floor you built against"
		default:
			continue
		}
		out = append(out, fd)
	}
	return out
}

// compareFloor is 1 when floor is above have over the components floor writes, -1 when its major.minor is below
// have's, else 0 (an equal or longer have, or a lower patch of the same major.minor).
func compareFloor(floor, have string) int {
	f, h := strings.Split(floor, "."), strings.Split(have, ".")
	num := func(p []string, i int) int {
		n := 0
		if i < len(p) {
			n, _ = strconv.Atoi(p[i])
		}
		return n
	}
	for i := range f {
		if a, b := num(f, i), num(h, i); a != b {
			if a > b {
				return 1
			} else if i < 2 {
				return -1
			}
			return 0
		}
	}
	return 0
}
