package blackbox

// The rig of the n4_create_user tests: a fake station served over https (the tool refuses plain
// http), a server started with a password-env prefix and a secret directory, and helpers that
// read the station's users and the places a password could leak to.

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

const (
	userServiceOrd = "station:|slot:/Services/UserService"
	userPassword   = "Quartz-Maple-4821"
	userEnvName    = "LABPW_BOB"
)

// userRig is a verified write rig whose scope is exactly the UserService, over https, whose
// station holds roles admin (an AdminRole), operator (permissions 1=r), viewer (permissions 1=r)
// and retired (disabled), users admin (admin, the session user) and ana (operator), and the
// schemes DigestScheme and HTTPBasicScheme (password schemes) and X509Scheme (not one).
type userRig struct {
	*Rig
	service   string // the UserService's handle
	secretDir string
}

// userOptions are the options an n4_create_user rig starts the server with; a test changes them
// before the rig connects.
type userOptions struct {
	scopes   []string
	extra    []string
	env      map[string]string
	files    map[string]string // secret directory file name -> content (mode 0600)
	strength map[string]string // passwordStrength slots of the password schemes the station sets (name -> value)
	// noSources starts the server without --password-env-prefix and --secret-dir; plainHTTP serves the
	// station over http, with --allow-http-for-tests.
	noSources, plainHTTP bool
	// noTLSOptIn starts the server without --allow-insecure-tls-passwords; otherStation also serves a
	// second station (otherName) the server may connect to, set up like the first.
	noTLSOptIn, otherStation bool
}

// otherName is the name of the second station of a rig started with otherStation.
const otherName = "OtherStation"

