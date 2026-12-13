package callbacks

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

func parse(src string) []javasrc.Token {
	code, _ := javasrc.Strip(strings.Split(src, "\n"))
	return javasrc.Tokens(code)
}

func TestScheduled(t *testing.T) {
	toks := parse("class A { void a() { t = Clock.schedule(this, BRelTime.make(5L), tick, null); Clock.schedulePeriodically(this, d, other.x, null); Clock.cancel(gone); } }")
	cs := javasrc.Classes(toks)
	got := Scheduled(toks, cs[0])
	if !got["doTick"] || !got["doD"] || len(got) != 2 {
		t.Errorf("Scheduled = %v, want exactly doTick and doD: no keyword, no qualified name, no Clock.cancel", got)
	}
}

func TestDetached(t *testing.T) {
	toks := parse("void m() { pool.execute(() -> { x(); }); y(); run(n -> n + 1); new Thread(new Runnable() { void run() { z(); } }); w(); }")
	body := [2]int{0, len(toks)}
	ranges := Detached(toks, body)
	if len(ranges) != 3 {
		t.Fatalf("Detached = %v, want a lambda block, a lambda expression and an anonymous class", ranges)
	}
	in := func(name string) bool {
		for i, tk := range toks {
			if tk.Text == name {
				return In(ranges, i)
			}
		}
		return false
	}
	for name, want := range map[string]bool{"x": true, "y": false, "z": true, "w": false, "1": true} {
		if in(name) != want {
			t.Errorf("token %q detached = %v, want %v", name, !want, want)
		}
	}
}
