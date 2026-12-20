package n4kit

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// markerScript records that a tool ran: --plan-json must never run one.
const markerScript = "#!/usr/bin/env bash\ntouch \"$0.ran\"\necho ran\n"

// stubRepo is a kit root whose seven verb tools only leave a marker when they run.
func stubRepo(t *testing.T) (repo, kit string) {
	t.Helper()
	repo, kit = fakeRepo(t, "scripts/doctor.sh", "build-n4-module-kit/toolbelt/verify-live.sh")
	for _, rel := range append(append([]string{}, tools...), "scripts/doctor.sh", "build-n4-module-kit/toolbelt/verify-live.sh") {
		if err := os.WriteFile(filepath.Join(repo, rel), []byte(markerScript), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return repo, kit
}

func put(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// moduleRoot holds Foo: rt and ux with a gradle file and sources, wb a scaffold (gradle file only), no doc.
func moduleRoot(t *testing.T) string {
	root := t.TempDir()
	put(t, root+"/Foo/Foo-rt/build.gradle", "")
	put(t, root+"/Foo/Foo-rt/src/com/x/BFoo.java", "class BFoo {}")
	put(t, root+"/Foo/Foo-ux/Foo-ux.gradle.kts", "")
	put(t, root+"/Foo/Foo-ux/src/rc/foo.js", "")
	put(t, root+"/Foo/Foo-wb/build.gradle", "")
	return root
}

// snapshot is every path below dir with its mode and content, to prove a plan writes nothing.
func snapshot(t *testing.T, dir string) string {
	t.Helper()
	var rows []string
	err := filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		b, _ := os.ReadFile(p)
		rows = append(rows, p+" "+info.Mode().String()+" "+string(b))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(rows)
	return strings.Join(rows, "\n")
}

type planOut struct {
	Schema, Producer, Mode, Status string
	Revision, Operation, Target    *string
	RawExit                        *int
	SharedExit                     int
	Complete, Truncated            bool
	Profiles                       *struct{ Selected, Required, Absent, Scaffold []string }
	Unknowns, Omissions            []string
	Effects                        struct {
		Station, Local   string
		Planned, Applied []string
		PlannedTotal     int
	}
	Findings []struct{ ID, Profile string }
}

// planCall runs n4kit with args against a stub kit; it fails when a tool ran, the environment was read, stdout is
// not exactly one JSON object line, or the output echoes one of the inputs in noEcho.
func planCall(t *testing.T, noEcho []string, args ...string) (int, planOut, string) {
	t.Helper()
	repo, kit := stubRepo(t)
	var out, errb bytes.Buffer
	reads := 0
	code := Main(args, cli.Stdio{Out: &out, Err: &errb, Getenv: func(string) string { reads++; return kit }})
	if reads != 0 {
		t.Errorf("%q read the environment %d times", args, reads)
	}
	if ran, _ := filepath.Glob(filepath.Join(repo, "*", "*", "*.ran")); len(ran) > 0 {
		t.Errorf("%q ran a tool: %v", args, ran)
	}
	if ran, _ := filepath.Glob(filepath.Join(repo, "scripts", "*.ran")); len(ran) > 0 {
		t.Errorf("%q ran a tool: %v", args, ran)
	}
	if n := strings.Count(out.String(), "\n"); n != 1 || !strings.HasSuffix(out.String(), "}\n") {
		t.Fatalf("%q: stdout is not one JSON line: %q", args, out.String())
	}
	for _, s := range noEcho {
		if s != "" && (strings.Contains(out.String(), s) || strings.Contains(errb.String(), s)) {
			t.Errorf("%q: output echoes %q: %s %s", args, s, out.String(), errb.String())
		}
	}
	var r planOut
	dec := json.NewDecoder(&out)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		t.Fatalf("%q: %v", args, err)
	}
	if r.Schema != "n4.result/v1" || r.Producer != "n4kit" || r.Mode != "plan" || r.RawExit != nil ||
		r.SharedExit != code || r.Effects.Station != "none" || r.Effects.Local != "none" ||
		r.Effects.Applied == nil || len(r.Effects.Applied) != 0 || r.Unknowns == nil || r.Findings == nil ||
		len(r.Omissions) == 0 || r.Target != nil {
		t.Errorf("%q: envelope %+v", args, r)
	}
	return code, r, errb.String()
}

func TestPlanJSONPlansTheAutoDetectedProfiles(t *testing.T) {
	root := moduleRoot(t)
	before := snapshot(t, root)
	code, r, errs := planCall(t, []string{root, "Foo"}, "--plan-json", "build", root, "Foo")
	want := []string{"rt:clean", "rt:slotomatic", "rt:jar", "ux:clean", "ux:slotomatic", "ux:jar"}
	if code != 0 || errs != "" || r.Status != "planned" || *r.Operation != "build" || r.Complete || r.Truncated ||
		strings.Join(r.Effects.Planned, " ") != strings.Join(want, " ") || r.Effects.PlannedTotal != 6 ||
		strings.Join(r.Profiles.Selected, ",") != "rt,ux" || strings.Join(r.Profiles.Scaffold, ",") != "wb" ||
		strings.Join(r.Profiles.Absent, ",") != "doc" || len(r.Profiles.Required) != 0 || r.Profiles.Required == nil ||
		!contains(r.Unknowns, "target") || len(r.Findings) != 1 || r.Findings[0].ID != "profile.scaffold" ||
		r.Findings[0].Profile != "wb" {
		t.Errorf("code %d stderr %q result %+v", code, errs, r)
	}
	if snapshot(t, root) != before {
		t.Errorf("the plan changed the module tree")
	}
}

func TestPlanJSONReportsUnbuildablePlans(t *testing.T) {
	root := moduleRoot(t)
	code, r, errs := planCall(t, []string{root}, "--plan-json", "build", root, "Foo", "rt", "doc")
	if code != 3 || r.Status != "missing_profile" || errs != "n4kit: --plan-json: a requested profile has no directory\n" ||
		strings.Join(r.Profiles.Required, ",") != "rt,doc" || len(r.Profiles.Selected) != 0 ||
		len(r.Effects.Planned) != 0 || len(r.Findings) != 1 || r.Findings[0] != (struct{ ID, Profile string }{"profile.missing", "doc"}) {
		t.Errorf("missing: code %d stderr %q result %+v", code, errs, r)
	}
	empty := t.TempDir()
	put(t, empty+"/Bar/Bar-rt/build.gradle", "")
	code, r, errs = planCall(t, []string{empty}, "--plan-json", "build", empty, "Bar")
	if code != 3 || r.Status != "no_profile" || errs != "n4kit: --plan-json: no buildable profile\n" ||
		len(r.Findings) != 2 || r.Findings[1].ID != "profile.none" {
		t.Errorf("none: code %d stderr %q result %+v", code, errs, r)
	}
}

func TestPlanJSONMarksTruncation(t *testing.T) {
	root := moduleRoot(t)
	code, r, _ := planCall(t, nil, "--plan-json", "build", root, "Foo", "rt", "rt", "rt", "rt", "rt", "rt")
	if code != 0 || r.Status != "planned" || !r.Truncated || len(r.Effects.Planned) != 16 || r.Effects.PlannedTotal != 18 {
		t.Errorf("code %d result %+v", code, r)
	}
}

func TestPlanJSONRejectsUnsafeInputs(t *testing.T) {
	outside := moduleRoot(t)
	link := func(mutate func(root string)) string {
		root := moduleRoot(t)
		mutate(root)
		return root
	}
	cases := []struct {
		name, finding string
		args          func() []string
	}{
		{"module traversal", "input.module", func() []string { r := moduleRoot(t); return []string{r, "../Foo"} }},
		{"module with a slash", "input.module", func() []string { r := moduleRoot(t); return []string{r, "Foo/../Foo"} }},
		{"unknown profile", "input.profile", func() []string { r := moduleRoot(t); return []string{r, "Foo", "se-SECRET"} }},
		{"profile traversal", "input.profile", func() []string { r := moduleRoot(t); return []string{r, "Foo", "../rt"} }},
		{"absent root", "input.root", func() []string { return []string{t.TempDir() + "/nope-SECRET", "Foo"} }},
		{"root is a file", "input.root", func() []string { r := moduleRoot(t); return []string{r + "/Foo/Foo-rt/build.gradle", "Foo"} }},
		{"empty root", "input.root", func() []string { return []string{"", "Foo"} }},
		{"linked module", "input.unsafe-link", func() []string {
			return []string{link(func(r string) { mv(t, r, "/Foo", outside+"/Foo") }), "Foo"}
		}},
		{"linked part", "input.unsafe-link", func() []string {
			return []string{link(func(r string) { mv(t, r, "/Foo/Foo-rt", outside+"/Foo/Foo-rt") }), "Foo"}
		}},
		{"linked sources", "input.unsafe-link", func() []string {
			return []string{link(func(r string) { mv(t, r, "/Foo/Foo-ux/src", outside+"/Foo/Foo-ux/src") }), "Foo", "ux"}
		}},
		{"linked gradle file", "input.unsafe-link", func() []string {
			return []string{link(func(r string) { mv(t, r, "/Foo/Foo-wb/build.gradle", outside+"/Foo/Foo-rt/build.gradle") }), "Foo"}
		}},
		{"dangling build.gradle.kts", "input.unsafe-link", func() []string {
			return []string{link(func(r string) { mv(t, r, "/Foo/Foo-wb/build.gradle.kts", outside+"/nope.gradle.kts") }), "Foo"}
		}},
		{"linked custom gradle file", "input.unsafe-link", func() []string {
			return []string{link(func(r string) {
				must(t, os.Remove(r+"/Foo/Foo-rt/build.gradle"))
				mv(t, r, "/Foo/Foo-rt/Foo-rt.gradle.kts", outside+"/Foo/Foo-rt/build.gradle")
			}), "Foo"}
		}},
		{"dangling custom gradle file", "input.unsafe-link", func() []string {
			return []string{link(func(r string) { mv(t, r, "/Foo/Foo-wb/Foo-wb.gradle.kts", outside+"/nope.gradle.kts") }), "Foo"}
		}},
		{"linked custom gradle file of a requested profile", "input.unsafe-link", func() []string {
			return []string{link(func(r string) { mv(t, r, "/Foo/Foo-ux/Foo-ux.gradle.kts", outside+"/Foo/Foo-ux/Foo-ux.gradle.kts") }), "Foo", "ux"}
		}},
	}
	for _, c := range cases {
		args := c.args()
		code, r, errs := planCall(t, append([]string{"SECRET", outside}, args[:1]...), append([]string{"--plan-json", "build"}, args...)...)
		if code != 2 || r.Status != "rejected" || r.Profiles != nil || len(r.Effects.Planned) != 0 ||
			len(r.Findings) != 1 || r.Findings[0].ID != c.finding || strings.Count(errs, "\n") != 1 {
			t.Errorf("%s: code %d stderr %q result %+v", c.name, code, errs, r)
		}
	}
}

// Links the gradle rule never reads stay as they were: a hidden *.gradle.kts and a non-gradle entry in a part.
func TestPlanJSONKeepsPlanningPastLinksItDoesNotRead(t *testing.T) {
	root := moduleRoot(t)
	mv(t, root, "/Foo/Foo-rt/.Foo-rt.gradle.kts", root+"/nope")
	mv(t, root, "/Foo/Foo-ux/notes.txt", root+"/nope")
	code, r, errs := planCall(t, []string{root}, "--plan-json", "build", root, "Foo")
	if code != 0 || errs != "" || r.Status != "planned" || strings.Join(r.Profiles.Selected, ",") != "rt,ux" {
		t.Errorf("code %d stderr %q result %+v", code, errs, r)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// mv replaces root+rel with a symbolic link to target.
func mv(t *testing.T, root, rel, target string) {
	t.Helper()
	if err := os.RemoveAll(root + rel); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, root+rel); err != nil {
		t.Fatal(err)
	}
}

func TestPlanJSONUsage(t *testing.T) {
	root := moduleRoot(t)
	many := []string{"--plan-json", "build", root, "Foo", "rt", "rt", "rt", "rt", "rt", "rt", "rt", "rt", "rt"}
	for _, c := range []struct {
		args []string
		op   string
	}{
		{[]string{"--plan-json"}, ""},
		{[]string{"--plan-json", "deploy", root, "Foo"}, ""},
		{[]string{"--plan-json", "frob-SECRET"}, ""},
		{[]string{"--plan-json", "--help", "x"}, ""},
		{[]string{"--plan-json", "build", root}, "build"},
		{[]string{"--plan-json", "build", root, "Foo", "--help"}, "build"},
		{many, "build"},
	} {
		code, r, errs := planCall(t, []string{"SECRET", root}, c.args...)
		op := ""
		if r.Operation != nil {
			op = *r.Operation
		}
		if code != 2 || r.Status != "usage" || op != c.op || r.Profiles != nil || len(r.Findings) != 1 ||
			r.Findings[0].ID != "input.usage" || !strings.HasPrefix(errs, "n4kit: --plan-json: ") {
			t.Errorf("%q: code %d stderr %q result %+v", c.args, code, errs, r)
		}
	}
}

func TestPlanJSONHelpIsSelfContainedAndLegacyHelpIsUnchanged(t *testing.T) {
	_, kit := stubRepo(t)
	for _, flag := range []string{"--help", "-h"} {
		code, out, errs := run(t, kit, "--plan-json", flag)
		if code != 0 || errs != "" || out != planHelp || !strings.Contains(out, "never runs a tool") {
			t.Errorf("%s: %d %q %q", flag, code, out, errs)
		}
	}
	for _, args := range [][]string{{"--help"}, {"completion", "bash"}, {"exit-codes"}, {"exit-codes", "--markdown"}} {
		if _, out, _ := run(t, kit, args...); strings.Contains(out, "plan-json") {
			t.Errorf("%q now mentions --plan-json", args)
		}
	}
}

// Legacy: --plan-json is recognised only as the first argument; elsewhere it is an unknown verb or a tool argument.
func TestPlanJSONElsewhereKeepsTheLegacyDispatch(t *testing.T) {
	_, kit := fakeRepo(t)
	t.Parallel()
	code, out, errs := run(t, kit, "--shared-exit", "--plan-json", "build")
	if code != 2 || out != "" || !strings.Contains(errs, `unknown verb "--plan-json"`) {
		t.Errorf("--shared-exit --plan-json: %d %q %q", code, out, errs)
	}
	code, out, _ = run(t, kit, "deploy", "--plan-json", "x")
	if code != 0 || out != "ran ng-deploy.sh [--plan-json x]\n" {
		t.Errorf("deploy --plan-json: %d %q", code, out)
	}
}

func TestPlanJSONDocCarriesTheHelp(t *testing.T) {
	checkHelpPage(t, "PLAN-JSON.md", "--plan-json", planHelp)
}

// Like TestCommittedTableIsCurrent, check docs only on request. Source-only
// exports can run ordinary tests; dispatch exports must carry the two pages.
func checkHelpPage(t *testing.T, name, flag, help string) {
	t.Helper()
	if os.Getenv("N4KIT_CHECK") != "1" {
		t.Skipf("advisory: set N4KIT_CHECK=1 to compare n4-platform/docs/%s with the help", name)
	}

	// go test starts in go/internal/n4kit. Never search the checkout for a fallback.
	gomod := filepath.Join("..", "..")
	if err := filepath.WalkDir(gomod, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && entry.Name() == name {
			t.Errorf("unexpected copy at %s; keep only n4-platform/docs/%s", path, name)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	page := filepath.Join(gomod, "..", "n4-platform", "docs", name)
	got, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(got), "```text\n"+help+"```\n") != 1 {
		t.Errorf("%s must carry the current n4kit %s --help text exactly once", page, flag)
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
