package blackbox

// The values and files a password comes from (JD-A-004, JD-A-009), and what the scrub filter holds
// (JD-A-006): fixed refusals that never quote the value.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	refuseBlank   = "the password is refused: it is only whitespace, or has leading or trailing whitespace"
	refuseControl = "the password is refused: it holds a control character"
)

// JD-A-004: a secret file loses exactly one trailing "\r\n" or "\n"; an environment value is used as
// it is; a value that is blank, padded with whitespace or holds a control character is refused.
func TestCreateUserSecretValueHygiene(t *testing.T) {
	t.Parallel()
	r := newUserRig(t, func(u *userOptions) {
		u.files["crlf.pw"] = userPassword + "\r\n"
		u.files["two.pw"] = userPassword + "\n\n"
		u.files["cr.pw"] = userPassword + "\r"
		u.files["lead.pw"] = " " + userPassword + "\n"
		u.files["trail.pw"] = userPassword + " \n"
		u.files["blank.pw"] = "   \n"
		u.files["tab.pw"] = "Quartz\tMaple-4821\n"
		u.files["bell.pw"] = "Quartz\aMaple-4821\n"
		u.env["LABPW_NL"] = userPassword + "\n"
		u.env["LABPW_LEAD"] = " " + userPassword
		u.env["LABPW_BLANK"] = " \t "
		u.env["LABPW_CTL"] = "Quartz\x01Maple-4821"
	})
	file := func(name string) Args { return Args{"name": "bob", "roles": []any{}, "password_file": name} }
	env := func(name string) Args { return Args{"name": "bob", "roles": []any{}, "password_env": name} }
	for _, c := range []struct {
		why  string
		args Args
		want string
	}{
		{"two newlines in a file", file("two.pw"), refuseBlank},
		{"a lone carriage return in a file", file("cr.pw"), refuseBlank},
		{"leading whitespace in a file", file("lead.pw"), refuseBlank},
		{"trailing whitespace in a file", file("trail.pw"), refuseBlank},
		{"a blank file", file("blank.pw"), refuseBlank},
		{"a tab in a file", file("tab.pw"), refuseControl},
		{"a control character in a file", file("bell.pw"), refuseControl},
		{"a newline in an environment value", env("LABPW_NL"), refuseBlank},
		{"leading whitespace in an environment value", env("LABPW_LEAD"), refuseBlank},
		{"a blank environment value", env("LABPW_BLANK"), refuseBlank},
		{"a control character in an environment value", env("LABPW_CTL"), refuseControl},
	} {
		text := r.refusal(t, c.args)
		if text != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.why, text, c.want)
		}
	}
	out := r.Srv.RunWrite("n4_create_user", file("crlf.pw"))
	if out["verdict"] != "verified" || r.slot("bob", "authenticator", "password") != userPassword {
		t.Errorf("a file that ends in CRLF: %v", out)
	}
}

// JD-A-009: the secret directory is checked again at every read, a file with another hard link is
// refused, and a file is only read when it is a regular file.
func TestCreateUserSecretFileIsRecheckedAtEveryRead(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	file := Args{"name": "bob", "roles": []any{}, "password_file": "bob.pw"}
	if err := os.Link(filepath.Join(r.secretDir, "bob.pw"), filepath.Join(r.secretDir, "other.pw")); err != nil {
		t.Skipf("no hard links here: %v", err)
	}
	want := "password_file 'bob.pw' is refused: it has more than one hard link (another name can change what it holds)"
	if text := r.refusal(t, file); text != want {
		t.Errorf("a hard linked file: %q", text)
	}
	if err := os.Remove(filepath.Join(r.secretDir, "other.pw")); err != nil {
		t.Fatal(err)
	}
	if out := r.Srv.Dry("n4_create_user", file); out["dry_run"] != true {
		t.Fatalf("the file alone: %v", out)
	}
	if err := os.Chmod(r.secretDir, 0o770); err != nil { // loosened since the server started
		t.Fatal(err)
	}
	want = "password_file 'bob.pw' is refused: the secret directory no longer passes its check: --secret-dir " +
		r.secretDir + " is group/world-writable (mode 770): run `chmod 700 " + r.secretDir + "` yourself or choose " +
		"another directory (the server never changes permissions)"
	if text := r.refusal(t, file); text != want {
		t.Errorf("a loosened directory:\n got %q\nwant %q", text, want)
	}
	if err := os.Chmod(r.secretDir, 0o700); err != nil {
		t.Fatal(err)
	}
	moved := r.secretDir + ".real" // the directory replaced by a symbolic link to another one
	if err := os.Rename(r.secretDir, moved); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(r.secretDir); _ = os.Rename(moved, r.secretDir) })
	if err := os.Symlink(moved, r.secretDir); err != nil {
		t.Fatal(err)
	}
	text := r.refusal(t, file)
	if !strings.Contains(text, "the secret directory no longer passes its check") || !strings.Contains(text, "is a symbolic link") {
		t.Errorf("a directory that became a symbolic link: %q", text)
	}
}

// JD-A-006: only an executed batch puts its password in the scrub filter. The audit line of a
// refusal keeps the text it was given, scrubbed: a role named like the password shows it before the
// execution (a dry run never sent it anywhere) and ***, never the password, after.
func TestCreateUserScrubFilterHoldsOnlyThePasswordsOfExecutedBatches(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	named := userArgs("carl", userPassword) // a role id that is the password: refused, and the text echoes it
	reason := func() string {
		r.Srv.Err("n4_create_user", named)
		lines := r.audit()
		return lines[len(lines)-1]["reason"].(string)
	}
	dry := r.Srv.Dry("n4_create_user", userArgs("bob"))
	if got := reason(); !strings.Contains(got, userPassword) {
		t.Errorf("a dry run hid the password: %q", got)
	}
	r.Srv.OK("n4_create_user", Execute(userArgs("bob"), dry["confirmation_token"]))
	if got := reason(); strings.Contains(got, userPassword) || !strings.Contains(got, "'***'") {
		t.Errorf("after the execution: %q", got)
	}
}
