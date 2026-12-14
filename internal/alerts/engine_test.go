package alerts

import (
	"strings"
	"testing"
	"time"
)

func ptr(v float64) *float64 { return &v }

func TestEvaluateBaselineSuppressesStartupFlood(t *testing.T) {
	state := NewState()
	cfg := DefaultConfig()
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	reset := now.Add(3 * time.Hour)

	initial := []Profile{
		{
			ID: "p1", Name: "work", HasData: true,
			Buckets: []Bucket{{Group: "Claude", Name: "5h", Fraction: ptr(0.10), ResetAt: &reset}},
		},
		{
			ID: "p2", Name: "personal", NeedsLogin: true,
		},
	}

	if got := Evaluate(&state, cfg, now, initial); len(got) != 0 {
		t.Fatalf("expected 0 startup alerts on baseline, got %+v", got)
	}
	// Repeating the same state must still emit nothing.
	if got := Evaluate(&state, cfg, now.Add(time.Minute), initial); len(got) != 0 {
		t.Fatalf("expected 0 repeat alerts, got %+v", got)
	}
}

func TestEvaluateLowEmptyResetAuthAndSuggestion(t *testing.T) {
	state := NewState()
	cfg := DefaultConfig()
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	reset1 := now.Add(4 * time.Hour)

	// Baseline: work at 80%, personal at 95%.
	Evaluate(&state, cfg, now, []Profile{
		{ID: "p1", Name: "work", HasData: true, Buckets: []Bucket{{Group: "Claude", Name: "5h", Fraction: ptr(0.80), ResetAt: &reset1}}},
		{ID: "p2", Name: "personal", HasData: true, Buckets: []Bucket{{Group: "Claude", Name: "5h", Fraction: ptr(0.95), ResetAt: &reset1}}},
	})

	// Drop work to 15% -> KindLow with suggestion for personal (95%).
	events := Evaluate(&state, cfg, now.Add(10*time.Minute), []Profile{
		{ID: "p1", Name: "work", HasData: true, Buckets: []Bucket{{Group: "Claude", Name: "5h", Fraction: ptr(0.15), ResetAt: &reset1}}},
		{ID: "p2", Name: "personal", HasData: true, Buckets: []Bucket{{Group: "Claude", Name: "5h", Fraction: ptr(0.95), ResetAt: &reset1}}},
	})
	if len(events) != 1 || events[0].Kind != KindLow || !events[0].HasSuggestion || events[0].SuggestionName != "personal" || events[0].SuggestionPct != 95 {
		t.Fatalf("unexpected low alert: %+v", events)
	}
	title, body := FormatToast(events)
	if !strings.Contains(title, "Low quota") || !strings.Contains(body, "work") || !strings.Contains(body, "personal (95%)") {
		t.Fatalf("unexpected low toast: %q / %q", title, body)
	}

	// Staying low (12%) in same cycle -> anti-spam suppresses duplicate Low alert.
	events = Evaluate(&state, cfg, now.Add(15*time.Minute), []Profile{
		{ID: "p1", Name: "work", HasData: true, Buckets: []Bucket{{Group: "Claude", Name: "5h", Fraction: ptr(0.12), ResetAt: &reset1}}},
		{ID: "p2", Name: "personal", HasData: true, Buckets: []Bucket{{Group: "Claude", Name: "5h", Fraction: ptr(0.95), ResetAt: &reset1}}},
	})
	if len(events) != 0 {
		t.Fatalf("duplicate low alert fired in same cycle: %+v", events)
	}

	// Dropping to 0% -> KindEmpty.
	events = Evaluate(&state, cfg, now.Add(20*time.Minute), []Profile{
		{ID: "p1", Name: "work", HasData: true, Buckets: []Bucket{{Group: "Claude", Name: "5h", Fraction: ptr(0.0), ResetAt: &reset1}}},
		{ID: "p2", Name: "personal", HasData: true, Buckets: []Bucket{{Group: "Claude", Name: "5h", Fraction: ptr(0.95), ResetAt: &reset1}}},
	})
	if len(events) != 1 || events[0].Kind != KindEmpty || events[0].SuggestionName != "personal" {
		t.Fatalf("unexpected empty alert: %+v", events)
	}

	// Reset to 100% with new reset time -> KindReset.
	reset2 := now.Add(9 * time.Hour)
	events = Evaluate(&state, cfg, now.Add(5*time.Hour), []Profile{
		{ID: "p1", Name: "work", HasData: true, Buckets: []Bucket{{Group: "Claude", Name: "5h", Fraction: ptr(1.0), ResetAt: &reset2}}},
		{ID: "p2", Name: "personal", HasData: true, Buckets: []Bucket{{Group: "Claude", Name: "5h", Fraction: ptr(0.95), ResetAt: &reset1}}},
	})
	if len(events) != 1 || events[0].Kind != KindReset || events[0].Percent != 100 {
		t.Fatalf("unexpected reset alert: %+v", events)
	}

	// NeedsLogin transition -> KindAuth once.
	events = Evaluate(&state, cfg, now.Add(5*time.Hour+time.Minute), []Profile{
		{ID: "p1", Name: "work", NeedsLogin: true},
	})
	if len(events) != 1 || events[0].Kind != KindAuth {
		t.Fatalf("expected auth alert, got %+v", events)
	}
	events = Evaluate(&state, cfg, now.Add(5*time.Hour+2*time.Minute), []Profile{
		{ID: "p1", Name: "work", NeedsLogin: true},
	})
	if len(events) != 0 {
		t.Fatalf("expected auth alert deduplication, got %+v", events)
	}
}

