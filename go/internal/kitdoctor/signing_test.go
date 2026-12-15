package kitdoctor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const canary = "CANARY-PRIVATE-MATERIAL"

func profile(t *testing.T, home, dir, name string, mode os.FileMode) string {
	t.Helper()
	d := filepath.Join(home, dir)
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(d, name)
	if err := os.WriteFile(p, []byte(canary), mode); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSigningPassesOnAProfileFileAndNeverShowsItsContent(t *testing.T) {
	home := t.TempDir()
	profile(t, home, ".tridium/security", "niagara.signing.xml", 0o600)
	profile(t, home, ".config/n4-signing", "lab.signing.xml", 0o600)
	r := checkSigning(Host{Home: home})
	if r.Status != Pass || !has(r.Detail, "2 signing profile files") {
		t.Errorf("row = %+v", r)
	}
	if all := r.Check + r.Detail + r.Fix; strings.Contains(all, canary) || strings.Contains(all, "niagara.signing.xml") {
		t.Errorf("row leaks content or a profile name: %+v", r)
	}
}

func TestSigningWarnsWhenAbsentWithTheFix(t *testing.T) {
	r := checkSigning(Host{Home: t.TempDir()})
	if r.Status != Warn || !has(r.Detail, "no *.signing.xml") || !has(r.Fix, "signing-doctor.sh", ".tridium/security") {
		t.Errorf("row = %+v", r)
	}
}

func TestSigningFailsWhenNoOneCanReadTheFile(t *testing.T) {
	home := t.TempDir()
	profile(t, home, ".tridium/security", "niagara.signing.xml", 0o000)
	// The test user owns the file: a uid that is not the owner, in no group, finds only the world bits.
	r := checkSigningAs(Host{Home: home}, -1, nil)
	if r.Status != Fail || !has(r.Detail, "not readable") || !has(r.Fix, "chmod") {
		t.Errorf("row = %+v", r)
	}
}

func TestReadableFollowsOwnerGroupAndWorldBits(t *testing.T) {
	cases := []struct {
		mode      os.FileMode
		uid, gid  int
		fuid, fg  int
		groups    []int
		want, why string
	}{
		{0o400, 5, 5, 5, 9, nil, "y", "owner bit"},
		{0o040, 5, 5, 6, 5, nil, "y", "group bit"},
		{0o040, 5, 5, 6, 7, []int{7}, "y", "supplementary group"},
		{0o004, 5, 5, 6, 7, nil, "y", "world bit"},
		{0o040, 5, 5, 6, 7, nil, "n", "group bit, not in group"},
		{0o000, 0, 0, 6, 7, nil, "y", "root"},
		{0o000, 5, 5, 5, 5, nil, "n", "no bits"},
	}
	for _, c := range cases {
		if got := readableBy(c.mode, c.fuid, c.fg, c.uid, append([]int{c.gid}, c.groups...)) == (c.want == "y"); !got {
			t.Errorf("%s: readableBy(%o, file %d:%d, user %d %v) wrong", c.why, c.mode, c.fuid, c.fg, c.uid, c.groups)
		}
	}
}

func TestPrivateMaterialIsNeverOpened(t *testing.T) {
	for _, f := range []string{"signing.go", "ghauth.go"} {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, banned := range []string{"os.Open", "ReadFile", "ioutil", "os.Create", "sha256", "md5"} {
			if strings.Contains(string(src), banned) {
				t.Errorf("%s uses %s: private material is checked by stat only", f, banned)
			}
		}
	}
}
