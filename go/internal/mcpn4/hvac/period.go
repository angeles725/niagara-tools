// Package hvac holds the rules of n4_hvac_faults: pure functions over history series (the Series of
// package refrig), every threshold a parameter. Nothing here reads a station.
package hvac

import (
	"sort"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/refrig"
)

// Input is one history of a rule. A sample holds until the next one; with MaxGap above 0 it stops
// holding after MaxGap, and the rule cannot find anything while an input holds no value.
type Input struct {
	S      refrig.Series
	MaxGap time.Duration
}

// Eval judges one stretch in which no input changed: v are the values of the rule's inputs, in order.
// It returns whether the stretch is a hit and a score (the largest score of a period is its Peak).
type Eval func(t time.Time, v []float64) (hit bool, score float64)

// Options bound a search: End cuts the last stretch, Extra adds times at which Eval must be asked again
// (a settle time ends between two samples).
type Options struct {
	End   time.Time
	Extra []time.Time
}

// Period is one run of hit stretches: [Start, End), the time-weighted mean of each input and the peak
// score. Open is true when the period reaches End (it may go on).
type Period struct {
	Start, End time.Time
	Open       bool
	Mean       []float64
	Peak       float64
}

// Duration is End - Start.
func (p Period) Duration() time.Duration { return p.End.Sub(p.Start) }

// Interval is the period as a refrig.Interval.
func (p Period) Interval() refrig.Interval {
	return refrig.Interval{Start: p.Start, End: p.End, Open: p.Open}
}

// Find aligns the inputs and the gates by holding the last value of each, and returns the periods in
// which Eval hit while every gate was above 0. A gate with no value at that time, or an input with none,
// is no hit: what is unknown is never a finding.
func Find(in, gates []Input, opt Options, eval Eval) []Period {
	all := append(append([]Input{}, in...), gates...)
	var out []Period
	var cur *Period
	var sums []float64
	closeCur := func() {
		if cur != nil {
			total := cur.Duration().Seconds()
			for i := range cur.Mean {
				cur.Mean[i] = sums[i] / total
			}
			out = append(out, *cur)
			cur = nil
		}
	}
	times := eventTimes(all, opt)
	for i, t := range times {
		next := opt.End
		if i+1 < len(times) && times[i+1].Before(next) {
			next = times[i+1]
		}
		vals, ok := valuesAt(all, t)
		hit, score := false, 0.0
		if ok && gatesOpen(vals[len(in):]) {
			hit, score = eval(t, vals[:len(in)])
		}
		if !hit {
			closeCur()
			continue
		}
		if cur == nil {
			cur = &Period{Start: t, Mean: make([]float64, len(in))}
			sums = make([]float64, len(in))
		}
		cur.End, cur.Open = next, !next.Before(opt.End)
		if score > cur.Peak {
			cur.Peak = score
		}
		for k := range sums {
			sums[k] += vals[k] * next.Sub(t).Seconds()
		}
	}
	closeCur()
	return out
}

// AtLeast keeps the periods that lasted at least d.
func AtLeast(ps []Period, d time.Duration) []Period {
	var out []Period
	for _, p := range ps {
		if p.Duration() >= d {
			out = append(out, p)
		}
	}
	return out
}

func gatesOpen(v []float64) bool {
	for _, x := range v {
		if x <= 0 {
			return false
		}
	}
	return true
}

// eventTimes are the moments before End at which some input changes, sorted and unique.
func eventTimes(in []Input, opt Options) []time.Time {
	var ts []time.Time
	add := func(t time.Time) {
		if t.Before(opt.End) {
			ts = append(ts, t)
		}
	}
	for _, x := range in {
		for _, s := range x.S {
			add(s.T)
			if x.MaxGap > 0 {
				add(s.T.Add(x.MaxGap))
			}
		}
	}
	for _, t := range opt.Extra {
		add(t)
	}
	sort.Slice(ts, func(i, j int) bool { return ts[i].Before(ts[j]) })
	out := ts[:0]
	for _, t := range ts {
		if len(out) == 0 || !t.Equal(out[len(out)-1]) {
			out = append(out, t)
		}
	}
	return out
}

// valuesAt is the value in force of every input at t; false when one holds none (no sample yet, or older than its MaxGap).
func valuesAt(in []Input, t time.Time) ([]float64, bool) {
	vals := make([]float64, len(in))
	for i, x := range in {
		j := sort.Search(len(x.S), func(j int) bool { return x.S[j].T.After(t) })
		if j == 0 || (x.MaxGap > 0 && !t.Before(x.S[j-1].T.Add(x.MaxGap))) {
			return nil, false
		}
		vals[i] = x.S[j-1].V
	}
	return vals, true
}
