package lint

import "testing"

// The Spec features a port opts into by field: Severity Advisory and Spec.EmptyError
// (expected bytes recorded from toolbelt/lint-silent-protection.sh); Severity Info, Spec.StrictFails and
// Spec.RelPaths (from toolbelt/lint-servlet.sh).

const k20 = "no Java sources found (K20: wrong path or empty scaffold)"

func TestRunAdvisoryNeverExits(t *testing.T) {
	root := tree(t, map[string]string{"A.java": "MARK\n"})
	main := Command(javaSpec(fakeRule{"lint-a", "MARK", Advisory}))
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"alone", []string{"lint-a", root}},
		{"alone --strict", []string{"lint-a", "--strict", root}},
		{"--all --strict", []string{"--all", "--strict", root}},
	} {
		s, o, e := stdio()
		want := "ADVISORY  lint-a  " + root + "/A.java:1  saw: MARK\n"
		if code := main(tc.args, s); code != 0 || o.String() != want || e.Len() != 0 {
			t.Errorf("%s: exit %d out %q err %q, want 0 and %q", tc.name, code, o, e, want)
		}
	}
}

func emptySpec(id string) Spec {
	sp := javaSpec(fakeRule{id, "MARK", Warn})
	sp.EmptyError = EmptyRow{Msg: k20}
	return sp
}

func TestRunEmptyError(t *testing.T) {
	full := tree(t, map[string]string{"A.java": "MARK\n"})
	empty := tree(t, map[string]string{"sub/a.txt": "MARK\n"}) // a file, but none this rule selects
	later := tree(t, map[string]string{"C.java": "MARK\n"})
	other := Spec{Rule: fakeRule{"lint-o", "MARK", Warn}, Usage: "u", Select: Selection{Names: []string{"*.txt"}}}
	named := emptySpec("lint-n")
	named.EmptyError.Check = "n-shape"
	for _, tc := range []struct {
		name  string
		specs []Spec
		roots []string
		want  string
	}{
		{"single empty root", []Spec{emptySpec("lint-e")}, []string{empty},
			"ERROR  lint-e  " + empty + "  " + k20 + "\n"},
		{"check column", []Spec{named}, []string{empty}, "ERROR  n-shape  " + empty + "  " + k20 + "\n"},
		// The bash lint exits on its first empty root: rows before it stay, no later root is scanned.
		{"empty among non-empty roots", []Spec{emptySpec("lint-e")}, []string{full, empty, later},
			"WARN  lint-e  " + full + "/A.java:1  saw: MARK\nERROR  lint-e  " + empty + "  " + k20 + "\n"},
		// The decision is per spec: a rule that selects files there goes on (and errors on its own empty root).
		{"other rules continue", []Spec{emptySpec("lint-e"), other}, []string{empty, later},
			"ERROR  lint-e  " + empty + "  " + k20 + "\nWARN  lint-o  " + empty + "/sub/a.txt:1  saw: MARK\n" +
				"ERROR  lint-o  " + later + "  no *.txt sources found (wrong path or empty source tree)\n"},
	} {
		s, o, e := stdio()
		if code := Run(tc.specs, "n4lint", Args{Strict: true, Roots: tc.roots}, s); code != 3 || o.String() != tc.want || e.Len() != 0 {
			t.Errorf("%s: exit %d out %q err %q, want 3 and %q", tc.name, code, o, e, tc.want)
		}
	}
	s, o, _ := stdio()
	if code := Run([]Spec{emptySpec("lint-e")}, "lint-e", Args{Roots: []string{full}}, s); code != 0 || o.Len() == 0 {
		t.Errorf("non-empty root: exit %d out %q, want 0 and its rows", code, o)
	}
}

// TestRunEmptyErrorWalkErrorWins: scan_files_or_exit exits before the K20 check, so a root whose
// walk failed prints the walk error only, even when nothing was listed.
func TestRunEmptyErrorWalkErrorWins(t *testing.T) {
	skipIfRoot(t)
	root, locked := lockedTree(t, map[string]string{"locked/A.java": ""}, "locked")
	for _, cont := range []bool{false, true} {
		sp := emptySpec("lint-e")
		sp.ContinueOnWalkError = cont
		s, o, e := stdio()
		code := Run([]Spec{sp}, "lint-e", Args{Roots: []string{root}}, s)
		if want := "lint-e: cannot list every file under " + root + ": find: '" + locked + "': Permission denied\n"; code != 3 || o.Len() != 0 || e.String() != want {
			t.Errorf("continue=%v: exit %d out %q err %q, want 3, no row and %q", cont, code, o, e, want)
		}
	}
}

