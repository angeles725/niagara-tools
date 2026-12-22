package token

import "testing"

// The fingerprint of a secret is stable in a process, differs per secret and per process, and is
// not the secret.
func TestFingerprintIsKeyedAndStable(t *testing.T) {
	a, b := New(300, nil), New(300, nil)
	secret := []byte("Quartz-Maple-4821")
	if first := a.Fingerprint(secret); first != a.Fingerprint(secret) {
		t.Error("not stable")
	}
	if a.Fingerprint(secret) == a.Fingerprint([]byte("Quartz-Maple-4822")) {
		t.Error("two secrets, one fingerprint")
	}
	if a.Fingerprint(secret) == b.Fingerprint(secret) {
		t.Error("two processes, one fingerprint: it can be derived offline")
	}
	if got := a.Fingerprint(secret); len(got) != 64 || got == string(secret) {
		t.Errorf("fingerprint = %q", got)
	}
}
