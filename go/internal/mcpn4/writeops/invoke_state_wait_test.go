package writeops_test

import (
	"testing"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

// overrideReads plans an override of 12 on a NumericWritable and answers each read-back load with the
// next of states (the last one repeats): "0.0 at the fallback" is the point before the override applies.
func overrideReads(t *testing.T, states ...*pyjson.Object) (*seq, string, any) {
	t.Helper()
	defer writeops.SetStateNow(func() time.Time { return readNow })()
	args := obj("ord", boolWritable, "action", "override", "arg", pyjson.FloatNumber(12), "duration_ms", pyjson.IntLiteral("30000"))
	pl := &loads{nodes: withStation(obj(boolWritable, obj("", obj("h", "5", "t", "control:NumericWritable"))))}
	p, err := writeops.InvokeAction.Plan(pl, args)
	if err != nil {
		t.Fatal(err)
	}
	c := &seq{next: states}
	_, _, observed, verdict, err := writeops.InvokeAction.Readback(c, args, p, []any{"reply"}, p.Inverse)
	if err != nil {
		t.Fatal(err)
	}
	return c, verdict, observed
}

// numericOut is the point as the station sends it: still on the fallback, or holding the override of
// 12 with its 30 s overrideExpiration.
func numericOut(value, status string) *pyjson.Object {
	n := outNodes("control:NumericWritable", "baja:StatusNumeric", value, status)
	if status == atLevel8 {
		n.Set("overrideExpiration", obj("t", "baja:AbsTime", "v", at(30*time.Second)))
	}
	return n
}

// #1461, seen live on 4.15.6.20 (1 run in 3): the first read still shows {0.0, def} while the override
// is applying; the second read shows it.
func TestOverrideReadBackAppliedOnTheSecondRead(t *testing.T) {
	defer writeops.SetStateReadWait(time.Millisecond)()
	c, verdict, observed := overrideReads(t, numericOut("0.0", atFallback), numericOut("12.0", atLevel8))
	v, _ := observed.(*pyjson.Object).Get("value")
	if verdict != "verified" || c.n != 2 || v != 12.0 {
		t.Errorf("verdict %q, reads %d, observed %s", verdict, c.n, js(t, observed))
	}
}

// The wait is bounded by time, not by a count of reads: a station that applies the override after
// more than a few reads is still verified.
func TestOverrideReadBackAppliedAfterManyReads(t *testing.T) {
	defer writeops.SetStateReadWait(time.Millisecond)()
	states := []*pyjson.Object{}
	for i := 0; i < 7; i++ {
		states = append(states, numericOut("0.0", atFallback))
	}
	c, verdict, _ := overrideReads(t, append(states, numericOut("12.0", atLevel8))...)
	if verdict != "verified" || c.n != 8 {
		t.Errorf("verdict %q, reads %d", verdict, c.n)
	}
}

// An override that never applies is a mismatch once the bounded time has passed, and the reads stop.
func TestOverrideReadBackThatNeverAppliesIsAMismatchAfterTheBudget(t *testing.T) {
	defer writeops.SetStateReadWait(5 * time.Millisecond)()
	defer writeops.SetStateReadBudget(60 * time.Millisecond)()
	start := time.Now()
	c, verdict, observed := overrideReads(t, numericOut("0.0", atFallback))
	if verdict != "mismatch" || c.n < 3 || c.n > 20 || time.Since(start) > 2*time.Second {
		t.Errorf("verdict %q, reads %d, after %v, observed %s", verdict, c.n, time.Since(start), js(t, observed))
	}
}

// The default budget is the 2 seconds #1461 asks for.
func TestStateReadBudgetDefaultsToTwoSeconds(t *testing.T) {
	if b := writeops.StateReadBudget(); b != 2*time.Second {
		t.Errorf("budget %v", b)
	}
}
