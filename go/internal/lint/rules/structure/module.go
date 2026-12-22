package structure

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/signingprofile"
	"github.com/angeles725/niagara-tools/go/internal/strerror"
)

var (
	// L12 asks only for the machine-independent half of the JDK pin (R10-D8): the paths are host keys.
	jdkAuto   = regexp.MustCompile(`^[[:space:]]*org\.gradle\.java\.installations\.auto-detect[[:space:]]*=[[:space:]]*false[[:space:]]*$`)
	pluginLit = regexp.MustCompile(`^[[:space:]]*val[[:space:]]+gradlePluginVersion[[:space:]]*(:[[:space:]]*String[[:space:]]*)?=[[:space:]]*"`)
)

// jdkPin is L12: the module root's gradle.properties declares org.gradle.java.installations.auto-detect=false,
// uncommented. The paths key is a host build-location key and may live in the user-level file (R10-D8).
func (s *scan) jdkPin() {
	p := s.root + "/gradle.properties"
	if !lint.IsFile(p) {
		return
	}
	if !grep(s.lines(p), jdkAuto) {
		s.row(lint.Unset, s.rel(p), "L12: absent/commented org.gradle.java.installations.auto-detect=false (pin it in the repo; the JDK paths go in the user-level gradle.properties)")
	}
}

// siblingHomes is L13: the first niagara_home= of each <group>/*/gradle.properties (the group being the
// root's parent) must agree; every sibling that sets one gets a row when two or more differ.
func (s *scan) siblingHomes() {
	group := lint.Dirname(s.root)
	if group == s.root || !lint.IsDir(group) {
		return
	}
	entries, _ := os.ReadDir(group) // an unreadable group lists nothing, as the bash glob did
	type home struct{ val, path string }
	var homes []home
	distinct := map[string]bool{}
	for _, e := range entries {
		p := group + "/" + e.Name() + "/gradle.properties"
		if strings.HasPrefix(e.Name(), ".") || !lint.IsFile(p) {
			continue
		}
		for _, ln := range s.lines(p) {
			if val, ok := strings.CutPrefix(ln, "niagara_home="); ok {
				if val != "" {
					homes = append(homes, home{val, p})
					first, _, _ := strings.Cut(val, "\t") // awk -F'\t' '{print $1}'
					distinct[first] = true
				}
				break
			}
		}
	}
	if len(distinct) < 2 || len(homes) < 2 {
		return
	}
	for _, h := range homes {
		// IFS=<tab> read -r v p: leading tabs dropped, v ends at the next tab, p is the rest.
		line := strings.Trim(h.val+"\t"+h.path, "\t")
		v, p, _ := strings.Cut(line, "\t")
		p = strings.TrimLeft(p, "\t")
		s.row(lint.Unset, strings.TrimPrefix(p, group+"/"), "L13: divergent niagara_home across sibling gradle.properties (value: "+v+")")
	}
}

// pluginPin is L14, L15 and L16 over the gradle root: the root's own settings.gradle.kts, else the nearest
// ancestor's (the walk stops at a directory holding .git). L14: it may not pin gradlePluginVersion to a
// literal, matched on the script's code lines (comments and literal contents out). L15: the build.gradle.kts
// beside it, when it applies the signing plugin, carries the block. L16: the signing profile its gradle.properties
// names keeps a safe validity/refresh margin.
func (s *scan) pluginPin() {
	settings := ""
	for dir := s.root; ; {
		if p := dir + "/settings.gradle.kts"; lint.IsFile(p) {
			settings = p
			break
		}
		if lint.IsDir(dir + "/.git") {
			break
		}
		up := lint.Dirname(dir)
		if up == dir {
			break
		}
		dir = up
	}
	if settings == "" {
		return
	}
	if !s.signingOnly {
		s.lineRows(settings, s.kotlinLines(settings), pluginLit, `L14: hardcoded gradlePluginVersion literal (use providers.gradleProperty("niagaraPluginVersion").getOrElse(...) so -PniagaraPluginVersion applies)`)
	}
	gradleRoot := strings.TrimSuffix(settings, "/settings.gradle.kts")
	if build := gradleRoot + "/build.gradle.kts"; lint.IsFile(build) {
		s.signing(build)
	}
	if !s.signingOnly {
		s.signingMargin(gradleRoot)
	}
}

// signingMargin is L16 on the gradle root: its gradle.properties names, through niagaraSigningProfile, a
// LocalSigningProfile whose validity - refresh is below signingprofile.MinMargin, so the signing plugin re-mints the
// key at every signing (the rule run-niagara-test enforces too, go/internal/signingprofile). A relative path
// resolves against the gradle root, as layout.projectDirectory.file does; the user-level gradle.properties is out of
// a source lint's scope. No property is no row; a named profile that does not exist is a WARN (margin unchecked);
// one the lint cannot read or parse fails the run (exit 3), never a pass.
func (s *scan) signingMargin(gradleRoot string) {
	props := gradleRoot + "/gradle.properties"
	data, err := lint.ReadSidecar(props)
	if errors.Is(err, fs.ErrNotExist) {
		return
	} else if err != nil {
		s.fail(errors.New("cannot scan " + props + ": " + strerror.Text(err)))
		return
	}
	name, ok := signingprofile.GradleProperty(data, signingprofile.Property)
	if !ok || name == "" {
		return
	}
	profile := name
	if !filepath.IsAbs(profile) {
		profile = gradleRoot + "/" + profile
	}
	b, err := lint.ReadSidecar(profile)
	if errors.Is(err, fs.ErrNotExist) {
		s.row(lint.Warn, props, "L16: "+signingprofile.Property+" names "+profile+", which does not exist — signing-profile validity/refresh margin unchecked")
		return
	} else if err != nil {
		s.fail(errors.New("cannot scan " + profile + ": " + strerror.Text(err)))
		return
	}
	p, err := signingprofile.Parse(b)
	if err != nil {
		s.fail(errors.New("cannot scan " + profile + ": " + err.Error()))
		return
	}
	if why := p.Refusal(); why != "" {
		s.row(lint.Unset, props, "L16: "+signingprofile.Property+" names the "+signingprofile.LocalType+" "+profile+" with "+why)
	}
}
