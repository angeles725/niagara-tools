package cli

import (
	"strings"
	"testing"
)

func TestToolsFlagTakesCommaSeparatedProfilesAndRepeats(t *testing.T) {
	cfg, _, err := Parse([]string{"--tools", "core,health", "--tools=alarms"})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Tools, " "); got != "core health alarms" {
		t.Errorf("Tools = %q", got)
	}
	if cfg, _, _ := Parse(nil); len(cfg.Tools) != 0 {
		t.Errorf("the default Tools = %v, want none (all)", cfg.Tools)
	}
}

func TestToolsFlagRefusesAnUnknownProfileAtStartupWithExit2(t *testing.T) {
	for _, arg := range []string{"nope", "core,nope", "core,", ""} {
		code, out, errOut := run([]string{"--tools", arg}, "")
		if code != 2 || out != "" || !strings.Contains(errOut, "--tools") || !strings.Contains(errOut, "unknown profile") ||
			!strings.Contains(errOut, "core") {
			t.Errorf("--tools %q: got %d %q %q", arg, code, out, errOut)
		}
	}
}

func TestToolsFlagLimitsTheListedTools(t *testing.T) {
	stdin := `{"id":1,"method":"tools/list"}` + "\n"
	code, out, errOut := run([]string{"--tools", "alarms"}, stdin)
	if code != 0 || errOut != "" {
		t.Fatalf("got %d %q %q", code, out, errOut)
	}
	for _, want := range []string{`"n4_read_alarms"`, `"n4_connect"`, `"n4_help"`} {
		if !strings.Contains(out, want) {
			t.Errorf("--tools alarms lacks %s", want)
		}
	}
	if strings.Contains(out, `"n4_station_health"`) || strings.Contains(out, `"n4_set_slot"`) {
		t.Errorf("--tools alarms lists tools of other profiles")
	}
}

func TestUsageAndHelpNameTheToolsFlag(t *testing.T) {
	_, out, _ := run([]string{"--help"}, "")
	if !strings.Contains(out, "[--tools PROFILE[,PROFILE...]]") || !strings.Contains(out, "\n  --tools PROFILE") ||
		!strings.Contains(out, "n4_help") {
		t.Errorf("help does not describe --tools:\n%s", out)
	}
}

func TestWriteToolsNeedAllowWritesAndTheWriteProfile(t *testing.T) {
	stdin := `{"id":1,"method":"tools/list"}` + "\n"
	state := "--state-dir=" + t.TempDir() + "/s"
	for _, tc := range []struct {
		args         []string
		setSlot, hea bool
	}{
		{[]string{"--allow-writes", state}, true, true},
		{[]string{"--allow-writes", state, "--tools", "core"}, false, false},
		{[]string{"--allow-writes", state, "--tools", "write"}, true, false},
		{[]string{"--tools", "write"}, false, false},
		{[]string{"--allow-writes", state, "--tools", "health,write"}, true, true},
	} {
		code, out, errOut := run(tc.args, stdin)
		if code != 0 || errOut != "" {
			t.Fatalf("%v: got %d %q", tc.args, code, errOut)
		}
		if got := strings.Contains(out, `"n4_set_slot"`); got != tc.setSlot {
			t.Errorf("%v: lists n4_set_slot = %v, want %v", tc.args, got, tc.setSlot)
		}
		if got := strings.Contains(out, `"n4_station_health"`); got != tc.hea {
			t.Errorf("%v: lists n4_station_health = %v, want %v", tc.args, got, tc.hea)
		}
		if !strings.Contains(out, `"n4_connect"`) || !strings.Contains(out, `"n4_help"`) {
			t.Errorf("%v: n4_connect and n4_help must always be listed", tc.args)
		}
	}
}
