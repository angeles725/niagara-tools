package bogaudit

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/htmltext"
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

// srcSlot is one @NiagaraProperty: its flags expression and MIN facet (hasMin false: none).
type srcSlot struct {
	flags  string
	min    float64
	hasMin bool
}

// sources is what --source-dir declares, keyed by class name (the .java file name): the slots and the
// action flag letters of each class, its direct superclass, and every slot a .set("SLOT", ...) writes.
type sources struct {
	slots   map[string]*omap[srcSlot]
	actions map[string]*omap[string]
	extends map[string]string
	writes  map[string]bool
}

var (
	setCall = regexp.MustCompile(`\.set\(\s*"([^"]+)"\s*,`)
	nameArg = regexp.MustCompile(`name\s*=\s*"([^"]+)"`)
	// flagsArg is a flags= expression: names joined by "|", spaces around each "|" allowed (Flags.SUMMARY |
	// Flags.TRANSIENT); the python pattern stopped at the first space and lost every flag after it.
	flagsArg     = regexp.MustCompile(`flags\s*=\s*([A-Za-z_][A-Za-z0-9_.]*(?:\s*\|\s*[A-Za-z_][A-Za-z0-9_.]*)*)`)
	minDouble    = regexp.MustCompile(`BFacets\.MIN[^,)]*,\s*BDouble\.make\(\s*(-?[0-9.]+)[dDfFlL]?\s*\)`)
	minSeconds   = regexp.MustCompile(`BFacets\.MIN[^,)]*,\s*BRelTime\.makeSeconds\(\s*([0-9]+)[lL]?\s*\)`)
	actionFlag   = regexp.MustCompile(`flags\s*=\s*Flags\.(\w+)`)
	actionLetter = map[string]string{"HIDDEN": "h", "OPERATOR": "o", "READONLY": "r", "SUMMARY": "s", "TRANSIENT": "t"}
)

// scanSources walks dir as os.walk did: each directory's files in name order, then its sub-directories
// in name order, dot-directories skipped (D9b), symlinked directories not entered. A dir that is not a
// directory, or a directory under it that cannot be listed, is an error: os.walk skipped them silently,
// and an empty source tree turned every bog slot into a CHECK5 ghost. An unreadable file is passed over.
func scanSources(dir string) (*sources, error) {
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return nil, fmt.Errorf("--source-dir is not a directory: %s", dir)
	}
	s := &sources{slots: map[string]*omap[srcSlot]{}, actions: map[string]*omap[string]{},
		extends: map[string]string{}, writes: map[string]bool{}}
	return s, s.walk(dir)
}

func (s *sources) walk(dir string) error {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("cannot read %s: %s", dir, strerror.Text(err))
	}
	var dirs []string
	for _, e := range ents {
		p := filepath.Join(dir, e.Name())
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
				dirs = append(dirs, p)
			}
			continue
		}
		if strings.HasSuffix(e.Name(), ".java") {
			if data, err := os.ReadFile(p); err == nil {
				s.file(strings.TrimSuffix(e.Name(), ".java"), htmltext.Decode(data))
			}
		}
	}
	for _, d := range dirs {
		if err := s.walk(d); err != nil {
			return err
		}
	}
	return nil
}

// file reads one class: its extends clause, its .set("SLOT", ...) writes, and each @NiagaraProperty or
// @NiagaraAction annotation (javasrc.Annotations; one never closed is still read). All of it is read on
// javasrc.Strip's code (comments blanked, line numbers kept): the python scanner read raw lines, so an
// annotation or a .set( left in a comment counted as a declared slot or a servlet write.
func (s *sources) file(cls, content string) {
	lines, _ := javasrc.Strip(strings.Split(content, "\n"))
	code := strings.Join(lines, "\n")
	if m := regexp.MustCompile(`\bclass\s+` + regexp.QuoteMeta(cls) + `\s+extends\s+(\w+)`).FindStringSubmatch(code); m != nil {
		s.extends[cls] = m[1]
	}
	for _, m := range setCall.FindAllStringSubmatch(code, -1) {
		s.writes[m[1]] = true
	}
	for _, a := range javasrc.Annotations(lines, opensSlot) {
		s.annotation(cls, a.Code)
	}
}

// opensSlot takes an annotation only with its "(" on the name's line: bog-audit never read a bare name whose
// arguments start below it, and CHECK5's severity depends on that.
func opensSlot(code string) bool {
	return (javasrc.OpensProperty(code) || strings.Contains(code, "@NiagaraAction")) && strings.Contains(code, "(")
}

// annotation records one named @NiagaraProperty or @NiagaraAction of cls.
func (s *sources) annotation(cls, buf string) {
	nm := nameArg.FindStringSubmatch(buf)
	switch {
	case nm == nil:
	case strings.Contains(buf, "@NiagaraProperty"):
		s.property(cls, nm[1], buf)
	default:
		letter := "o" // an action with no flags is operator-visible
		if fm := actionFlag.FindStringSubmatch(buf); fm != nil {
			w := strings.ToUpper(fm[1])
			if letter = actionLetter[w]; letter == "" {
				letter = strings.ToLower(w[:1])
			}
		}
		classMap(s.actions, cls).set(nm[1], letter)
	}
}

func (s *sources) property(cls, name, buf string) {
	var sl srcSlot
	if fm := flagsArg.FindStringSubmatch(buf); fm != nil {
		sl.flags = fm[1]
	}
	if m := minDouble.FindStringSubmatch(buf); m != nil {
		sl.min, sl.hasMin = pyFloat(m[1])
	}
	if m := minSeconds.FindStringSubmatch(buf); m != nil && !sl.hasMin {
		if v, ok := pyFloat(m[1]); ok {
			sl.min, sl.hasMin = v*1000, true
		}
	}
	classMap(s.slots, cls).set(name, sl)
}

func classMap[V any](m map[string]*omap[V], cls string) *omap[V] {
	if m[cls] == nil {
		m[cls] = &omap[V]{}
	}
	return m[cls]
}
