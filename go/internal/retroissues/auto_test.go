package retroissues

import (
	"strings"
	"testing"
)

const filledRow = rowOpenMCP

func autoEnv(t *testing.T) (*env, string) {
	e := newEnv(t)
	return e, e.kitRetro("2026-02-01-alpha.md", retroWith("pending", filledRow))
}

func TestAutoFilesAndWritesBackWithoutFlags(t *testing.T) {
	e, p := autoEnv(t)
	code, out, errs := e.run("--auto", p)
	if code != 0 || !strings.Contains(out, "created #101: mcp-n4: n4_read_slots drops a key") || errs != "" {
		t.Fatalf("exit %d\nout %q\nerr %q", code, out, errs)
	}
	if !strings.Contains(e.read(p), "no issue yet #101 |") {
		t.Errorf("--auto did not write the issue number back:\n%s", e.read(p))
	}
	if e.gh.called("auth status") != 1 {
		t.Errorf("auth was not checked once: %q", e.gh.calls)
	}
}

func TestAutoWithoutGHAuthNamesWhatIsMissingAndFilesNothing(t *testing.T) {
	e, p := autoEnv(t)
	e.gh.authErr = errGH
	code, out, errs := e.run("--auto", p)
	want := "retro-issues: not filed: gh is not available or not authenticated (gh auth login); later run: retro-issues.sh --apply --write-back " + p + "\n"
	if code != 0 || out+errs != want {
		t.Errorf("exit %d\nout+err %q\nwant    %q", code, out+errs, want)
	}
	if e.gh.called("issue") != 0 || e.gh.called("label") != 0 {
		t.Errorf("gh was used: %q", e.gh.calls)
	}
	if strings.Contains(e.read(p), "#101") {
		t.Error("the retro was rewritten")
	}
}

func TestAutoWithoutDenylistNamesWhatIsMissingAndFilesNothing(t *testing.T) {
	e, p := autoEnv(t)
	e.denylist = e.denylist + ".absent"
	code, out, errs := e.run("--auto", p)
	want := "retro-issues: not filed: no client denylist ($NIAGARA_CLIENT_DENYLIST, default ~/.config/niagara-private/client-denylist.txt); later run: retro-issues.sh --apply --write-back " + p + "\n"
	if code != 0 || out+errs != want {
		t.Errorf("exit %d\nout+err %q\nwant    %q", code, out+errs, want)
	}
	if e.gh.called("issue") != 0 || e.gh.called("label") != 0 {
		t.Errorf("gh was used: %q", e.gh.calls)
	}
}

func TestAutoOptOutEnvFilesNothingAndSaysSo(t *testing.T) {
	e, p := autoEnv(t)
	e.env = map[string]string{"RETRO_ISSUES_NO_AUTO": "1"}
	code, out, errs := e.run("--auto", p)
	want := "retro-issues: not filed: RETRO_ISSUES_NO_AUTO is set; later run: retro-issues.sh --apply --write-back " + p + "\n"
	if code != 0 || out+errs != want || len(e.gh.calls) != 0 {
		t.Errorf("exit %d\nout+err %q\nwant    %q\ngh %q", code, out+errs, want, e.gh.calls)
	}
}

func TestAutoIfFilledIsSilentOnAFreshStub(t *testing.T) {
	e := newEnv(t)
	e.gh.authErr = errGH // would be reported if the stub were not recognised as empty
	p := e.kitRetro("2026-02-01-stub.md", retroWith("pending", "| Δ1 | <the change, one line> | `<kit file>` § `<exact heading>` | `[ev: corpus B<n>]` |\n"))
	code, out, errs := e.run("--auto", "--if-filled", p)
	if code != 0 || out != "" || errs != "" || len(e.gh.calls) != 0 {
		t.Errorf("exit %d, out %q, err %q, gh %q: a stub has nothing to file and must say nothing", code, out, errs, e.gh.calls)
	}
	code, out, _ = e.run("--auto", p)
	if code != 0 || !strings.Contains(out, "nothing to file") {
		t.Errorf("without --if-filled the empty case is said: exit %d, out %q", code, out)
	}
}

func TestAutoRefusedByTheScrubIsLoudAndExitsOne(t *testing.T) {
	e := newEnv(t)
	p := e.kitRetro("2026-02-01-alpha.md", retroWith("pending", "| Δ1 | **secretword breaks the lint.** text | `toolbelt/x.sh` | t |\n"))
	code, out, _ := e.run("--auto", p)
	if code != 1 || !strings.Contains(out, "matches denylist rule #2") || strings.Contains(out, "secretword") || e.gh.called("issue create") != 0 {
		t.Errorf("exit %d\n%s", code, out)
	}
}

func TestPlaceholderRowsAreNeverFiled(t *testing.T) {
	e := newEnv(t)
	p := e.kitRetro("2026-02-01-stub.md", retroWith("pending", "| Δ1 | <the change, one line> | `<kit file>` § `<exact heading>` | `[ev: corpus B<n>]` |\n"))
	code, out, _ := e.run("--apply", "--write-back", p)
	if code != 0 || e.gh.called("issue create") != 0 || strings.Contains(out, "create:") || !strings.Contains(out, "1 skipped (placeholder)") {
		t.Errorf("exit %d, calls %q\n%s", code, e.gh.calls, out)
	}
}

