package linescan

import (
	"regexp"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

func TestArgs(t *testing.T) {
	for src, want := range map[string]int{"f()": 0, "f(a)": 1, "f(a, g(b, c), new int[]{1, 2})": 3, "f(a, b": 2} {
		toks := javasrc.Tokens([]string{src})
		if got := Args(toks, 1); got != want {
			t.Errorf("Args(%q) = %d, want %d", src, got, want)
		}
	}
}

func TestWaivedAbove(t *testing.T) {
	marker := regexp.MustCompile(`x-ok:[ \t]+\S`)
	f := javasrc.NewFile("A.java", []string{"// x-ok: why", "@Override", "void a() {}", "// x-ok:", "void b() {}", "int c; // x-ok: why", "void d() {}"})
	for _, tc := range []struct {
		line int
		skip bool
		want bool
	}{{2, true, true}, {2, false, false}, {4, true, false}, {6, true, false}, {0, true, false}} {
		if got := WaivedAbove(f, tc.line, marker, tc.skip); got != tc.want {
			t.Errorf("WaivedAbove(line %d, skip %v) = %v, want %v", tc.line, tc.skip, got, tc.want)
		}
	}
}

func TestSchedules(t *testing.T) {
	toks := javasrc.Tokens([]string{"Clock.schedule(this, f(a, b), doTick, null); x = Clock.schedulePeriodically(this, BRelTime.make(1), refresh);"})
	got := Schedules(toks)
	if len(got) != 2 || got[0].Method != "schedule" || len(got[0].Args) != 4 || got[1].Method != "schedulePeriodically" || len(got[1].Args) != 3 {
		t.Fatalf("Schedules = %+v", got)
	}
	acts := ScheduledActions(toks)
	if len(acts) != 2 || acts["doTick"] != "Clock.schedule" || acts["refresh"] != "Clock.schedulePeriodically" {
		t.Errorf("ScheduledActions = %v", acts)
	}
}