// TestRunEmptyDefault: a rule that leaves EmptyError unset still fails a root where it selects no file
// (truth audit 2026-10-22 T6: an empty root is an error, never a clean pass); the default message names
// the selected file patterns, and Msg overrides it.
func TestRunEmptyDefault(t *testing.T) {
	empty := tree(t, map[string]string{"sub/a.txt": "MARK\n"}) // a file, but none these rules select
	plain := javaSpec(fakeRule{"lint-p", "MARK", Warn})
	two := javaSpec(fakeRule{"lint-t", "MARK", Fail})
	two.Select.Names = []string{"*.java", "*.xml"}
	for _, tc := range []struct {
		name string
		sp   Spec
		want string
	}{
		{"default message", plain, "ERROR  lint-p  " + empty + "  no *.java sources found (wrong path or empty source tree)\n"},
		{"every pattern named", two, "ERROR  lint-t  " + empty + "  no *.java or *.xml sources found (wrong path or empty source tree)\n"},
		{"Msg overrides", emptySpec("lint-e"), "ERROR  lint-e  " + empty + "  " + k20 + "\n"},
	} {
		s, o, e := stdio()
		if code := Run([]Spec{tc.sp}, tc.sp.ID(), Args{Roots: []string{empty}}, s); code != 3 || o.String() != tc.want || e.Len() != 0 {
			t.Errorf("%s: exit %d out %q err %q, want 3 and %q", tc.name, code, o, e, tc.want)
		}
	}
}

func TestRunInfoNeverExits(t *testing.T) {
	root := tree(t, map[string]string{"A.java": "MARK\n"})
	main := Command(javaSpec(fakeRule{"lint-i", "MARK", Info}))
	for _, args := range [][]string{{"lint-i", root}, {"lint-i", "--strict", root}, {"--all", "--strict", root}} {
		s, o, e := stdio()
		want := "INFO  lint-i  " + root + "/A.java:1  saw: MARK\n"
		if code := main(args, s); code != 0 || o.String() != want || e.Len() != 0 {
			t.Errorf("%q: exit %d out %q err %q, want 0 and %q", args, code, o, e, want)
		}
	}
}

// TestRunStrictFails: under --strict a StrictFails rule prints its WARN rows as FAIL; other rules and
// other severities are unchanged.
func TestRunStrictFails(t *testing.T) {
	root := tree(t, map[string]string{"A.java": "MARK\n"})
	sf := javaSpec(fakeRule{"lint-s", "MARK", Warn})
	sf.StrictFails = true
	info := javaSpec(fakeRule{"lint-i", "MARK", Info})
	info.StrictFails = true
	plain := javaSpec(fakeRule{"lint-w", "MARK", Warn})
	row := func(sev, id string) string { return sev + "  " + id + "  " + root + "/A.java:1  saw: MARK\n" }
	for _, tc := range []struct {
		strict bool
		code   int
		want   string
	}{
		{false, 0, row("WARN", "lint-s") + row("INFO", "lint-i") + row("WARN", "lint-w")},
		{true, 1, row("FAIL", "lint-s") + row("INFO", "lint-i") + row("WARN", "lint-w")},
	} {
		s, o, e := stdio()
		if code := Run([]Spec{sf, info, plain}, "n4lint", Args{Strict: tc.strict, Roots: []string{root}}, s); code != tc.code || o.String() != tc.want || e.Len() != 0 {
			t.Errorf("strict=%v: exit %d out %q err %q, want %d and %q", tc.strict, code, o, e, tc.code, tc.want)
		}
	}
}

// TestRunRelPaths: a RelPaths rule prints ${file#"$root/"}; a root with a trailing "/" keeps the whole
// path, as the bash expansion does; a rule without it prints the walk path.
func TestRunRelPaths(t *testing.T) {
	root := tree(t, map[string]string{"a/A.java": "MARK\n"})
	rel := manyRoots(javaSpec(fakeRule{"lint-r", "MARK", Warn}))
	rel.RelPaths = true
	plain := manyRoots(javaSpec(fakeRule{"lint-p", "MARK", Warn}))
	for _, tc := range []struct{ root, want string }{
		{root, "WARN  lint-r  a/A.java:1  saw: MARK\nWARN  lint-p  " + root + "/a/A.java:1  saw: MARK\n"},
		{root + "/", "WARN  lint-r  " + root + "/a/A.java:1  saw: MARK\nWARN  lint-p  " + root + "/a/A.java:1  saw: MARK\n"},
	} {
		s, o, e := stdio()
		if code := Run([]Spec{rel, plain}, "n4lint", Args{Roots: []string{tc.root}}, s); code != 0 || o.String() != tc.want || e.Len() != 0 {
			t.Errorf("root %q: exit %d out %q err %q, want 0 and %q", tc.root, code, o, e, tc.want)
		}
	}
}
