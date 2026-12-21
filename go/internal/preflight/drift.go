package preflight

import (
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/findwalk"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// versionDrift warns when a related tree declares a higher defaultModuleVersion("X.Y.Z") than the gradle
// root: the siblings of its parent, then of the next two ancestors (3 levels), each tree's version being
// the first one in its *.gradle.kts files down to depth 3; `<repo>-worktrees/` checkouts and the gradle root's
// own ancestors are skipped. The walk stays inside the tree of the gradle root: it stops at a shared directory
// (sharedDir) and skips, without a line, a directory it cannot read [ev: retro build-kit-bench-session Δ16].
// The comparison is there for another checkout of a module that is ahead of the one being built, so only a
// related tree is compared (relation, #1749). WARN only [ev: retro B832].
func (r *run) versionDrift() {
	if r.win {
		return
	}
	kts := gradleKts(r.gr)
	mine, modules := treeVersion(kts), moduleNames(kts)
	if mine == "" {
		return
	}
	repo := repoRoot(r.gr)
	parent := lint.Dirname(r.gr)
	for lvl := 0; lvl < 3 && lint.IsDir(parent) && !sharedDir(parent); lvl++ {
		for _, sib := range globDirs(parent) {
			if sib == r.gr || notASibling(sib, r.gr) {
				continue
			}
			sibKts := gradleKts(sib)
			v := treeVersion(sibKts)
			if v == "" || !versionLess(mine, v) {
				continue
			}
			if why := relation(sib, moduleNames(sibKts), modules, lvl == 0, repo); why != "" {
				r.row("WARN", "version-drift", r.gr+" version "+mine+" < sibling "+sib+" version "+v+" ("+why+")")
			}
		}
		next := lint.Dirname(parent)
		if next == parent {
			break
		}
		parent = next
	}
}

// relation is what makes the sibling's version comparable with the gradle root's: a module both trees build,
// else the directory or the repository they share. "" when they are unrelated.
func relation(sib string, theirs, mine []string, sameDir bool, repo string) string {
	for _, m := range theirs {
		if slices.Contains(mine, m) {
			return "same module " + m
		}
	}
	switch {
	case sameDir:
		return "same directory"
	case repo != "" && repoRoot(sib) == repo:
		return "same repository " + repo
	}
	return ""
}

// repoRoot is the nearest directory from dir upwards that holds a `.git` entry (a directory, or the file of a
// worktree); "" when there is none below a shared directory: a home under version control relates nothing.
func repoRoot(dir string) string {
	for d := strings.TrimRight(dir, "/"); !sharedDir(d); d = lint.Dirname(d) {
		if _, err := os.Lstat(d + "/.git"); err == nil {
			return d
		}
		if lint.Dirname(d) == d {
			break
		}
	}
	return ""
}

// sharedDir says whether dir holds other people's trees, not the siblings of a module: the filesystem root, the
// temporary directories and the home directory. The drift walk does not look at their entries.
func sharedDir(dir string) bool {
	dir = strings.TrimRight(dir, "/")
	if dir == "" {
		return true // the filesystem root
	}
	home, _ := os.UserHomeDir()
	for _, shared := range []string{"/tmp", "/var/tmp", os.TempDir(), home} {
		if shared != "" && dir == strings.TrimRight(shared, "/") {
			return true
		}
	}
	return false
}

// notASibling says whether sib is another checkout of the same repository (a `<repo>-worktrees/` directory) or
// an ancestor of the gradle root (the repository root holding it): neither is a sibling module, so a newer
// version there is no drift [ev: retro kit-followups-rare-cases Δ3].
func notASibling(sib, gradleRoot string) bool {
	return strings.HasSuffix(sib, "-worktrees") || strings.HasPrefix(gradleRoot, sib+"/")
}

// gradleKts is every *.gradle.kts (any file type, symlinks read through) that `find -H <dir> -maxdepth 3`
// lists, in its order. A directory it cannot read is skipped without a line.
func gradleKts(dir string) []string {
	var kts []string
	findwalk.Walk(dir, true, 3, func(e findwalk.Entry) bool {
		if ok, _ := path.Match("*.gradle.kts", e.Name); ok {
			kts = append(kts, e.Path)
		}
		return true
	}, func(string, error) {})
	return kts
}

// treeVersion is the first quoted X.Y.Z on a line holding defaultModuleVersion, over the files of a tree.
func treeVersion(kts []string) string {
	for _, f := range kts {
		b, _ := os.ReadFile(f) // a directory or an unreadable file holds no line, as for grep
		for _, ln := range strings.Split(grepText(b), "\n") {
			if v := quotedVersion.FindString(ln); v != "" && strings.Contains(ln, "defaultModuleVersion") {
				return strings.Trim(v, `"`)
			}
		}
	}
	return ""
}

// moduleNames are the modules a tree builds: the <name> of each <name>-<profile>.gradle.kts it holds.
func moduleNames(kts []string) []string {
	var names []string
	for _, f := range kts {
		if m := partGradle.FindStringSubmatch(path.Base(f)); m != nil {
			names = append(names, m[1])
		}
	}
	return names
}

var partGradle = regexp.MustCompile(`^(.+)-(?:rt|ux|wb|se|doc)\.gradle\.kts$`)

// versionLess is `sort -V` placing a strictly before b, for two X.Y.Z strings: numeric per component,
// equal values ordered bytewise (sort's last-resort compare).
func versionLess(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := range pa {
		x, y := strings.TrimLeft(pa[i], "0"), strings.TrimLeft(pb[i], "0")
		if len(x) != len(y) {
			return len(x) < len(y)
		}
		if x != y {
			return x < y
		}
	}
	return a < b
}
