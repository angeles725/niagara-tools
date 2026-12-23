package blackbox

// The refusals of n4_create_user that come before any token: each with its exact text, nothing
// written, nothing journaled, and no password (or any value derived from it) in the text.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	refuseScope = "n4_create_user needs a --write-scope entry that is exactly station:|slot:/Services/UserService: " +
		"a broader entry such as station:|slot:/ or station:|slot:/Services does not qualify, because creating an " +
		"account changes who may log in"
	refuseStrength = "the password does not meet the station's strength rule: "
	notePrefix     = "its name does not start with a prefix the operator configured (--password-env-prefix)"
)

func TestCreateUserRefusalsOfTheArguments(t *testing.T) {
	t.Parallel()
	both := withArgs(userArgs("bob"), Args{"password_file": "bob.pw"})
	neither := Args{"name": "bob", "roles": []any{}}
	for _, c := range []struct {
		why  string
		args Args
		want string
	}{
		{"bad name", withArgs(userArgs("bad name"), nil), "name must be a plain slot name (letters, digits, underscore), got 'bad name'"},
		{"name exists", userArgs("ana"), "user 'ana' already exists under Services/UserService: the station would add the new user under another name; choose another name"},
		{"both sources", both, "give exactly one of password_env (the name of an environment variable of the server process) and password_file (a file name in the operator's secret directory)"},
		{"no source", neither, "give exactly one of password_env (the name of an environment variable of the server process) and password_file (a file name in the operator's secret directory)"},
		{"a role with a comma", withArgs(userArgs("bob"), Args{"roles": []any{"a,b"}}), "roles must be a list of role ids (strings without a comma)"},
		{"unknown role", userArgs("bob", "ghost"), "role 'ghost' does not exist under Services/RoleService (roles: admin, operator, retired, viewer)"},
		{"disabled role", userArgs("bob", "retired"), "role 'retired' is disabled under Services/RoleService: enable it first, or choose another role"},
		{"missing scheme", withArgs(userArgs("bob"), Args{"authentication_scheme": "Nope"}), "authentication_scheme 'Nope' is not a slot under Services/AuthenticationService/authenticationSchemes (schemes: DigestScheme, HTTPBasicScheme, X509Scheme)"},
		{"not a password scheme", withArgs(userArgs("bob"), Args{"authentication_scheme": "X509Scheme"}), "authentication scheme 'X509Scheme' is not a password scheme (its type is 'authn:X509Scheme', and it has no globalPasswordConfiguration): a user of a scheme without a password cannot be given one here"},
		{"login check on a digest scheme", withArgs(userArgs("bob"), Args{"login_check": true}), "login_check needs an HTTP Basic password scheme (the kit's client logs in with Basic), and authentication scheme 'DigestScheme' is a 'authn:DigestScheme'"},
	} {
		r := newUserRig(t)
		if text := r.refusal(t, c.args); text != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.why, text, c.want)
		}
		if lines := r.audit(); len(lines) != 1 || lines[0]["outcome"] != "refused" || lines[0]["reason"] != c.want {
			t.Errorf("%s: audit = %v", c.why, lines)
		}
	}
}

func TestCreateUserRolesThatAreNotAListOfStringsAreRefused(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	if code := r.Srv.CallError("n4_create_user", withArgs(userArgs("bob"), Args{"roles": "operator"})); code != -32602 {
		t.Errorf("a string: error code %d", code)
	}
	want := "roles must be a list of role ids (strings without a comma)" // an entry the schema lets through
	if text := r.refusal(t, withArgs(userArgs("bob"), Args{"roles": []any{1}})); text != want {
		t.Errorf("a number in the list: %q", text)
	}
}

func TestCreateUserRefusesPlainHTTPAlsoUnderTheTestFlag(t *testing.T) {
	t.Parallel()
	r := newUserRig(t, func(u *userOptions) { u.plainHTTP = true })
	want := "n4_create_user refuses a station URL that is not https:// (the password would travel in clear), also under --allow-http-for-tests"
	if text := r.refusal(t, userArgs("bob")); text != want {
		t.Errorf("refusal = %q", text)
	}
}

func TestCreateUserWithoutAPasswordSourceConfiguredRefuses(t *testing.T) {
	t.Parallel()
	r := newUserRig(t, func(u *userOptions) { u.noSources = true })
	want := "n4_create_user has no password source: start the server with --password-env-prefix PREFIX and/or --secret-dir DIR (the password is never an argument)"
	if text := r.refusal(t, userArgs("bob")); text != want {
		t.Errorf("refusal = %q", text)
	}
}