func newUserRig(t *testing.T, edit ...func(u *userOptions)) *userRig {
	t.Helper()
	u := &userOptions{scopes: []string{userServiceOrd},
		env:   map[string]string{userEnvName: userPassword},
		files: map[string]string{"bob.pw": userPassword + "\n"}}
	for _, e := range edit {
		e(u)
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, content := range u.files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r := &userRig{secretDir: dir}
	r.Rig = NewRig(t, func(rig *Rig, o *Options) {
		rig.WriteOptions(o)
		o.WriteScopes = u.scopes
		if !u.plainHTTP {
			rig.Station.StartTLS(t) // the tool refuses an http:// station, so this one serves https
			o.AllowHTTP = false
			o.Stations = map[string]string{StationName: rig.Station.URL}
			o.Extra = []string{"--insecure-tls", StationName, "--allow-insecure-tls-credentials", StationName}
			if !u.noTLSOptIn {
				o.Extra = append(o.Extra, "--allow-insecure-tls-passwords")
			}
			if u.otherStation {
				other := boxstation.New(User, Password, otherName).StartTLS(t)
				arrangeUserStation(other, &userRig{}, u)
				o.Stations[otherName] = other.URL
				o.Extra = append(o.Extra, "--insecure-tls", otherName, "--allow-insecure-tls-credentials", otherName)
			}
		}
		if !u.noSources {
			o.Extra = append(o.Extra, "--password-env-prefix", "LABPW", "--secret-dir", dir)
		}
		o.Extra = append(o.Extra, u.extra...)
		for k, v := range u.env {
			o.Env[k] = v
		}
		o.Env["MCP_N4_USER"], o.Env["MCP_N4_PASSWORD"] = User, Password
		arrangeUserStation(rig.Station, r, u)
	})
	r.ConnectVerified()
	return r
}

// arrangeUserStation builds the services the tool reads and the hooks of a station that gives a
// new user its frozen authenticator and lets it log in once its password is set.
func arrangeUserStation(s *boxstation.Station, r *userRig, u *userOptions) {
	s.Do(func(st *boxstation.Station) {
		services := st.Component(st.Root(), "Services", "baja:ServiceContainer", "")
		roles := st.Component(services, "RoleService", "baja:RoleService", "")
		st.Component(roles, "admin", "baja:AdminRole", "")
		for _, name := range []string{"operator", "viewer", "retired"} {
			role := st.Component(roles, name, "baja:Role", "")
			role.Children = append(role.Children, &boxstation.Node{Name: "permissions", Type: "baja:PermissionsMap", Value: "1=r"})
			if name == "retired" {
				role.Children = append(role.Children, &boxstation.Node{Name: "enabled", Type: "baja:Boolean", Value: false})
			}
		}
		users := st.Component(services, "UserService", "baja:UserService", "")
		r.service = users.Handle
		for name, role := range map[string]string{"admin": "admin", "ana": "operator"} {
			user := st.Component(users, name, "baja:User", "")
			user.Children = append(user.Children, &boxstation.Node{Name: "roles", Type: "baja:String", Value: role})
		}
		auth := st.Component(services, "AuthenticationService", "baja:AuthenticationService", "")
		schemes := st.Component(auth, "authenticationSchemes", "baja:Folder", "")
		for name, typ := range map[string]string{"DigestScheme": "authn:DigestScheme",
			"HTTPBasicScheme": "authn:HTTPBasicAuthenticationScheme"} {
			scheme := st.Component(schemes, name, typ, "")
			config := st.Component(scheme, "globalPasswordConfiguration", "authn:GlobalPasswordConfiguration", "")
			strength := &boxstation.Node{Name: "passwordStrength", Type: "baja:PasswordStrength"}
			for slot, v := range u.strength {
				strength.Children = append(strength.Children, &boxstation.Node{Name: slot, Type: "baja:Integer", Value: v})
			}
			config.Children = append(config.Children, strength)
		}
		st.Component(schemes, "X509Scheme", "authn:X509Scheme", "")
		st.AfterAdd = func(st *boxstation.Station, node *boxstation.Node) {
			if node.Type == "baja:User" {
				st.Component(node, "authenticator", "baja:PasswordAuthenticator", "")
			}
			holdDisabledAsABoolean(node)
		}
		st.AfterSet = func(st *boxstation.Station, leaf *boxstation.Node) {
			holdDisabledAsABoolean(leaf)
			if leaf.Name != "password" {
				return
			}
			for _, user := range users.Children {
				if a := user.Child("authenticator"); a != nil && a.Child("password") == leaf {
					st.AddAccountLocked(user.Name, leaf.Value.(string)) // the station can log the user in now
				}
			}
		}
	})
}

// holdDisabledAsABoolean keeps a user's enabled=false in a load: the fake omits a false baja:Boolean
// as its own default, and a user's default is true, so a decoded boolean stands in.
func holdDisabledAsABoolean(n *boxstation.Node) {
	for _, c := range append([]*boxstation.Node{n}, n.Children...) {
		if c.Name == "enabled" && c.Value == "false" {
			c.Value = false
		}
	}
}

// users are the names of the UserService's children.
func (r *userRig) users() (out []string) {
	r.Station.Do(func(st *boxstation.Station) {
		for _, c := range st.ByHandle(r.service).Children {
			out = append(out, c.Name)
		}
	})
	return out
}

// slot is the value of a slot of user name on the station, "<absent>" when it is not there.
func (r *userRig) slot(name string, path ...string) any {
	return nodeValue(r.Rig, r.service, append([]string{name}, path...)...)
}

// setUserRoles changes the roles slot of user, as an operator would.
func (r *userRig) setUserRoles(user, roles string) {
	r.Station.Do(func(st *boxstation.Station) {
		for _, c := range st.ByHandle(r.service).Children {
			if c.Name == user {
				c.Child("roles").Value = roles
			}
		}
	})
}

// userArgs are n4_create_user arguments with the password from the env var.
func userArgs(name string, roles ...string) Args {
	list := []any{}
	for _, role := range roles {
		list = append(list, role)
	}
	return Args{"name": name, "roles": list, "password_env": userEnvName}
}

// untouched fails the test unless the station holds exactly the users it started with, nothing was
// journaled and the write budget is whole: a dry run of n4_save_station (it plans in any rig and
// changes nothing, but leaves a "planned" audit line) reports no executed write.
func (r *userRig) untouched(t *testing.T) {
	t.Helper()
	if got := r.users(); !reflect.DeepEqual(got, []string{"admin", "ana"}) && !reflect.DeepEqual(got, []string{"ana", "admin"}) {
		t.Errorf("users = %v", got)
	}
	if lines := r.Lines("journal.jsonl"); len(lines) != 0 {
		t.Errorf("journal = %v", lines)
	}
	probe := r.Srv.Dry("n4_save_station", nil)
	if got := Dig(probe, "write_budget", "executed"); !same(got, 0) || !same(Dig(probe, "write_budget", "remaining"), 200) {
		t.Errorf("write_budget = %v: a write was spent", probe["write_budget"])
	}
}

// audit is the audit lines of n4_create_user calls, the probe of untouched left out.
func (r *userRig) audit() (out []map[string]any) {
	for _, line := range r.Lines("audit.jsonl") {
		if line["tool"] == "n4_create_user" {
			out = append(out, line)
		}
	}
	return out
}

// refusal is the text of a dry run the tool refuses, and fails the test when the station changed.
func (r *userRig) refusal(t *testing.T, args Args) string {
	t.Helper()
	text := r.Srv.Err("n4_create_user", args)
	r.untouched(t)
	return text
}

// state is the content of every file of the state directory, joined.
func (r *userRig) state(t *testing.T) string {
	t.Helper()
	var all strings.Builder
	entries, err := os.ReadDir(r.StateDir)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(r.StateDir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		all.Write(raw)
	}
	return all.String()
}
