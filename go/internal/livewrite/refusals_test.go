package livewrite

import (
	"os"
	"path/filepath"
	"testing"
)

// Rule: KEY=VALUE reads as sed did: the last line wins, `export` and leading blanks are allowed, one pair of quotes goes,
// a commented line and a longer key are not the key, and a CR stays part of the value.
func TestEnvValue(t *testing.T) {
	for _, c := range []struct{ name, text, want string }{
		{"plain", "N4_PROBE_USER=u\n", "u"},
		{"last wins", "N4_PROBE_USER=a\nN4_PROBE_USER=b\n", "b"},
		{"export and blanks", "  export N4_PROBE_USER=u\n", "u"},
		{"single quotes", "N4_PROBE_USER='a b'\n", "a b"},
		{"double quotes", `N4_PROBE_USER="a b"` + "\n", "a b"},
		{"quotes in quotes", `N4_PROBE_USER='"x"'` + "\n", "x"},
		{"comment", "# N4_PROBE_USER=a\n", ""},
		{"longer key", "N4_PROBE_USERX=a\n", ""},
		{"no newline at the end", "N4_PROBE_USER=u", "u"},
		{"CR is kept", "N4_PROBE_USER=u\r\n", "u\r"},
		{"equals in the value", "N4_PROBE_USER=a=b\n", "a=b"},
	} {
		if got := envValue(c.text, "N4_PROBE_USER"); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// Rule: the mode of a file is what `stat -c %a` prints, special bits included.
func TestStatMode(t *testing.T) {
	dir := t.TempDir()
	for mode, want := range map[os.FileMode]uint32{0o600: 0o600, 0o644: 0o644, 0o400: 0o400, 0o600 | os.ModeSetuid: 0o4600, 0o600 | os.ModeSticky: 0o1600} {
		path := filepath.Join(dir, "f")
		os.Remove(path)
		os.WriteFile(path, nil, 0o600)
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
		st, _ := os.Stat(path)
		if got := statMode(st); got != want {
			t.Errorf("mode %v: got %o, want %o", mode, got, want)
		}
	}
}

// Rule: the cleanup timeout is a number of seconds above 0, decimals allowed.
func TestTimeoutOK(t *testing.T) {
	for v, want := range map[string]bool{"60": true, "0.5": true, "1.": false, "0": false, "0.0": false, "00": false, "abc": false, "-3": false, "": false, "1e3": false} {
		if got := timeoutOK(v); got != want {
			t.Errorf("%q: got %v, want %v", v, got, want)
		}
	}
}

// Rule: a value in a curl config string escapes the backslash and the double quote, so a password cannot end the string.
func TestCfgEscape(t *testing.T) {
	if got := cfgEscape(`a"b\c`); got != `a\"b\\c` {
		t.Errorf("got %q", got)
	}
}

// Rule: a request's body is a string as it is and anything else as JSON; the headers come in name order.
func TestRequestBodyAndHeaders(t *testing.T) {
	v, _ := decode([]byte(`{"method":"POST","path":"/p","body":{"a":[1,"<x>"]},"headers":{"B":"2","A":"1"}}`))
	r := request(v, true)
	if r.body != `{"a":[1,"<x>"]}` || len(r.headers) != 2 || r.headers[0] != "A: 1" || r.headers[1] != "B: 2" {
		t.Errorf("got %+v", r)
	}
	s, _ := decode([]byte(`{"method":"POST","path":"/p","body":"raw"}`))
	if got := request(s, false); got.body != "raw" || got.auth {
		t.Errorf("got %+v", got)
	}
}
