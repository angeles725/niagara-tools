package n4kit

import (
	"os/exec"
	"strings"
	"testing"
)

func TestCompletionBashListsVerbsAndIsValidBash(t *testing.T) {
	t.Parallel()
	_, kit := fakeRepo(t)
	code, out, _ := run(t, kit, "completion", "bash")
	if code != 0 || !strings.Contains(out, "complete -F _n4kit n4kit") {
		t.Fatalf("completion bash: %d %q", code, out)
	}
	verbs := []string{"new", "build", "deploy", "lint", "state", "doctor", "verify", "help", "exit-codes", "completion"}
	for _, v := range verbs {
		if !strings.Contains(out, v) {
			t.Errorf("completion has no %s", v)
		}
	}
	if bash, err := exec.LookPath("bash"); err == nil {
		cmd := exec.Command(bash, "-n")
		cmd.Stdin = strings.NewReader(out)
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("bash -n: %v %s", err, b)
		}
	}
	if code, _, errs := run(t, kit, "completion", "zsh"); code != 2 || !strings.Contains(errs, "bash") {
		t.Errorf("completion zsh: %d %q", code, errs)
	}
	if code, _, _ := run(t, kit, "completion"); code != 2 {
		t.Errorf("completion with no shell: %d", code)
	}
}