func TestCreateUserRoleRuleOfASessionUserWhoIsNotASuperuser(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	r.setUserRoles("admin", "operator") // the session user keeps operator only
	want := "the session user may grant only the roles it holds, and it holds none of: 'viewer' (the station refuses it " +
		"with \"cannot set role\"); a session user that is a superuser may grant any role"
	if text := r.refusal(t, userArgs("bob", "operator", "viewer")); text != want {
		t.Errorf("refusal = %q", text)
	}
	// a role that grants super is a grant like any other
	if text := r.refusal(t, userArgs("bob", "admin")); !strings.Contains(text, "'admin'") {
		t.Errorf("super role refusal = %q", text)
	}
	// the role the session user holds is accepted
	if out := r.Srv.RunWrite("n4_create_user", userArgs("bob", "operator")); out["verdict"] != "verified" {
		t.Errorf("held role: %v", out)
	}
}

func TestCreateUserAcceptsAnyRoleFromASuperuserSession(t *testing.T) {
	t.Parallel()
	r := newUserRig(t) // the session user holds admin, an AdminRole
	if out := r.Srv.RunWrite("n4_create_user", userArgs("bob", "viewer", "admin")); out["verdict"] != "verified" {
		t.Errorf("superuser grant: %v", out)
	}
}

func TestCreateUserRoleRuleWhenTheSessionUserIsUnknown(t *testing.T) {
	t.Parallel()
	r := newUserRig(t)
	r.Station.Do(func(st *boxstation.Station) {
		users := st.ByHandle(r.service)
		for i, c := range users.Children {
			if c.Name == "admin" {
				users.Children = append(users.Children[:i], users.Children[i+1:]...)
				break
			}
		}
	})
	want := "the roles 'operator' cannot be granted: the session user's own roles could not be checked (the session's user was not found under the user service)"
	if text := r.Srv.Err("n4_create_user", userArgs("bob", "operator")); text != want {
		t.Errorf("refusal = %q", text)
	}
}

func TestCreateUserChecksEachRuleOfTheStationsStrengthRule(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		slot, value, want string
	}{
		{"minimumLength", "30", "it needs at least 30 characters"},
		{"maximumLength", "12", "it may have at most 12 characters"},
		{"minimumLowerCase", "20", "it needs at least 20 lower case letters"},
		{"minimumUpperCase", "20", "it needs at least 20 upper case letters"},
		{"minimumDigits", "20", "it needs at least 20 digits"},
		{"minimumSpecial", "5", "it needs at least 5 special characters"},
	} {
		r := newUserRig(t, func(u *userOptions) { u.strength = map[string]string{c.slot: c.value} })
		text := r.refusal(t, userArgs("bob"))
		if text != refuseStrength+c.want {
			t.Errorf("%s=%s: refusal %q", c.slot, c.value, text)
		}
		if strings.Contains(text, userPassword) || strings.Contains(text, "17") { // no value, no length
			t.Errorf("%s: the refusal shows more than the rule: %q", c.slot, text)
		}
	}
	// a rule the password meets, with every slot named
	r := newUserRig(t, func(u *userOptions) {
		u.strength = map[string]string{"minimumLength": "17", "maximumLength": "17", "minimumLowerCase": "9",
			"minimumUpperCase": "2", "minimumDigits": "4", "minimumSpecial": "2"}
	})
	if out := r.Srv.RunWrite("n4_create_user", userArgs("bob")); out["verdict"] != "verified" {
		t.Errorf("a password that meets the rule: %v", out)
	}
}

func TestCreateUserRefusesAStrengthRuleItCannotRead(t *testing.T) {
	t.Parallel()
	r := newUserRig(t, func(u *userOptions) { u.strength = map[string]string{"minimumLength": "ten"} })
	want := "the password strength rule of scheme 'DigestScheme' could not be read (slot minimumLength is not a whole number): " +
		"the station would still check it at the write, but a refusal after the token is a spent token"
	if text := r.refusal(t, userArgs("bob")); text != want {
		t.Errorf("refusal = %q", text)
	}
}