func TestEvaluateMutedAndBatchedToast(t *testing.T) {
	state := NewState()
	cfg := DefaultConfig()
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	reset := now.Add(2 * time.Hour)

	Evaluate(&state, cfg, now, []Profile{
		{ID: "p1", Name: "a", HasData: true, Buckets: []Bucket{{Group: "Claude", Name: "5h", Fraction: ptr(0.80), ResetAt: &reset}}},
		{ID: "p2", Name: "b", HasData: true, Buckets: []Bucket{{Group: "Gemini", Name: "5h", Fraction: ptr(0.80), ResetAt: &reset}}},
	})

	// While muted, state updates silently without returning events.
	muted := cfg
	muted.MutedUntil = now.Add(time.Hour)
	if got := Evaluate(&state, muted, now.Add(5*time.Minute), []Profile{
		{ID: "p1", Name: "a", HasData: true, Buckets: []Bucket{{Group: "Claude", Name: "5h", Fraction: ptr(0.10), ResetAt: &reset}}},
	}); len(got) != 0 {
		t.Fatalf("muted config emitted alerts: %+v", got)
	}
	// After unmuting, the already-observed low state must NOT fire retroactively.
	if got := Evaluate(&state, cfg, now.Add(2*time.Hour), []Profile{
		{ID: "p1", Name: "a", HasData: true, Buckets: []Bucket{{Group: "Claude", Name: "5h", Fraction: ptr(0.10), ResetAt: &reset}}},
	}); len(got) != 0 {
		t.Fatalf("stale muted state fired after unmute: %+v", got)
	}

	// Multiple events batch into a single toast.
	title, body := FormatToast([]Event{
		{Kind: KindReset, ProfileName: "c", Group: "Gemini", Bucket: "5h", Percent: 100},
		{Kind: KindEmpty, ProfileName: "a", Group: "Claude", Bucket: "5h", Percent: 0, HasSuggestion: true, SuggestionName: "b", SuggestionPct: 80},
		{Kind: KindAuth, ProfileName: "d"},
		{Kind: KindLow, ProfileName: "e", Group: "Claude", Bucket: "5h", Percent: 15},
	})
	if !strings.Contains(title, "4 quota alerts") {
		t.Fatalf("unexpected batched title: %q", title)
	}
	lines := strings.Split(body, "\n")
	if len(lines) != 4 || !strings.Contains(lines[0], "0%") || !strings.Contains(lines[3], "+1 more") {
		t.Fatalf("unexpected batched body:\n%s", body)
	}
}
