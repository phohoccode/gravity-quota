//go:build windows

package profiles

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gravityquota/internal/agy"
	"gravityquota/internal/alerts"
)

func TestSharedAlertStateDeduplicatesAcrossCallers(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	cfg := alerts.DefaultConfig()
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	reset := now.Add(4 * time.Hour)

	makeRow := func(frac float64) []Result {
		f := frac
		return []Result{{
			ID: "prof-1", Name: "work", Status: Live,
			Snapshot: &agy.Snapshot{
				Groups: []agy.Group{{
					Name:    "Claude",
					Buckets: []agy.Bucket{{Name: "5h", Fraction: &f, Reset: &reset}},
				}},
			},
		}}
	}

	// Baseline establishes state cleanly with 0 alerts.
	if events, err := store.EvaluateAlerts(ctx, cfg, now, makeRow(0.90)); err != nil || len(events) != 0 {
		t.Fatalf("baseline failed: events=%+v err=%v", events, err)
	}

	// First caller (e.g. Dashboard) observes drop to 10% -> emits 1 alert.
	events, err := store.EvaluateAlerts(ctx, cfg, now.Add(time.Minute), makeRow(0.10))
	if err != nil || len(events) != 1 || events[0].Kind != alerts.KindLow {
		t.Fatalf("expected 1 low alert, got %+v err=%v", events, err)
	}

	// Second caller (e.g. Tray reading the same data dir) observes same 10% -> 0 alerts.
	events, err = store.EvaluateAlerts(ctx, cfg, now.Add(time.Minute+5*time.Second), makeRow(0.10))
	if err != nil || len(events) != 0 {
		t.Fatalf("expected cross-process deduplication, got %+v err=%v", events, err)
	}
}

func TestTraySingleInstanceLock(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)

	unlock1, err := store.LockTray(ctx)
	if err != nil {
		t.Fatalf("first tray lock failed: %v", err)
	}
	defer unlock1()

	if _, err := store.LockTray(ctx); !errors.Is(err, ErrTrayRunning) {
		t.Fatalf("expected ErrTrayRunning for second tray lock, got %v", err)
	}

	unlock1()

	unlock2, err := store.LockTray(ctx)
	if err != nil {
		t.Fatalf("tray lock after release failed: %v", err)
	}
	unlock2()
}

func TestDashboardSettingsUpgradeDefaultsAlertsEnabled(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)

	// Simulate an existing v0.4.0 dashboard.json without an "alerts" block.
	legacy := `{"refresh_mode":"adaptive","refresh_interval":"5m0s"}`
	path := filepath.Join(store.Root, "dashboard.json")
	if err := os.WriteFile(path, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}

	loaded, err := store.LoadDashboardSettings(ctx)
	if err != nil {
		t.Fatalf("load legacy settings: %v", err)
	}
	if !loaded.Alerts.Enabled || loaded.Alerts.LowThreshold != 20 || !loaded.Alerts.NotifyReset || !loaded.Alerts.NotifyAuth {
		t.Fatalf("expected upgraded alerts defaults enabled, got %+v", loaded.Alerts)
	}
}