func TestCreateUserRefusesWhatThePasswordSourcesDoNotAllow(t *testing.T) {
	t.Parallel()
	r := newUserRig(t, func(u *userOptions) {
		u.extra = []string{"--password-env-prefix", "MCP_N4"}
		u.env["LABPW_SAME"] = Password
		u.env["OTHER_PW"] = userPassword
		u.env["LABPW_EMPTY"] = ""
		u.env["LABPW_BAD"] = "Quartz\xffMaple-4821"
		u.files["empty.pw"] = "\n"
		u.files["latin1.pw"] = "Quartz\xffMaple-4821"
		u.files["nul.pw"] = "Quartz\x00Maple-4821"
		u.files["long.pw"] = strings.Repeat("Ab1", 1400)
	})
	if err := os.Chmod(filepath.Join(r.secretDir, "bob.pw"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(r.secretDir, "empty.pw"), filepath.Join(r.secretDir, "link.pw")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(r.secretDir, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	named := func(key, name string) Args { return Args{"name": "bob", "roles": []any{}, key: name} }
	for _, c := range []struct {
		why  string
		args Args
		want string
	}{
		{"outside the prefix", named("password_env", "OTHER_PW"), "password_env 'OTHER_PW' is refused: " + notePrefix},
		{"not a name", named("password_env", "LABPW BOB"), "password_env 'LABPW BOB' is refused: it must be the name of an environment variable (letters, digits, underscore)"},
		{"a session credential", named("password_env", "MCP_N4_PASSWORD"), "password_env 'MCP_N4_PASSWORD' is refused: it is a session credential variable"},
		{"the session user", named("password_env", "MCP_N4_USER"), "password_env 'MCP_N4_USER' is refused: it is a session credential variable"},
		{"the session's own password", named("password_env", "LABPW_SAME"), "the password source holds the session's own password: choose another"},
		{"unset", named("password_env", "LABPW_NONE"), "password_env 'LABPW_NONE' is not set, or is empty"},
		{"empty", named("password_env", "LABPW_EMPTY"), "password_env 'LABPW_EMPTY' is not set, or is empty"},
		{"not UTF-8", named("password_env", "LABPW_BAD"), "the password is not valid UTF-8"},
		{"a group-readable file", named("password_file", "bob.pw"), "password_file 'bob.pw' is refused: it is readable or writable by group/others (mode 640); make it private with `chmod 600` yourself (the server never changes a file's mode)"},
		{"a symlink", named("password_file", "link.pw"), "password_file 'link.pw' is refused: it is a symbolic link, not a regular file"},
		{"a directory", named("password_file", "sub"), "password_file 'sub' is refused: it is a directory, not a regular file"},
		{"a path", named("password_file", "../bob.pw"), "password_file '../bob.pw' is refused: it must be a file name inside the secret directory, not a path"},
		{"an absolute path", named("password_file", filepath.Join(r.secretDir, "empty.pw")), "password_file '" + filepath.Join(r.secretDir, "empty.pw") + "' is refused: it must be a file name inside the secret directory, not a path"},
		{"a missing file", named("password_file", "none.pw"), "password_file 'none.pw' cannot be read as a secret file (not found or not readable)"},
		{"an empty file", named("password_file", "empty.pw"), "the password is empty"},
		{"a file that is not UTF-8", named("password_file", "latin1.pw"), "the password is not valid UTF-8"},
		{"a file with a NUL", named("password_file", "nul.pw"), "the password holds a NUL"},
		{"a long file", named("password_file", "long.pw"), "password_file 'long.pw' is refused: it holds more than 4096 bytes"},
	} {
		if text := r.refusal(t, c.args); text != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.why, text, c.want)
		}
	}
}

func TestCreateUserNeedsTheUserServiceInTheScopeExactly(t *testing.T) {
	t.Parallel()
	for _, scopes := range [][]string{
		{"station:|slot:/"}, {"station:|slot:/Services"}, {Folder}, {userServiceOrd + "/ana"},
	} {
		r := newUserRig(t, func(u *userOptions) { u.scopes = scopes })
		if text := r.refusal(t, userArgs("bob")); text != refuseScope {
			t.Errorf("scope %v: refusal = %q", scopes, text)
		}
	}
	for _, scopes := range [][]string{{userServiceOrd}, {userServiceOrd + "/"}, {Folder, userServiceOrd}} {
		r := newUserRig(t, func(u *userOptions) { u.scopes = scopes })
		if out := r.Srv.RunWrite("n4_create_user", userArgs("bob")); out["verdict"] != "verified" {
			t.Errorf("scope %v: %v", scopes, out)
		}
	}
}
