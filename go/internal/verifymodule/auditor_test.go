package verifymodule

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// auditorJar writes Foo-rt.jar holding the named entries (name -> bytes) in a new temp dir and returns the dir. The
// compiled classes are the fixtures of go/internal/jarversion/testdata (javac --release 8 output).
func auditorJar(t *testing.T, entries map[string][]byte, order ...string) string {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, n := range order {
		w, _ := zw.Create(n)
		w.Write(entries[n])
	}
	zw.Close()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Foo-rt.jar"), buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func fixtureClass(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("../jarversion/testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// auditorRows are the auditor-tamper rows of the gate's output.
func auditorRows(out string) []string {
	var rows []string
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, " auditor-tamper ") {
			rows = append(rows, l)
		}
	}
	return rows
}

const auditorTail = " -- the general auditor has no permission check, so a module that switches it off leaves no audit trail" +
	" (types/security.md § 1.4)"

// TestAuditorTamper: a class whose constant pool references Sys.setAuditor, Nre.auditor or
// Nre.setSecurityAuditor is a WARN row naming the class and the names it references (exit 0, --strict FAIL);
// a clean jar and a class that cannot be parsed (the bytecode row reports it) give no row. #1209 part 3.
func TestAuditorTamper(t *testing.T) {
	tamper, clean := fixtureClass(t, "Tamper.class"), fixtureClass(t, "Clean.class")
	cut := []byte("\xca\xfe\xba\xbe\x00\x00\x00\x34")
	for _, tc := range []struct {
		name    string
		entries map[string][]byte
		order   []string
		flags   []string
		sum     string // part of the summary line: the WARN is counted, the unsigned fixture jar's FAILs are not new
		want    []string
	}{
		{"one class", map[string][]byte{"com/acme/Tamper.class": tamper}, []string{"com/acme/Tamper.class"}, nil, "1 warned",
			[]string{"WARN  auditor-tamper  @DIR@/Foo-rt.jar  1 class references the station auditor setters: com.acme.Tamper" +
				" (Sys.setAuditor, Nre.auditor, Nre.setSecurityAuditor)" + auditorTail}},
		{"strict", map[string][]byte{"com/acme/Tamper.class": tamper}, []string{"com/acme/Tamper.class"}, []string{"--strict"}, "0 warned",
			[]string{"FAIL  auditor-tamper  @DIR@/Foo-rt.jar  1 class references the station auditor setters: com.acme.Tamper" +
				" (Sys.setAuditor, Nre.auditor, Nre.setSecurityAuditor)" + auditorTail}},
		{"two classes", map[string][]byte{"com/acme/Tamper.class": tamper, "com/b/Tamper2.class": tamper, "com/acme/Clean.class": clean},
			[]string{"com/acme/Tamper.class", "com/acme/Clean.class", "com/b/Tamper2.class"}, nil, "1 warned",
			[]string{"WARN  auditor-tamper  @DIR@/Foo-rt.jar  2 classes reference the station auditor setters: com.acme.Tamper" +
				" (Sys.setAuditor, Nre.auditor, Nre.setSecurityAuditor), com.b.Tamper2 (Sys.setAuditor, Nre.auditor, Nre.setSecurityAuditor)" + auditorTail}},
		{"clean jar", map[string][]byte{"com/acme/Clean.class": clean}, []string{"com/acme/Clean.class"}, nil, "0 warned", nil},
		{"header-only class", map[string][]byte{"com/x/A.class": cut}, []string{"com/x/A.class"}, nil, "0 warned", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := auditorJar(t, tc.entries, tc.order...)
			_, out, _ := runMain(dir, append(tc.flags, "@DIR@/Foo-rt.jar")...)
			got := auditorRows(out)
			if strings.Join(got, "\n") != strings.Join(tc.want, "\n") {
				t.Fatalf("auditor-tamper rows:\n%s\nwant:\n%s\nfull output:\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"), out)
			}
			if !strings.Contains(out, tc.sum) {
				t.Errorf("summary lacks %q:\n%s", tc.sum, out)
			}
		})
	}
}
