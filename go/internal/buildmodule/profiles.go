package buildmodule

import (
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"
	"syscall"

	"github.com/angeles725/niagara-tools/go/internal/findwalk"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

const msgPartUnreadable = "build.sh: profile dir cannot be read: %s"

// selectProfiles decides which <MOD>-<profile> projects gradle builds (PlanProfiles): --profiles as given, else
// every rt/ux/wb/doc directory with a gradle file AND sources. A gradle file alone is a scaffold (a client A -wb
// one has no sources): it is reported and skipped.
func (b *build) selectProfiles() int {
	if path := UnreadablePart(b.profileRequest()); path != "" {
		b.warn(msgPartUnreadable, path)
		return ExitEnv
	}
	plan := PlanProfiles(b.profileRequest())
	for _, p := range plan.Scaffold {
		b.say(msgSkipScaffold, b.opt.mod, p)
	}
	switch plan.Status {
	case ProfilesNone:
		b.warn(msgNoProfile, b.root, b.opt.mod)
		return ExitEnv
	case ProfilesMissing:
		b.warn(msgProfileMissing, b.profileDir(plan.Absent[0]))
		return ExitEnv
	}
	b.profiles = plan.Selected
	if !b.profileRequest().Explicit {
		b.warnPartsNotBuilt()
	}
	return proceed
}

// UnreadablePart is the first directory of the parts r considers that is there and cannot be read, or "":
// PlanProfiles reports such a part as absent or as a scaffold.
func UnreadablePart(r ProfileRequest) string {
	considered := autoProfiles
	if r.Explicit {
		considered = r.Requested
	}
	module := &build{root: r.Root, opt: options{mod: r.Module}}
	unreadable := ""
	note := func(path string, err error) {
		if unreadable == "" && err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) {
			unreadable = path
		}
	}
	for _, p := range considered {
		dir := module.profileDir(p)
		_, err := os.ReadDir(dir)
		note(dir, err)
		findwalk.Walk(dir+"/src", false, findwalk.NoLimit, func(findwalk.Entry) bool { return true }, note)
	}
	return unreadable
}

// warnPartsNotBuilt names each part with a <MOD>-<profile>.gradle.kts that this auto-detected build leaves out
// (#1745). A test part (its profile name holds "test") is not one a delivery is missing.
func (b *build) warnPartsNotBuilt() {
	entries, _ := os.ReadDir(b.root + "/" + b.opt.mod) // the selected parts were just read from it
	for _, e := range entries {
		p, ok := strings.CutPrefix(e.Name(), b.opt.mod+"-")
		if !ok || slices.Contains(b.profiles, p) || strings.Contains(strings.ToLower(p), "test") ||
			!lint.IsFile(b.profileDir(p)+"/"+b.jarName(p)+".gradle.kts") {
			continue
		}
		why := whyNotDetected
		if slices.Contains(autoProfiles, p) {
			why = whyNoSources
		}
		b.warn(msgPartNotBuilt, b.jarName(p), why, strings.Join(append(slices.Clone(b.profiles), p), ","))
	}
}

// profileRequest is the planning input of this run; an empty --profiles auto-detects, as no --profiles does.
func (b *build) profileRequest() ProfileRequest {
	return ProfileRequest{Root: b.root, Module: b.opt.mod, Home: b.home, Target: b.opt.target,
		Requested: splitProfiles(b.opt.profiles), Explicit: b.opt.profiles != ""}
}

// tasks are the gradle tasks of the selected profiles: clean, slotomatic and jar of each, in order; the doc
// part has no slotomatic (it registers no type).
func (b *build) tasks() []string {
	var tasks []string
	for _, p := range b.profiles {
		project := ":" + b.jarName(p) + ":"
		if p == docProfile {
			tasks = append(tasks, project+"clean", project+"jar")
			continue
		}
		tasks = append(tasks, project+"clean", project+"slotomatic", project+"jar")
	}
	return tasks
}

// splitProfiles splits a --profiles value as `IFS=, read -r -a` does: the first line, on every comma, with
// one trailing comma closing the last name instead of adding an empty one. An empty first line names none.
func splitProfiles(list string) []string {
	list, _, _ = strings.Cut(list, "\n")
	if list == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(list, ","), ",")
}

// hasGradleFile reports a build.gradle, a build.gradle.kts or any visible *.gradle.kts in dir.
func hasGradleFile(dir string) bool {
	if lint.IsFile(dir+"/build.gradle") || lint.IsFile(dir+"/build.gradle.kts") {
		return true
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".gradle.kts") && !strings.HasPrefix(e.Name(), ".") {
			return true
		}
	}
	return false
}

// hasSources reports a regular .java, .js or .html file anywhere under dir/src.
func hasSources(dir string) bool {
	if !lint.IsDir(dir + "/src") {
		return false
	}
	found := false
	findwalk.Walk(dir+"/src", false, findwalk.NoLimit, func(e findwalk.Entry) bool {
		if found || e.Dir {
			return !found
		}
		for _, suffix := range sourceSuffixes {
			if strings.HasSuffix(e.Name, suffix) && isRegular(e.Path) {
				found = true
			}
		}
		return true
	}, nil)
	return found
}
