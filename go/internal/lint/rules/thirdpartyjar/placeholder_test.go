package thirdpartyjar

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestLicencePlaceholderIsAWarn: a licence entry that still holds the scaffold's `REPLACE THIS FILE` is a WARN
// (exit 0, --strict 1) even beside a licensed pom; the same words outside a licence entry are not.
func TestLicencePlaceholderIsAWarn(t *testing.T) {
	const placeholder = "REPLACE THIS FILE with the verbatim LICENSE text of the embedded library\n"
	const row = "WARN  lint-third-party-jar  JAR!/META-INF/LICENSE-gson.txt: licence: still the scaffold placeholder " +
		"(REPLACE THIS FILE), not the library's licence text: put the verbatim LICENSE in third-party/ and rebuild " +
		"(types/third-party-libraries.md § Licence)\n"
	jar := filepath.Join(t.TempDir(), "my-rt.jar")
	mkjar(t, jar, map[string][]byte{"org/example/lib/X.class": class(52), "META-INF/LICENSE-gson.txt": []byte(placeholder),
		"META-INF/maven/org.example/lib/pom.xml": []byte(licensedPom), "rc/readme.txt": []byte(placeholder)})
	for _, tc := range []struct {
		args []string
		code int
	}{{[]string{jar}, 0}, {[]string{"--strict", jar}, 1}} {
		code, out, errOut := run(tc.args...)
		if want := strings.ReplaceAll(row, "JAR", jar); code != tc.code || out != want || errOut != "" {
			t.Errorf("%v: exit %d out %q err %q\nwant %d %q", tc.args, code, out, errOut, tc.code, want)
		}
	}
}
