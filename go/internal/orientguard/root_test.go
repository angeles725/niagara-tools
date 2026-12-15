package orientguard

import "testing"

// TestRootSuffixEnv: BUILD_N4_LEGAL_ROOT_SUFFIX replaces the folder below $HOME that is the legal root; the
// default stays modulos_niagara_n4/Cliente, leading and trailing slashes are ignored, an empty value is no value.
func TestRootSuffixEnv(t *testing.T) {
	s := newSite(t)
	delete(s.env, PrefixEnv)
	s.mkdir("home/work/lab/ModuleA", "home/modulos_niagara_n4/Cliente/ModuleA")
	custom, dflt := s.dir+"/home/work/lab/ModuleA", s.dir+"/home/modulos_niagara_n4/Cliente/ModuleA"
	for _, v := range []string{"work/lab", "/work/lab/", "work/lab//"} {
		s.env[SuffixEnv] = v
		s.wants("inside "+v, custom, ExitOK, "PASS  orient-guard  "+custom+"\n")
		s.wants("default root no longer legal "+v, dflt, ExitFail,
			"FAIL  orient-guard  "+dflt+" — must be under "+s.dir+"/home/work/lab/; set "+OverrideEnv+"=1 to override\n")
	}
	s.env[SuffixEnv] = "work/la" // whole components: work/lab is not work/la
	s.wants("a prefix of a component", custom, ExitFail,
		"FAIL  orient-guard  "+custom+" — must be under "+s.dir+"/home/work/la/; set "+OverrideEnv+"=1 to override\n")
	for _, v := range []string{"", "/", "//"} { // no value: the default root
		s.env[SuffixEnv] = v
		s.wants("default root for "+v, dflt, ExitOK, "PASS  orient-guard  "+dflt+"\n")
	}
}

// TestRootSuffixRefusesDotDot: a suffix that climbs out of $HOME is an environment error (exit 3, nothing on stdout).
func TestRootSuffixRefusesDotDot(t *testing.T) {
	s := newSite(t)
	delete(s.env, PrefixEnv)
	for _, v := range []string{"..", "work/../..", "../x"} {
		s.env[SuffixEnv] = v
		want := "orient-guard: " + SuffixEnv + "=" + v + " must not contain a .. component\n"
		if code, out, errs := s.guard(s.dir + "/other"); code != ExitEnv || out != "" || errs != want {
			t.Errorf("%q: exit %d stdout %q stderr %q, want 3 and %q", v, code, out, errs, want)
		}
	}
}

// TestSeamWinsOverSuffix: the test seam still decides the prefix and stays loud.
func TestSeamWinsOverSuffix(t *testing.T) {
	s := newSite(t)
	s.env[SuffixEnv] = "work/lab"
	s.wants("seam", s.dir+"/Cliente/DemoPan", ExitOK, s.seamRow()+"PASS  orient-guard  "+s.dir+"/Cliente/DemoPan\n")
}

// TestSuffixWithoutHome: a suffix does not make HOME optional.
func TestSuffixWithoutHome(t *testing.T) {
	s := newSite(t)
	delete(s.env, PrefixEnv)
	s.env["HOME"], s.env[SuffixEnv] = "", "work/lab"
	if code, out, errs := s.guard("/tmp"); code != ExitEnv || out != "" || errs != msgNoHome {
		t.Errorf("no HOME: exit %d stdout %q stderr %q", code, out, errs)
	}
}

// TestOverrideAliases: BUILD_N4_CLIENT_OVERRIDE is the English name; BUILD_N4_CLIENTE_OVERRIDE keeps working.
// Only the exact value 1 counts; when the English name is set (non-empty) it decides alone, so a 0 there
// is not undone by an old 1 (fail closed).
func TestOverrideAliases(t *testing.T) {
	s := newSite(t)
	other := s.dir + "/other"
	warn := s.seamRow() + "WARN  orient-guard  non-standard path: " + other + "\n"
	fail := s.seamRow() + s.failRow(other)
	if OverrideEnv != "BUILD_N4_CLIENT_OVERRIDE" || LegacyOverrideEnv != "BUILD_N4_CLIENTE_OVERRIDE" {
		t.Fatalf("names: %q %q", OverrideEnv, LegacyOverrideEnv)
	}
	for _, c := range []struct {
		name, eng, old string
		code           int
		out            string
	}{
		{"english 1", "1", "", ExitOK, warn},
		{"legacy 1", "", "1", ExitOK, warn},
		{"both 1", "1", "1", ExitOK, warn},
		{"english 0, legacy 1", "0", "1", ExitFail, fail},
		{"english 1, legacy 0", "1", "0", ExitOK, warn},
		{"english yes", "yes", "", ExitFail, fail},
		{"legacy true", "", "true", ExitFail, fail},
		{"neither", "", "", ExitFail, fail},
	} {
		s.env[OverrideEnv], s.env[LegacyOverrideEnv] = c.eng, c.old
		s.wants(c.name, other, c.code, c.out)
	}
}
