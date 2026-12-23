package journal_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/journal"
)

const claimID = "0123456789abcdef0123456789abcdef"

func TestAClaimIsOfOneBatchUntilItIsReleased(t *testing.T) {
	dir := t.TempDir()
	j := journal.New(dir)
	release, err := j.ClaimRollback(claimID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := journal.New(dir).ClaimRollback(claimID); err == nil {
		t.Error("the same batch was claimed twice")
	}
	other, err := j.ClaimRollback(strings.Repeat("a", 32))
	if err != nil {
		t.Fatalf("another batch: %v", err)
	}
	other()
	release()
	again, err := j.ClaimRollback(claimID)
	if err != nil {
		t.Fatalf("after release: %v", err)
	}
	again()
	info, err := os.Stat(filepath.Join(dir, "rollback-"+claimID+".lock"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("claim file %v %v", info, err)
	}
}

// Nothing is created for a value that is no batch id (it would be a path), nor a state dir.
func TestNoClaimFileForABadBatchIDOrAMissingStateDir(t *testing.T) {
	dir := t.TempDir()
	for _, id := range []any{"../x", claimID + "\n", "", nil, 1} {
		release, err := journal.New(dir).ClaimRollback(id)
		if err != nil {
			t.Fatalf("%v: %v", id, err)
		}
		release()
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Errorf("%v %v", entries, err)
	}
	missing := filepath.Join(dir, "no-state")
	release, err := journal.New(missing).ClaimRollback(claimID)
	if err != nil {
		t.Fatal(err)
	}
	release()
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Errorf("the state dir was created: %v", err)
	}
}

func TestAClaimFileOpenToOthersIsRefused(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rollback-"+claimID+".lock")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := journal.New(dir).ClaimRollback(claimID); err == nil || !strings.Contains(err.Error(), "chmod 600") {
		t.Errorf("err = %v", err)
	}
}
