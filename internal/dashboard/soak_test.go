package dashboard

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"gravityquota/internal/agy"
	"gravityquota/internal/profiles"
)

// TestMockLongRunningSoak is an opt-in Windows soak harness. It uses only a
// temporary profile store and a local mock provider; it never contacts agy.
func TestMockLongRunningSoak(t *testing.T) {
	durationText := os.Getenv("GQ_AUDIT_SOAK_DURATION")
	if durationText == "" {
		t.Skip("set GQ_AUDIT_SOAK_DURATION to run the local mock soak")
	}
	duration, err := time.ParseDuration(durationText)
	if err != nil || duration < 15*time.Minute {
		t.Fatalf("GQ_AUDIT_SOAK_DURATION must be at least 15m: %q", durationText)
	}
	outageStart := parseSoakDuration(t, "GQ_AUDIT_SOAK_OUTAGE_START", time.Hour)
	outageEnd := parseSoakDuration(t, "GQ_AUDIT_SOAK_OUTAGE_END", 2*time.Hour)

	telemetry, err := openSoakTelemetry(os.Getenv("GQ_AUDIT_SOAK_TELEMETRY"))
	if err != nil {
		t.Fatal("open soak telemetry")
	}
	if telemetry != nil {
		defer telemetry.Close()
	}
	if pidPath := os.Getenv("GQ_AUDIT_SOAK_PID_FILE"); pidPath != "" {
		if err := os.WriteFile(pidPath, []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
			t.Fatal("write soak process id")
		}
	}

	store, err := profiles.Open(filepath.Join(t.TempDir(), "managed"))
	if err != nil {
		t.Fatal(err)
	}
	client := &soakClient{}
	svc := profiles.Service{Store: store, Client: client, Timeout: 10 * time.Second, TTL: time.Minute, Workers: 1}
	ctx := context.Background()
	preferences, err := store.LoadDashboardSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	svc.History = store.HistoryManager(preferences.History, "mock-soak")
	t.Cleanup(func() { _ = svc.CloseHistory() })
	if err := svc.Add(ctx, "soak-profile"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Login(ctx, "soak-profile"); err != nil {
		t.Fatal(err)
	}
	rows, err := svc.Query(ctx, []string{"soak-profile"}, true)
	if err != nil || len(rows) != 1 || rows[0].Status != profiles.Live || rows[0].Snapshot == nil {
		t.Fatalf("mock profile did not reach live state: %v", err)
	}

	m := newManager(ManagementOptions{})
	m.renderer = lipgloss.NewRenderer(ioDiscard{})
	m.renderer.SetColorProfile(termenv.TrueColor)
	m.plainTerminal = false
	m.providerVersion = "mock"
	m.svc, m.names, m.rows = svc, []string{"soak-profile"}, rows
	m.selectName("soak-profile")
	m, _ = m.update(windowSizeForSoak())

	start := time.Now()
	deadline := start.Add(duration)
	refreshEvery := 5 * time.Minute
	viewEvery := 10 * time.Second
	metricsEvery := time.Minute
	nextRefresh, nextView, nextMetric := start.Add(refreshEvery), start, start
	milestones := []time.Duration{15 * time.Minute, time.Hour, 6 * time.Hour, 24 * time.Hour}
	passed := make(map[time.Duration]bool, len(milestones))
	frames, refreshes := 0, 0
	var maxView time.Duration

	for time.Now().Before(deadline) {
		now := time.Now()
		elapsed := now.Sub(start)
		if elapsed >= outageStart && elapsed < outageEnd {
			client.setOffline(true)
		} else {
			client.setOffline(false)
		}

		if !now.Before(nextRefresh) {
			rows, err = svc.Query(ctx, []string{"soak-profile"}, true)
			if err != nil || len(rows) != 1 {
				t.Fatalf("mock refresh at %s failed: %v", elapsed.Round(time.Second), err)
			}
			if elapsed >= outageStart && elapsed < outageEnd {
				if rows[0].Status != profiles.Stale || rows[0].Snapshot == nil {
					t.Fatalf("offline mock lost the verified cache at %s: %s", elapsed.Round(time.Second), rows[0].Status)
				}
			} else if rows[0].Status != profiles.Live || rows[0].Snapshot == nil {
				t.Fatalf("online mock did not return live quota at %s: %s", elapsed.Round(time.Second), rows[0].Status)
			}
			m.rows = rows
			refreshes++
			nextRefresh = now.Add(refreshEvery)
			writeSoakEvent(t, telemetry, soakEvent{Kind: "refresh", At: now.UTC(), ElapsedSeconds: elapsed.Seconds(), Status: rows[0].Status})
		}

		if !now.Before(nextView) {
			m.now = now
			frameStarted := time.Now()
			view := m.View()
			viewDuration := time.Since(frameStarted)
			// Exercise the actual local History query and all four chart renderers.
			// The provider is a mock; these are not live Google observations.
			am, load := m.openAnalytics()
			if load != nil {
				am, _ = am.update(load())
			}
			if am.analytics.issue != "" {
				t.Fatalf("mock History query: %s", am.analytics.issue)
			}
			for mode := range historyModes {
				am.analytics.mode = mode
				_ = am.View()
			}
			if strings.Contains(view, "private diagnostic") || !strings.Contains(view, "soak-profile") {
				t.Fatal("mock dashboard render is missing the selected profile or exposed a diagnostic")
			}
			maxView = max(maxView, viewDuration)
			frames++
			nextView = now.Add(viewEvery)
		}

		if !now.Before(nextMetric) {
			var mem runtime.MemStats
			runtime.ReadMemStats(&mem)
			cacheBytes, err := directoryBytes(store.Root)
			if err != nil {
				t.Fatal("measure temporary profile and cache files")
			}
			writeSoakEvent(t, telemetry, soakEvent{
				Kind: "sample", At: now.UTC(), ElapsedSeconds: elapsed.Seconds(), Status: rows[0].Status,
				HeapAllocBytes: mem.HeapAlloc, HeapSysBytes: mem.HeapSys, Goroutines: runtime.NumGoroutine(),
				GCCount: mem.NumGC, ProviderCalls: client.calls.Load(), Frames: frames, Refreshes: refreshes,
				MaxViewNanoseconds: int64(maxView), CacheBytes: cacheBytes,
			})
			nextMetric = now.Add(metricsEvery)
		}

		for _, milestone := range milestones {
			if !passed[milestone] && elapsed >= milestone {
				passed[milestone] = true
				writeSoakEvent(t, telemetry, soakEvent{Kind: "milestone", At: now.UTC(), ElapsedSeconds: elapsed.Seconds(), Status: rows[0].Status})
				t.Logf("mock soak reached %s; status=%s, refreshes=%d, frames=%d", milestone, rows[0].Status, refreshes, frames)
			}
		}

		wait := time.Until(deadline)
		wait = min(wait, time.Until(nextRefresh), time.Until(nextView), time.Until(nextMetric))
		if wait > 0 {
			time.Sleep(wait)
		}
	}

	elapsed := time.Since(start)
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	cacheBytes, err := directoryBytes(store.Root)
	if err != nil {
		t.Fatal("measure final temporary profile and cache files")
	}
	writeSoakEvent(t, telemetry, soakEvent{
		Kind: "complete", At: time.Now().UTC(), ElapsedSeconds: elapsed.Seconds(), Status: rows[0].Status,
		HeapAllocBytes: mem.HeapAlloc, HeapSysBytes: mem.HeapSys, Goroutines: runtime.NumGoroutine(),
		GCCount: mem.NumGC, ProviderCalls: client.calls.Load(), Frames: frames, Refreshes: refreshes,
		MaxViewNanoseconds: int64(maxView), CacheBytes: cacheBytes,
	})
	for _, milestone := range milestones {
		if elapsed >= milestone && !passed[milestone] {
			passed[milestone] = true
			t.Logf("mock soak reached %s at completion", milestone)
		}
	}
	t.Logf("mock soak complete: elapsed=%s, refreshes=%d, frames=%d, provider-calls=%d, max-view=%s",
		elapsed.Round(time.Second), refreshes, frames, client.calls.Load(), maxView)
}

func parseSoakDuration(t *testing.T, name string, fallback time.Duration) time.Duration {
	t.Helper()
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	duration, err := time.ParseDuration(value)
	if err != nil || duration < 0 {
		t.Fatalf("%s is not a valid non-negative duration: %q", name, value)
	}
	return duration
}

type soakEvent struct {
	Kind               string    `json:"kind"`
	At                 time.Time `json:"at_utc"`
	ElapsedSeconds     float64   `json:"elapsed_seconds"`
	Status             string    `json:"status,omitempty"`
	HeapAllocBytes     uint64    `json:"heap_alloc_bytes,omitempty"`
	HeapSysBytes       uint64    `json:"heap_sys_bytes,omitempty"`
	Goroutines         int       `json:"goroutines,omitempty"`
	GCCount            uint32    `json:"gc_count,omitempty"`
	ProviderCalls      int64     `json:"provider_calls,omitempty"`
	Frames             int       `json:"frames,omitempty"`
	Refreshes          int       `json:"refreshes,omitempty"`
	MaxViewNanoseconds int64     `json:"max_view_nanoseconds,omitempty"`
	CacheBytes         uint64    `json:"cache_bytes,omitempty"`
}

func directoryBytes(root string) (uint64, error) {
	var size uint64
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		size += uint64(info.Size())
		return nil
	})
	return size, err
}

