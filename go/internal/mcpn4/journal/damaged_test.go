package journal

// A journal line changed after it was written never allows a second rollback (#1820).

import (
	"os"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

const original, rollback = "0123456789abcdef0123456789abcdef", "fedcba9876543210fedcba9876543210"

func row(kv ...string) *pyjson.Object {
	o := pyjson.NewObject()
	for i := 0; i < len(kv); i += 2 {
		o.Set(kv[i], kv[i+1])
	}
	return o
}

// rolledBack is the journal of one write and its rollback.
func rolledBack(t *testing.T) (*Journal, string) {
	t.Helper()
	j := New(t.TempDir() + "/state")
	for _, e := range []*pyjson.Object{
		row("batch_id", original, "phase", "intent", "tool", "n4_set_slot"),
		row("batch_id", original, "phase", "result", "verdict", "verified"),
		row("batch_id", rollback, "ts", "2026-12-22T10:00:00", "tool", "n4_rollback", "phase", "intent", "rollback_of", original),
		row("batch_id", rollback, "phase", "result", "verdict", "verified"),
	} {
		if err := j.Append(e); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(j.Path)
	if err != nil {
		t.Fatal(err)
	}
	return j, string(data)
}

func allowsAgain(j *Journal) bool {
	_, err := j.RollbackTarget(original)
	return err == nil && j.EarlierRollbacks(original) == nil
}

func TestNoBitFlipAllowsASecondRollback(t *testing.T) {
	j, data := rolledBack(t)
	if allowsAgain(j) {
		t.Fatal("the undamaged journal allows a second rollback")
	}
	allowed := 0
	for i := 0; i < len(data); i++ {
		for bit := range 8 {
			damaged := []byte(data)
			damaged[i] ^= 1 << bit
			if err := os.WriteFile(j.Path, damaged, 0o600); err != nil {
				t.Fatal(err)
			}
			if allowsAgain(j) {
				allowed++
				if allowed <= 3 {
					t.Logf("byte %d bit %d: %q", i, bit, damaged[max(i-20, 0):min(i+20, len(damaged))])
				}
			}
		}
	}
	if allowed > 0 {
		t.Errorf("%d single-bit flips allow a second rollback", allowed)
	}
}

// Lines written before the checksum read and roll back as they did.
func TestALineWithoutAChecksumStillRollsBack(t *testing.T) {
	j, _ := rolledBack(t)
	old := `{"batch_id": "` + original + `", "phase": "intent", "tool": "n4_set_slot"}` + "\n" +
		`{"batch_id": "` + original + `", "phase": "result", "verdict": "verified"}` + "\n"
	if err := os.WriteFile(j.Path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if !allowsAgain(j) {
		t.Error("an old journal does not roll back")
	}
}

func TestADamagedLineSaysWhy(t *testing.T) {
	j, data := rolledBack(t)
	if err := os.WriteFile(j.Path, []byte(strings.Replace(data, `"n4_rollback"`, `"n4_rollbacc"`, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := j.RollbackTarget(original)
	if err == nil || !strings.Contains(err.Error(), "3 (ChecksumError)") || !strings.Contains(err.Error(), "changed after") {
		t.Errorf("err = %v", err)
	}
	views, bad, _ := j.Scan()
	if len(views) != 1 || len(bad) != 1 || bad[0].Known {
		t.Errorf("views = %d, unreadable = %v", len(views), bad)
	}
}
