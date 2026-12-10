package analytics

import (
	"context"
	"math"
	"testing"
	"time"

	"gravityquota/internal/history"
)

type points []history.Point

func (p points) Walk(ctx context.Context, _ history.Filter, visit func(history.Point) error) error {
	for _, v := range p {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := visit(v); err != nil {
			return err
		}
	}
	return nil
}
func data(values ...float64) (points, history.Filter, Options) {
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	list := points{}
	for i, v := range values {
		f := v
		list = append(list, history.Point{ObservationID: "obs", ProfileID: "profile1", ProfileName: "alpha", Generation: "generation1", At: now.Add(time.Duration(i) * 10 * time.Minute), Source: "synthetic", Sample: history.Sample{GroupID: "group", BucketID: "bucket", Group: "Models", Bucket: "Window", Window: "same", Fraction: &f}})
	}
	until := now.Add(time.Duration(max(1, len(values)-1)) * 10 * time.Minute)
	return list, history.Filter{ProfileID: "profile1", GroupID: "group", BucketID: "bucket", From: now.Add(-time.Minute), Until: until.Add(time.Minute)}, Options{Forecast: true, Now: until, MaxGap: 15 * time.Minute}
}
func TestObservedDecreaseNotTokenUsage(t *testing.T) {
	p, f, o := data(1, .82, .7)
	r, err := Analyze(context.Background(), p, f, o)
	if err != nil {
		t.Fatal(err)
	}
	if r.Summary.ObservedDecreasePP == nil || math.Abs(*r.Summary.ObservedDecreasePP-30) > 1e-9 || r.Summary.NetChangePP == nil || math.Abs(*r.Summary.NetChangePP+30) > 1e-9 {
		t.Fatalf("incorrect pp metrics: %+v", r.Summary)
	}
	if r.Summary.Count != 3 || r.Forecast.At == nil || r.Forecast.Confidence == "high" {
		t.Fatalf("forecast constraints: %+v", r.Forecast)
	}
	for _, bin := range r.Chart {
		if bin.Min == nil || bin.Max == nil || *bin.Min > *bin.Max {
			t.Fatal("downsampling lost extrema")
		}
	}
}
func TestMissingSparseAndDuplicateData(t *testing.T) {
	for _, count := range []int{0, 1} {
		p, f, o := data(.4)
		p = p[:count]
		r, err := Analyze(context.Background(), p, f, o)
		if err != nil || r.Summary.ObservedDecreasePP != nil || r.Forecast.At != nil {
			t.Fatalf("insufficient data produced metric: %+v %v", r, err)
		}
	}
	p, f, o := data(.9, .8, .7)
	p[1].Fraction = nil
	r, err := Analyze(context.Background(), p, f, o)
	if err != nil || r.Quality.Missing != 1 || r.Summary.ObservedDecreasePP != nil || r.Forecast.At != nil {
		t.Fatal("missing was treated as zero or continuous")
	}
	p, f, o = data(.9, .8, .7)
	p[1].At = p[0].At
	r, err = Analyze(context.Background(), p, f, o)
	if err != nil || r.Quality.DuplicateTimes != 1 || r.Forecast.At != nil || r.Summary.NetChangePP != nil {
		t.Fatal("duplicate timestamp gave precise estimate")
	}
	p, f, o = data(.9, .8, .7)
	p[1].At = p[0].At.Add(-time.Minute)
	if _, err := Analyze(context.Background(), p, f, o); err == nil {
		t.Fatal("unordered input accepted without warning")
	}
}
func TestResetEvidenceAndNoClockFabrication(t *testing.T) {
	p, f, o := data(.12, .05, 1)
	oldReset := p[1].At.Add(5 * time.Minute)
	newReset := oldReset.Add(time.Hour)
	p[0].Reset = &oldReset
	p[1].Reset = &oldReset
	p[2].Reset = &newReset
	r, err := Analyze(context.Background(), p, f, o)
	if err != nil || r.Summary.ResetCount != 1 || r.Summary.ObservedDecreasePP == nil || math.Abs(*r.Summary.ObservedDecreasePP-7) > 1e-8 || r.Forecast.At != nil {
		t.Fatalf("reset detection: %+v %v", r, err)
	}
	if len(r.Events) != 1 || r.Events[0].Type != "observed_reset_transition" || !r.Events[0].From.Equal(p[1].At) {
		t.Fatal("reset assigned invented exact time")
	}
	p, f, o = data(.2, .2, .2)
	past := p[0].At.Add(-time.Hour)
	for i := range p {
		p[i].Reset = &past
	}
	r, err = Analyze(context.Background(), p, f, o)
	if err != nil || r.Summary.ResetCount != 0 || r.Summary.Last == nil || *r.Summary.Last != .2 {
		t.Fatal("clock crossing fabricated replenishment")
	}
	p, f, o = data(.2, .4, .5)
	same := p[2].At.Add(time.Hour)
	for i := range p {
		p[i].Reset = &same
	}
	r, err = Analyze(context.Background(), p, f, o)
	if err != nil || r.Summary.ResetCount != 0 || r.Events[0].Type != "unexpected_quota_increase" {
		t.Fatal("increase called confirmed reset")
	}
}
func TestGapsGenerationAndForecastReset(t *testing.T) {
	p, f, o := data(.8, .7, .6)
	p[2].At = p[1].At.Add(time.Hour)
	f.Until = p[2].At.Add(time.Minute)
	o.Now = p[2].At
	r, err := Analyze(context.Background(), p, f, o)
	if err != nil || r.Quality.Gaps == 0 || r.Forecast.At != nil || !r.Chart[len(r.Chart)-1].Gap {
		t.Fatal("gap joined as continuous usage")
	}
	p, f, o = data(.8, .7, .6)
	p[2].Generation = "generation2"
	r, err = Analyze(context.Background(), p, f, o)
	if err != nil || r.Quality.GenerationBoundaries != 1 || r.Forecast.At != nil || r.Summary.NetChangePP != nil {
		t.Fatal("reauthentication generations mixed")
	}
	p, f, o = data(.8, .7, .6)
	reset := o.Now.Add(5 * time.Minute)
	for i := range p {
		p[i].Reset = &reset
	}
	r, err = Analyze(context.Background(), p, f, o)
	if err != nil || r.Forecast.At == nil || !r.Forecast.ResetBeforeDepletion {
		t.Fatal("provider reset before depletion not reported")
	}
	p, f, o = data(.8, .8, .8)
	r, err = Analyze(context.Background(), p, f, o)
	if err != nil || r.Forecast.At != nil || r.Summary.AverageRate == nil || *r.Summary.AverageRate != 0 {
		t.Fatal("zero decrease forecast")
	}
}
