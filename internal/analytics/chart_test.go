package analytics

import (
	"context"
	"math"
	"testing"
	"time"
)

func TestChartKeepsObservationTimesAndDenseExtrema(t *testing.T) {
	p, f, o := data(.8, .2, .9, .5)
	f.From = p[0].At.Add(-24 * time.Hour)
	f.Until = p[0].At.Add(24 * time.Hour)
	o.Now = p[3].At
	for i := range p {
		p[i].At = p[0].At.Add(time.Duration(i) * time.Second)
	}
	o.Now = p[3].At
	r, err := Analyze(context.Background(), p, f, o)
	if err != nil || len(r.Chart) != 1 {
		t.Fatal("dense series did not stay bounded", err)
	}
	b := r.Chart[0]
	if !b.At.Equal(p[0].At) || !b.FirstAt.Equal(p[0].At) || !b.LastAt.Equal(p[3].At) || !b.MinAt.Equal(p[1].At) || !b.MaxAt.Equal(p[2].At) || *b.Min != .2 || *b.Max != .9 || !b.Reset {
		t.Fatal("bin shifted timestamps, lost extrema or discarded a boundary")
	}
	if r.Summary.ObservedDecreasePP == nil || math.Abs(*r.Summary.ObservedDecreasePP-100) > 1e-8 {
		t.Fatal("chart metadata changed observed usage")
	}
}

func TestThousandsOfSamplesKeepSummaryAndSpikes(t *testing.T) {
	p, f, o := data(.8)
	first := p[0]
	p = p[:0]
	for i := range 5000 {
		v := .8
		if i == 2701 {
			v = .05
		}
		if i == 2702 {
			v = 1
		}
		point := first
		point.At = first.At.Add(time.Duration(i) * time.Second)
		point.Fraction = &v
		p = append(p, point)
	}
	o.Now = p[len(p)-1].At
	f.Until = o.Now
	r, err := Analyze(context.Background(), p, f, o)
	if err != nil || r.Summary.Count != 5000 || len(r.Chart) > 200 || *r.Summary.Current != .8 || *r.Summary.Lowest != .05 || *r.Summary.Highest != 1 {
		t.Fatal("dense data changed the summary or chart bound", err)
	}
	low, high := false, false
	for _, bin := range r.Chart {
		low = low || *bin.Min == .05
		high = high || *bin.Max == 1
	}
	if !low || !high {
		t.Fatal("downsampling discarded an observed spike")
	}
}

func TestDisabledFirstSampleDoesNotDrawContinuousTrend(t *testing.T) {
	p, f, o := data(.8)
	p[0].Disabled = true
	r, err := Analyze(context.Background(), p, f, o)
	if err != nil || !r.Chart[0].Gap || r.Summary.Current != nil || r.Forecast.At != nil {
		t.Fatal("disabled first sample was drawn as usable quota")
	}
}
