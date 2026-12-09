package dashboard

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"gravityquota/internal/agy"
	"gravityquota/internal/profiles"
)

func TestWatchCountdownAndRefreshCadence(t *testing.T) {
	now := time.Date(2026, 12, 9, 7, 0, 0, 0, time.UTC)
	rows := testRows(now, 2)
	var requests []bool
	m := model{ctx: context.Background(), interval: time.Minute, loading: true, now: now, query: func(force bool) ([]profiles.Result, error) {
		requests = append(requests, force)
		return rows, nil
	}}
	initial := m.Init()().(tea.BatchMsg)
	m = updateModel(m, initial[0]())
	firstDue := m.nextRefresh
	m = updateModel(m, tick(now.Add(time.Second)))
	if len(requests) != 1 || requests[0] || m.loading || !strings.Contains(m.View(), "29s") {
		t.Fatalf("countdown tick triggered a fetch or failed to update: %+v\n%s", requests, m.View())
	}
	m = updateModel(m, tick(firstDue.Add(-time.Nanosecond)))
	if m.loading {
		t.Fatal("periodic query started before its interval")
	}
	m, auto := update(m, tick(firstDue))
	if !m.loading || auto == nil {
		t.Fatal("periodic query was not scheduled")
	}
	m, cmd := update(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	if cmd != nil {
		t.Fatal("manual key started a second query while one was in flight")
	}
	m = updateModel(m, auto().(tea.BatchMsg)[1]())
	m, cmd = update(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	if cmd == nil || !m.loading {
		t.Fatal("manual key did not schedule a refresh")
	}
	m = updateModel(m, cmd())
	_, cmd = update(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	if cmd != nil || len(requests) != 3 || requests[1] || !requests[2] {
		t.Fatalf("unexpected automatic/manual request sequence: %v", requests)
	}
}

func TestCompactViewShowsStatusesAndReset(t *testing.T) {
	now := time.Now()
	rows := testRows(now, 4)
	rows[1].Status = profiles.Cached
	rows[2].Status, rows[2].Error = profiles.Stale, "offline"
	rows[3].Status, rows[3].Error, rows[3].Snapshot = profiles.Unavailable, "sign in", nil
	got := strings.Join(compactRows(rows, now.Add(35*time.Second), 100), "\n")
	for _, label := range []string{"[live]", "[cached]", "[stale]", "[unavailable]", "reset due", "Gemini Models", "offline", "sign in"} {
		if !strings.Contains(got, label) {
			t.Fatalf("compact view missing %q\n%s", label, got)
		}
	}
}

func BenchmarkWatchView32Profiles(b *testing.B) {
	now := time.Now()
	m := model{now: now, results: testRows(now, 32), width: 110, height: 36, interval: time.Minute}
	b.ReportAllocs()
	for b.Loop() {
		_ = m.View()
	}
}

func update(m model, event tea.Msg) (model, tea.Cmd) {
	result, cmd := m.Update(event)
	return result.(model), cmd
}

func updateModel(m model, event tea.Msg) model {
	result, _ := update(m, event)
	return result
}

func testRows(now time.Time, count int) []profiles.Result {
	reset, fraction := now.Add(30*time.Second), 0.5
	snapshot := &agy.Snapshot{FetchedAt: now, Groups: []agy.Group{
		{Name: "Gemini Models", Buckets: []agy.Bucket{{Name: "Weekly Limit", Window: "weekly", Fraction: &fraction, Reset: &reset}, {Name: "Five Hour Limit", Window: "5h", Fraction: &fraction}}},
		{Name: "Claude and GPT models", Buckets: []agy.Bucket{{Name: "Weekly Limit", Window: "weekly", Fraction: &fraction, Reset: &reset}}},
	}}
	results := make([]profiles.Result, count)
	for i := range results {
		results[i] = profiles.Result{Name: fmt.Sprintf("profile-%d", i+1), Status: profiles.Live, Snapshot: snapshot}
	}
	return results
}