func TestAutoUsageErrors(t *testing.T) {
	e, p := autoEnv(t)
	for name, args := range map[string][]string{
		"no retro":                     {"--auto"},
		"--auto with --apply":          {"--auto", "--apply", p},
		"--if-filled without --auto":   {"--if-filled", p},
		"--auto with --check":          {"--auto", "--check"},
		"--check-unlinked --if-filled": {"--check-unlinked", "--if-filled"},
	} {
		if code, _, errs := e.run(args...); code != ExitUsage || !strings.HasPrefix(errs, "retro-issues: ") {
			t.Errorf("%s: exit %d, stderr %q, want exit 2", name, code, errs)
		}
	}
}

// A malformed denylist must not make a fresh stub fail: with nothing to file, the denylist is never read.
func TestAutoIfFilledOnAFreshStubIgnoresAMalformedDenylist(t *testing.T) {
	e := newEnv(t)
	e.write(e.denylist, "(unclosed\n")
	p := e.kitRetro("2026-02-01-stub.md", retroWith("pending", "| Δ1 | <the change, one line> | `<kit file>` § `<exact heading>` | `[ev: corpus B<n>]` |\n"))
	code, out, errs := e.run("--auto", "--if-filled", p)
	if code != 0 || out != "" || errs != "" || len(e.gh.calls) != 0 {
		t.Errorf("exit %d, out %q, err %q, gh %q: a stub has nothing to file and must not read the denylist", code, out, errs, e.gh.calls)
	}
	if code, out, errs = e.run("--auto", p); code != 0 || !strings.Contains(out, "nothing to file") || errs != "" {
		t.Errorf("without --if-filled: exit %d, out %q, err %q", code, out, errs)
	}
}

// With something to file, a malformed denylist is still the loud usage error it was, and nothing is filed.
func TestAutoWithARowToFileAndAMalformedDenylistStaysAUsageError(t *testing.T) {
	e, p := autoEnv(t)
	e.write(e.denylist, "(unclosed\n")
	code, out, errs := e.run("--auto", p)
	if code != 3 || out != "" || !strings.HasPrefix(errs, "retro-issues: denylist") || e.gh.called("issue") != 0 {
		t.Errorf("exit %d, out %q, err %q, gh %q", code, out, errs, e.gh.calls)
	}
}

// The opt-out is decided before the denylist is read too: a malformed denylist does not turn it into an error.
func TestAutoOptOutIgnoresAMalformedDenylist(t *testing.T) {
	e, p := autoEnv(t)
	e.write(e.denylist, "(unclosed\n")
	e.env = map[string]string{"RETRO_ISSUES_NO_AUTO": "1"}
	code, out, errs := e.run("--auto", p)
	want := "retro-issues: not filed: RETRO_ISSUES_NO_AUTO is set; later run: retro-issues.sh --apply --write-back " + p + "\n"
	if code != 0 || out+errs != want || len(e.gh.calls) != 0 {
		t.Errorf("exit %d\nout+err %q\nwant    %q\ngh %q", code, out+errs, want, e.gh.calls)
	}
}

// Only the exact stub text is a placeholder: a row whose whole delta is some other <...> token is a real delta.
func TestOnlyTheExactStubTextIsAPlaceholder(t *testing.T) {
	e := newEnv(t)
	p := e.kitRetro("2026-02-01-stub.md", retroWith("pending",
		"| Δ1 | <the change, one line> | `<kit file>` § `<exact heading>` | `[ev: corpus B<n>]` |\n"+
			"| Δ2 | <n4_read_slots> | `go/internal/mcpn4/slots.go` | t |\n"+
			"| Δ3 | <the change, one line> and more words about n4_read_slots | `go/internal/mcpn4/slots.go` | t |\n"))
	code, out, errs := e.run(p)
	if code != 0 || errs != "" || !strings.Contains(out, "1 skipped (placeholder)") || strings.Count(out, "create: ") != 2 {
		t.Errorf("exit %d, err %q\n%s", code, errs, out)
	}
	if strings.Contains(out, "create: mcp-n4: <the change, one line>\n") {
		t.Errorf("the stub row was filed:\n%s", out)
	}
	if !strings.Contains(out, "create: mcp-n4: <n4_read_slots>") {
		t.Errorf("a real row that is one <...> token was skipped:\n%s", out)
	}
}

// RETRO_ISSUES_NO_AUTO opts out for any non-empty value (the docs say so), not only for "1"; an empty value does not.
func TestAutoOptOutIsAnyNonEmptyValue(t *testing.T) {
	for value, optedOut := range map[string]bool{"1": true, "0": true, "no": true, "": false} {
		e, p := autoEnv(t)
		e.env = map[string]string{"RETRO_ISSUES_NO_AUTO": value}
		code, out, _ := e.run("--auto", p)
		if got := strings.Contains(out, "RETRO_ISSUES_NO_AUTO is set"); code != 0 || got != optedOut || (optedOut && e.gh.called("issue create") != 0) || (!optedOut && e.gh.called("issue create") != 1) {
			t.Errorf("value %q: exit %d, opted out %v, want %v\n%s", value, code, got, optedOut, out)
		}
	}
}
