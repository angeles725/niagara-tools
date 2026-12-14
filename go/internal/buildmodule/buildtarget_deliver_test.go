package buildmodule

import (
	"strings"
	"testing"
)

// The expected_signer key of a block and the delivery line of a target build (#1486).

// Rule: the block's expected_signer is the signer the build expects, when none is configured: it is handed to
// gradle as -PniagaraSigningAlias and to the gate, and one line names the block.
func TestABuildTargetBlockRecordsTheExpectedSigner(t *testing.T) {
	f := newFixture(t)
	f.homeIs("4.14.0.162")
	path := f.targets("[a]\nniagara_home = " + f.home + "\nexpected_signer = blocksigner\n")
	f.wants("block", f.buildTarget("a"), ExitOK, "==> expected signer: blocksigner (expected_signer of Foo in "+path+" [a])")
	if alias, n := f.alias(); alias != "blocksigner" || n != 1 {
		t.Errorf("gradle got alias %q (%d times), want blocksigner once", alias, n)
	}
	if !strings.Contains(f.call(gateScript), " <--expected-signer> <blocksigner> ") {
		t.Errorf("the gate was not given the block's signer: %q", f.call(gateScript))
	}
}

// Rule: the block's signer replaces BUILD-STATE.md's, and a configured alias that differs is exit 10 before gradle,
// naming the block.
func TestTheBlockSignerReplacesTheStateRecordAndHoldsTheAlias(t *testing.T) {
	f := newFixture(t)
	f.homeIs("4.14.0.162")
	f.ownState(envelope("Foo", "expected_signer: staterecord"))
	f.targets("[a]\nniagara_home = " + f.home + "\nexpected_signer = blocksigner\n")
	f.wants("block over state", f.buildTarget("a"), ExitOK, "expected_signer of Foo in")
	if alias, _ := f.alias(); alias != "blocksigner" {
		t.Errorf("gradle got alias %q, want the block's", alias)
	}
	g := newFixture(t)
	g.signs() // acmesigner is configured
	g.homeIs("4.14.0.162")
	path := g.targets("[a]\nniagara_home = " + g.home + "\nexpected_signer = blocksigner\n")
	g.wants("mismatch", g.buildTarget("a"), ExitEnv, "niagaraSigningAlias=acmesigner is configured", "records expected_signer: blocksigner ("+path+" [a])")
	g.wantsNoRun()
}

// Rule: a target build that passes ends with one line, the modules path of the install the block names, so a loop over
// targets shows where each build is delivered. A block with no modules_dir adds no line.
func TestATargetBuildEndsWithTheModulesPathOfItsInstall(t *testing.T) {
	f := newFixture(t)
	f.signs()
	f.homeIs("4.14.0.162")
	f.targets("[a]\nniagara_home = " + f.home + "\nmodules_dir = /mnt/c/N4/4.14/modules\n[b]\nniagara_home = " + f.home + "\n")
	f.wants("a", f.buildTarget("a"), ExitOK)
	if !strings.HasSuffix(f.out, "==> install into: /mnt/c/N4/4.14/modules\n") {
		t.Errorf("the last line is not the install path:\n%s", f.out)
	}
	f.out = ""
	f.wants("b", f.buildTarget("b"), ExitOK)
	if strings.Contains(f.out, "install into:") {
		t.Errorf("a block with no modules_dir printed an install path:\n%s", f.out)
	}
	g := newFixture(t)
	g.signs()
	g.wants("no target", g.build("--no-drift-check", "--no-report"), ExitOK)
	if strings.Contains(g.out, "install into:") {
		t.Errorf("a build with no target printed an install path:\n%s", g.out)
	}
}