func openSoakTelemetry(path string) (*os.File, error) {
	if path == "" {
		return nil, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	return os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
}

func writeSoakEvent(t *testing.T, out *os.File, event soakEvent) {
	t.Helper()
	if out == nil {
		return
	}
	data, err := json.Marshal(event)
	if err != nil {
		t.Fatal("encode soak telemetry")
	}
	if _, err := fmt.Fprintln(out, string(data)); err != nil {
		t.Fatal("write soak telemetry")
	}
}

type soakClient struct {
	mu      sync.RWMutex
	offline bool
	calls   atomic.Int64
}

func (c *soakClient) Login(_ context.Context, home string) (string, error) {
	config := filepath.Join(home, ".gemini", "antigravity-cli")
	if err := os.MkdirAll(config, 0700); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(config, "antigravity-oauth-token"), []byte("mock fixture only"), 0600); err != nil {
		return "", err
	}
	return "mock-soak-account", nil
}

func (c *soakClient) Usage(ctx context.Context, _ string) (agy.Snapshot, string, error) {
	c.calls.Add(1)
	select {
	case <-ctx.Done():
		return agy.Snapshot{}, "", ctx.Err()
	default:
	}
	c.mu.RLock()
	offline := c.offline
	c.mu.RUnlock()
	if offline {
		return agy.Snapshot{}, "", agy.ErrNetwork
	}
	fraction := 0.75
	reset := time.Now().Add(5 * time.Hour)
	return agy.Snapshot{FetchedAt: time.Now().UTC(), Groups: []agy.Group{{
		Name: "Mock group", Buckets: []agy.Bucket{{Name: "Five Hour Limit", Window: "5h", Fraction: &fraction, Reset: &reset}},
	}}}, "mock-soak-account", nil
}

func (c *soakClient) setOffline(offline bool) {
	c.mu.Lock()
	c.offline = offline
	c.mu.Unlock()
}

func windowSizeForSoak() tea.WindowSizeMsg {
	return tea.WindowSizeMsg{Width: 120, Height: 40}
}

// ioDiscard gives Lip Gloss a deterministic renderer without touching a real terminal.
type ioDiscard struct{}

func (ioDiscard) Write(p []byte) (int, error) { return len(p), nil }
