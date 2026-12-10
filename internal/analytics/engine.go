// Package analytics computes observed quota changes, never token/request usage.
package analytics

import (
	"context"
	"errors"
	"math"
	"sort"
	"time"

	"gravityquota/internal/history"
)

type Reader interface {
	Walk(context.Context, history.Filter, func(history.Point) error) error
}
type Options struct {
	Forecast   bool
	MaxGap     time.Duration
	Resolution int
	Now        time.Time
}
type Event struct {
	Type          string     `json:"event_type"`
	From          time.Time  `json:"interval_start_utc"`
	At            time.Time  `json:"observed_at_utc"`
	Previous      *float64   `json:"previous_fraction"`
	Current       *float64   `json:"current_fraction"`
	PreviousReset *time.Time `json:"previous_reset_utc,omitempty"`
	CurrentReset  *time.Time `json:"current_reset_utc,omitempty"`
	Evidence      string     `json:"evidence"`
}
type Bin struct {
	At       time.Time `json:"at_utc"`
	FirstAt  time.Time `json:"first_at_utc,omitzero"`
	LastAt   time.Time `json:"last_at_utc,omitzero"`
	MinAt    time.Time `json:"min_at_utc,omitzero"`
	MaxAt    time.Time `json:"max_at_utc,omitzero"`
	First    *float64  `json:"first_fraction"`
	Last     *float64  `json:"last_fraction"`
	Min      *float64  `json:"min_fraction"`
	Max      *float64  `json:"max_fraction"`
	Gap      bool      `json:"gap"`
	Reset    bool      `json:"reset"`
	Decrease bool      `json:"decrease"`
}
type DecreaseBin struct {
	At time.Time `json:"at_utc"`
	PP float64   `json:"observed_decrease_pp"`
}
type Quality struct {
	Missing              int     `json:"missing_samples"`
	Gaps                 int     `json:"observation_gaps"`
	DuplicateTimes       int     `json:"duplicate_timestamps"`
	GenerationBoundaries int     `json:"identity_generation_boundaries"`
	IncompatibleWindows  int     `json:"incompatible_window_boundaries"`
	EventsTruncated      bool    `json:"events_truncated"`
	Coverage             float64 `json:"observed_coverage_fraction"`
	Truncated            bool    `json:"query_truncated"`
}
type Summary struct {
	Current            *float64   `json:"current_remaining_fraction"`
	First              *float64   `json:"first_observed_fraction"`
	Last               *float64   `json:"last_observed_fraction"`
	Lowest             *float64   `json:"lowest_observed_fraction"`
	Highest            *float64   `json:"highest_observed_fraction"`
	NetChangePP        *float64   `json:"net_change_pp"`
	ObservedDecreasePP *float64   `json:"observed_decrease_pp"`
	AverageRate        *float64   `json:"average_observed_decrease_pp_per_hour"`
	PeakRate           *float64   `json:"peak_observed_decrease_pp_per_hour"`
	ResetCount         int        `json:"observed_reset_count"`
	ReplenishmentCount int        `json:"inferred_replenishment_count"`
	LastReset          *time.Time `json:"last_observed_reset_utc,omitempty"`
	NextReset          *time.Time `json:"next_provider_reported_reset_utc,omitempty"`
	Count              int        `json:"observation_count"`
	LastObservation    *time.Time `json:"last_successful_observation_utc,omitempty"`
	AgeSeconds         *float64   `json:"historical_data_age_seconds"`
}
type Forecast struct {
	At                   *time.Time `json:"estimated_depletion_utc,omitempty"`
	Hours                *float64   `json:"estimated_hours_remaining,omitempty"`
	Rate                 *float64   `json:"recent_observed_decrease_pp_per_hour,omitempty"`
	Confidence           string     `json:"confidence"`
	Reason               string     `json:"reason"`
	ResetBeforeDepletion bool       `json:"provider_reset_before_estimated_depletion"`
	Disclaimer           string     `json:"disclaimer"`
}
type Report struct {
	SchemaVersion int           `json:"schema_version"`
	ProfileID     string        `json:"profile_id"`
	ProfileName   string        `json:"profile_name"`
	GroupID       string        `json:"group_id"`
	BucketID      string        `json:"bucket_id"`
	Group         string        `json:"quota_group"`
	Bucket        string        `json:"quota_bucket"`
	Window        string        `json:"quota_window"`
	From          time.Time     `json:"from_utc"`
	Until         time.Time     `json:"until_utc"`
	Summary       Summary       `json:"summary"`
	Quality       Quality       `json:"data_quality"`
	Forecast      Forecast      `json:"forecast"`
	Events        []Event       `json:"events"`
	Chart         []Bin         `json:"chart"`
	Decreases     []DecreaseBin `json:"observed_decrease_bins"`
}

