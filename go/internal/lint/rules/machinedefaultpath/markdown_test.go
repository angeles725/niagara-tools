package machinedefaultpath

import (
	"strconv"
	"testing"
)

const mdHint = " -- name the account with a placeholder such as <user>; a real home directory is the developer's machine, not the module's"

// mdRow is the row of a machine path in a markdown file (#1504).
func mdRow(file string, line int, path string) string {
	return "WARN  " + ID + "  " + file + ":" + strconv.Itoa(line) + "  machine-specific path \"" + path + "\" in a markdown line" + mdHint + "\n"
}

// TestMarkdownRows: a markdown file is read for machine paths that name a real account (a home, a WSL or Windows
// user directory), in prose and in a fenced command alike; the first path of a line is the row.
func TestMarkdownRows(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"wsl user dir in a command", "# T\n\n```\ngradlew -Pniagara_user_home=/mnt/c/Users/jdoe/Niagara4.13/vendor x\n```\n",
			mdRow("R.md", 4, "/mnt/c/Users/jdoe/Niagara4.13/vendor")},
		{"linux home", "see /home/jdoe/.n4/pw for it\n", mdRow("R.md", 1, "/home/jdoe/.n4/pw")},
		{"macos home in backticks", "the `/Users/jdoe/x` dir\n", mdRow("R.md", 1, "/Users/jdoe/x")},
		{"windows backslash", "at C:\\Users\\jdoe\\AppData here\n", mdRow("R.md", 1, "C:\\Users\\jdoe\\AppData")},
		{"windows forward slash, lower case drive", "at c:/users/jdoe/x\n", mdRow("R.md", 1, "c:/users/jdoe/x")},
		{"first path of a line only", "/home/aa/x and /home/bb/y\n", mdRow("R.md", 1, "/home/aa/x")},
		{"two lines, two rows", "/home/aa/x\nplain\n/home/bb/y\n", mdRow("R.md", 1, "/home/aa/x") + mdRow("R.md", 3, "/home/bb/y")},
		// Not rows: a placeholder, a variable, a tilde, the platform account, a URL, a bare directory.
		{"placeholders and variables", "/mnt/c/Users/<user>/x /home/$USER/x C:\\Users\\%USERNAME%\\x ~/x /home/<account>/y\n", ""},
		{"neutral names", "/home/user/x /Users/username/x /home/you/x /home/example/x /home/me/x /Users/Public/x C:\\Users\\Default\\x\n", ""},
		{"the jace platform account", "ssh then cd /home/niagara/stations\n", ""},
		{"inside a url", "https://example.com/home/jdoe/x and https://example.com/Users/jdoe\n", ""},
		{"a directory name with no account", "the /home/ directory and /Users/ too\n", ""},
		{"no path", "# Heading\n\nplain text, /tmp/x and /opt/Niagara/x are not user homes\n", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := rowsIn(t, "R.md", tc.src); got != tc.want {
				t.Errorf("got\n%swant\n%s", got, tc.want)
			}
		})
	}
}

// TestMarkdownAnywhere: a markdown file is read wherever it sits under the root, srcTest/ and build/ excepted.
func TestMarkdownAnywhere(t *testing.T) {
	if got, want := rowsIn(t, "docs/k/R.md", "/home/jdoe/x\n"), mdRow("docs/k/R.md", 1, "/home/jdoe/x"); got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

// TestOtherFilesKeepTheirReading: the same text in a .java or a .properties file is read as before (PRESERVE).
func TestOtherFilesKeepTheirReading(t *testing.T) {
	if got := rowsIn(t, "A.java", "class A {\n  // see /home/jdoe/x\n}\n"); got != "" {
		t.Errorf("a Java comment is not a default: got %q", got)
	}
	if got, want := rowsIn(t, "a.properties", "d=/home/jdoe/x\n"), rowAt("a.properties", 1, "/home/jdoe/x", value); got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
