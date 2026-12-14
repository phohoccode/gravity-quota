//go:build windows

package tray

import (
	"strings"
	"testing"
	"time"

	"gravityquota/internal/agy"
	"gravityquota/internal/alerts"
	"gravityquota/internal/profiles"
)

func TestComputeStatusAllAndFocused(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	cfg := alerts.DefaultConfig()

	lvl, tip := ComputeStatus(nil, cfg, "", now)
	if lvl != StatusUnknown || !strings.Contains(tip, "No accounts") {
		t.Fatalf("empty status: %v %q", lvl, tip)
	}

	full := 1.0
	high := 0.85
	low := 0.15
	zero := 0.0
	mk := func(name string, f *float64, login bool) profiles.Result {
		r := profiles.Result{Name: name, NeedsLogin: login}
		if f != nil {
			r.Snapshot = &agy.Snapshot{Groups: []agy.Group{
				{Name: "Gemini Models", Buckets: []agy.Bucket{{Name: "5h", Fraction: &full}}},
				{Name: "Claude and GPT models", Buckets: []agy.Bucket{{Name: "5h", Fraction: f}}},
			}}
		}
		return r
	}

	rows := []profiles.Result{
		mk("huynhan", &zero, false),
		mk("phohoccode", &high, false),
		mk("side", &low, false),
	}

	// All-accounts mode picks worst across all accounts (Critical because huynhan is 0%).
	lvl, tip = ComputeStatus(rows, cfg, "", now)
	if lvl != StatusCritical || !strings.Contains(tip, "3 accts") || !strings.Contains(tip, "huynhan 0%") {
		t.Fatalf("all-accounts status: %v %q", lvl, tip)
	}

	// Focused on phohoccode: Healthy (Green) with 2-line per-group tooltip even though huynhan is 0%!
	lvl, tip = ComputeStatus(rows, cfg, "phohoccode", now)
	if lvl != StatusHealthy {
		t.Fatalf("expected focused phohoccode to be Healthy, got %v (%q)", lvl, tip)
	}
	lines := strings.Split(tip, "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "phohoccode") || !strings.Contains(lines[1], "Gemini: 100%") || !strings.Contains(lines[1], "Claude/GPT: 85%") {
		t.Fatalf("unexpected focused 2-line tooltip:\n%s", tip)
	}

	// Focused on side (15%): Warning (Yellow).
	lvl, tip = ComputeStatus(rows, cfg, "side", now)
	if lvl != StatusWarning || !strings.Contains(tip, "Claude/GPT: 15%") {
		t.Fatalf("expected focused side Warning, got %v (%q)", lvl, tip)
	}

	// Focused on missing/deleted account falls back cleanly to All-accounts mode.
	lvl, tip = ComputeStatus(rows, cfg, "deleted-account", now)
	if lvl != StatusCritical || !strings.Contains(tip, "3 accts") {
		t.Fatalf("expected fallback to all accounts, got %v (%q)", lvl, tip)
	}

	// Verify tooltip stays within Win32 NOTIFYICONDATAW szTip limit (<= 127 chars).
	many := make([]profiles.Result, 0, 20)
	for i := 0; i < 20; i++ {
		many = append(many, mk("very-long-profile-name-example", nil, true))
	}
	_, longTip := ComputeStatus(many, cfg, "", now)
	if len([]rune(longTip)) > 127 {
		t.Fatalf("tooltip exceeded 127 runes: %d (%q)", len([]rune(longTip)), longTip)
	}
}

func TestCreateAndDestroyStatusIcons(t *testing.T) {
	for _, level := range []StatusLevel{StatusUnknown, StatusHealthy, StatusWarning, StatusCritical} {
		hIcon, err := CreateStatusIcon(level)
		if err != nil || hIcon == 0 {
			t.Fatalf("CreateStatusIcon(%v) failed: handle=%v err=%v", level, hIcon, err)
		}
		DestroyIcon(hIcon)
	}
}