func number(v float64) *float64 { return &v }
func sameReset(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}

func Analyze(ctx context.Context, reader Reader, filter history.Filter, options Options) (Report, error) {
	r := Report{SchemaVersion: 1, ProfileID: filter.ProfileID, GroupID: filter.GroupID, BucketID: filter.BucketID, From: filter.From, Until: filter.Until}
	r.Events, r.Chart, r.Decreases = []Event{}, []Bin{}, []DecreaseBin{}
	r.Forecast = Forecast{Confidence: "insufficient", Reason: "Insufficient data", Disclaimer: "Estimate from recent observed quota decreases; not a guarantee or a measurement of tokens, prompts or requests."}
	if err := filter.Validate(); err != nil {
		return r, err
	}
	if filter.ProfileID == "" || filter.GroupID == "" || filter.BucketID == "" {
		return r, errors.New("analytics requires exactly one profile, group and compatible quota bucket")
	}
	if options.MaxGap <= 0 {
		options.MaxGap = 10 * time.Minute
	}
	if options.Now.IsZero() {
		options.Now = time.Now().UTC()
	}
	resolution := options.Resolution
	if resolution < 8 {
		resolution = 200
	}
	if resolution > 1000 {
		resolution = 1000
	}
	bins := make([]Bin, resolution)
	occupied := make([]bool, resolution)
	duration := filter.Until.Sub(filter.From)
	var previous, firstValid, lastValid *history.Point
	var exposure, covered time.Duration
	decrease, peak := 0.0, 0.0
	compatiblePairs := 0
	uncertainNext := false
	recent := make([]history.Point, 0, 512)
	recentInvalid := false
	decreaseBuckets := map[int64]float64{}
	bucketWidth := time.Hour
	if duration > 7*24*time.Hour {
		bucketWidth = 24 * time.Hour
	}
	addEvent := func(event Event) {
		if len(r.Events) == 512 {
			copy(r.Events, r.Events[1:])
			r.Events = r.Events[:511]
			r.Quality.EventsTruncated = true
		}
		r.Events = append(r.Events, event)
	}
	err := reader.Walk(ctx, filter, func(p history.Point) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if previous != nil && p.At.Before(previous.At) {
			return errors.New("historical data was not ordered; no continuous trend can be reported")
		}
		if p.ProfileID != filter.ProfileID || p.GroupID != filter.GroupID || p.BucketID != filter.BucketID {
			return errors.New("incompatible series in analytics input")
		}
		r.ProfileName, r.Group, r.Bucket, r.Window = p.ProfileName, p.Group, p.Bucket, p.Window
		r.Summary.Count++
		at := p.At
		r.Summary.LastObservation = &at
		r.Summary.NextReset = nil
		if p.Reset != nil && p.Reset.After(options.Now) {
			r.Summary.NextReset = p.Reset
		}
		index := int(float64(p.At.Sub(filter.From)) / float64(duration) * float64(resolution))
		index = max(0, min(index, resolution-1))
		bin := &bins[index]
		if !occupied[index] {
			bin.At = p.At
		}
		if p.Disabled {
			bin.Gap = true
		}
		if p.Fraction != nil && !math.IsNaN(*p.Fraction) && !math.IsInf(*p.Fraction, 0) && *p.Fraction >= 0 && *p.Fraction <= 1 {
			f := *p.Fraction
			if firstValid == nil {
				v := p
				firstValid = &v
				r.Summary.First = number(f)
			}
			v := p
			lastValid = &v
			r.Summary.Last = number(f)
			if r.Summary.Lowest == nil || f < *r.Summary.Lowest {
				r.Summary.Lowest = number(f)
			}
			if r.Summary.Highest == nil || f > *r.Summary.Highest {
				r.Summary.Highest = number(f)
			}
			if !occupied[index] || bin.First == nil {
				bin.First = number(f)
				bin.Min = number(f)
				bin.Max = number(f)
				bin.FirstAt, bin.MinAt, bin.MaxAt = p.At, p.At, p.At
			}
			bin.Last = number(f)
			bin.LastAt = p.At
			if f < *bin.Min {
				bin.Min = number(f)
				bin.MinAt = p.At
			}
			if f > *bin.Max {
				bin.Max = number(f)
				bin.MaxAt = p.At
			}
		} else {
			p.Fraction = nil
			r.Quality.Missing++
			bin.Gap = true
		}
		occupied[index] = true
		compatible := false
		if previous != nil {
			before := *previous
			dt := p.At.Sub(before.At)
			event := Event{From: before.At, At: p.At, Previous: before.Fraction, Current: p.Fraction, PreviousReset: before.Reset, CurrentReset: p.Reset}
			switch {
			case p.Generation != before.Generation:
				r.Quality.GenerationBoundaries++
				event.Type = "identity_generation_boundary"
				event.Evidence = "validated session transition; rates kept separate"
				bin.Gap = true
				recent = nil
				addEvent(event)
			case p.Window != before.Window:
				r.Quality.IncompatibleWindows++
				event.Type = "quota_window_changed"
				event.Evidence = "incompatible provider window metadata"
				bin.Gap = true
				recent = nil
				addEvent(event)
			case p.Disabled || before.Disabled:
				bin.Gap = true
				recent = nil
			case dt == 0:
				r.Quality.DuplicateTimes++
				event.Type = "ambiguous_same_timestamp"
				event.Evidence = "ordering within this instant is unknown"
				uncertainNext = true
				bin.Gap = true
				recent = nil
				recentInvalid = true
				addEvent(event)
			case dt > options.MaxGap:
				r.Quality.Gaps++
				event.Type = "observation_gap"
				event.Evidence = "changes during this interval are unknown"
				bin.Gap = true
				recent = nil
				addEvent(event)
			case uncertainNext:
				uncertainNext = false
				bin.Gap = true
				recent = nil
			case p.Fraction == nil || before.Fraction == nil:
				bin.Gap = true
				recent = nil
			case !sameReset(before.Reset, p.Reset):
				bin.Reset = true
				recent = nil
				if *p.Fraction > *before.Fraction && before.Reset != nil && p.Reset != nil && !before.Reset.After(p.At) && p.Reset.After(*before.Reset) {
					event.Type = "observed_reset_transition"
					event.Evidence = "increase with advanced provider reset timestamp; event time lies within observation interval"
					r.Summary.ResetCount++
					t := p.At
					r.Summary.LastReset = &t
				} else {
					event.Type = "reset_boundary_unknown"
					event.Evidence = "provider reset timestamp changed; no confirmed replenishment"
				}
				addEvent(event)
			case *p.Fraction > *before.Fraction:
				recent = nil
				bin.Reset = true
				if p.Reset == nil {
					event.Type = "inferred_replenishment"
					event.Evidence = "observed increase without provider reset evidence"
					r.Summary.ReplenishmentCount++
				} else {
					event.Type = "unexpected_quota_increase"
					event.Evidence = "increase while provider reset timestamp stayed unchanged"
				}
				addEvent(event)
			default:
				compatible = true
				compatiblePairs++
				exposure += dt
				covered += dt
				pp := (*before.Fraction - *p.Fraction) * 100
				decrease += pp
				rate := pp / dt.Hours()
				peak = max(peak, rate)
				if pp > 0 {
					bin.Decrease = true
					bucket := p.At.UTC().Truncate(bucketWidth).Unix()
					decreaseBuckets[bucket] += pp
				}
			}
			if !compatible {
				recentInvalid = false
			}
		}
		if !p.At.Before(options.Now.Add(-time.Hour)) && p.Fraction != nil {
			if len(recent) == 0 {
				recent = append(recent, p)
			} else if compatible {
				if len(recent) < 2000 {
					recent = append(recent, p)
				} else {
					recentInvalid = true
				}
			}
		}
		v := p
		previous = &v
		return nil
	})
	if errors.Is(err, history.ErrTruncated) {
		r.Quality.Truncated = true
		r.Forecast.Reason = "Query truncated; select a smaller range"
		return r, err
	}
	if err != nil {
		return r, err
	}
	for i, used := range occupied {
		if used {
			r.Chart = append(r.Chart, bins[i])
		}
	}
	keys := []int64{}
	for k := range decreaseBuckets {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	for _, k := range keys {
		r.Decreases = append(r.Decreases, DecreaseBin{time.Unix(k, 0).UTC(), decreaseBuckets[k]})
	}
	if previous != nil {
		age := options.Now.Sub(previous.At).Seconds()
		if age >= 0 {
			r.Summary.AgeSeconds = number(age)
		}
		if !previous.Disabled && age >= 0 && age <= options.MaxGap.Seconds() {
			r.Summary.Current = previous.Fraction
		}
		if previous.At.Before(filter.Until.Add(-options.MaxGap)) {
			r.Quality.Gaps++
		}
	}
	if firstValid != nil && firstValid.At.After(filter.From.Add(options.MaxGap)) {
		r.Quality.Gaps++
	}
	r.Quality.Coverage = min(1, covered.Seconds()/duration.Seconds())
	if firstValid != nil && lastValid != nil && lastValid.At.After(firstValid.At) && r.Quality.GenerationBoundaries == 0 && r.Quality.IncompatibleWindows == 0 && r.Quality.DuplicateTimes == 0 {
		r.Summary.NetChangePP = number((*lastValid.Fraction - *firstValid.Fraction) * 100)
	}
	if compatiblePairs > 0 {
		r.Summary.ObservedDecreasePP = number(decrease)
		r.Summary.AverageRate = number(decrease / exposure.Hours())
		r.Summary.PeakRate = number(peak)
	}
	if !options.Forecast {
		r.Forecast.Reason = "Forecast disabled"
		return r, nil
	}
	if previous != nil && previous.Disabled {
		r.Forecast.Reason = "Quota bucket is disabled"
		return r, nil
	}
	if previous != nil && previous.Reset != nil && !previous.Reset.After(options.Now) {
		r.Forecast.Reason = "Provider reset timestamp is in the past; refresh Live quota"
		return r, nil
	}
	if recentInvalid || len(recent) < 3 || recent[len(recent)-1].At.Sub(recent[0].At) < 15*time.Minute {
		return r, nil
	}
	last := recent[len(recent)-1]
	age := options.Now.Sub(last.At)
	if age < 0 || age > options.MaxGap {
		r.Forecast.Reason = "Latest historical data is not fresh enough"
		return r, nil
	}
	total, maximum := 0.0, 0.0
	elapsed := time.Duration(0)
	for i := 1; i < len(recent); i++ {
		a, b := recent[i-1], recent[i]
		dt := b.At.Sub(a.At)
		if dt <= 0 || dt > options.MaxGap || a.Generation != b.Generation || a.Window != b.Window || !sameReset(a.Reset, b.Reset) {
			return r, nil
		}
		pp := (*a.Fraction - *b.Fraction) * 100
		if pp < 0 {
			return r, nil
		}
		total += pp
		elapsed += dt
		maximum = max(maximum, pp/dt.Hours())
	}
	if total <= 0 || elapsed <= 0 {
		r.Forecast.Reason = "No observed decrease in the recent compatible window"
		return r, nil
	}
	rate := total / elapsed.Hours()
	if maximum > 4*rate {
		r.Forecast.Reason = "Observed decrease rate is too inconsistent"
		return r, nil
	}
	hours := *last.Fraction * 100 / rate
	if math.IsNaN(hours) || math.IsInf(hours, 0) || hours < 0 || hours > 24 {
		r.Forecast.Reason = "Estimated depletion is outside the supported 24-hour horizon"
		return r, nil
	}
	at := last.At.Add(time.Duration(hours * float64(time.Hour)))
	if at.Before(options.Now) {
		r.Forecast.Reason = "Estimate would already be in the past"
		return r, nil
	}
	r.Forecast.At = &at
	r.Forecast.Hours = number(at.Sub(options.Now).Hours())
	r.Forecast.Rate = number(rate)
	r.Forecast.Confidence = "low"
	if len(recent) >= 6 && elapsed >= 30*time.Minute {
		r.Forecast.Confidence = "moderate"
	}
	r.Forecast.Reason = "Recent time-weighted observed decrease; constant future rate assumed"
	if last.Reset != nil && last.Reset.Before(at) && last.Reset.After(options.Now) {
		r.Forecast.ResetBeforeDepletion = true
	}
	return r, nil
}
