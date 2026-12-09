package dashboard

import (
	"context"
	"fmt"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"gravityquota/internal/agy"
	"gravityquota/internal/profiles"
)

type schedulerClock struct{ now time.Time }

func (c *schedulerClock) advance(d time.Duration) { c.now = c.now.Add(d) }

type schedulerProvider struct {
	calls      int
	perProfile map[string]int
}

func (p *schedulerProvider) usage(ctx context.Context, id string, now time.Time) profiles.Result {
	if ctx.Err() != nil {
		return profiles.Result{ID: id, Error: ctx.Err().Error()}
	}
	p.calls++
	p.perProfile[id]++
	return profiles.Result{ID: id, Name: id, Status: profiles.Live, Snapshot: &agy.Snapshot{FetchedAt: now}}
}
func schedulerFixture(n int) (*scheduler, *schedulerClock, *schedulerProvider, profiles.DashboardSettings) {
	c := &schedulerClock{time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)}
	rows := make([]profiles.Result, n)
	for i := range rows {
		id := fmt.Sprintf("id-%03d", i)
		rows[i] = profiles.Result{ID: id, Name: id, Status: profiles.Cached, Snapshot: &agy.Snapshot{FetchedAt: c.now}}
	}
	s := newScheduler()
	settings := profiles.DashboardSettings{Mode: "adaptive", Interval: time.Minute}
	s.sync(rows, c.now, settings)
	return s, c, &schedulerProvider{perProfile: map[string]int{}}, settings
}
func drainScheduler(s *scheduler, c *schedulerClock, p *schedulerProvider, settings profiles.DashboardSettings) {
	for {
		requests := s.due(c.now, "id-000", settings, 2)
		if len(requests) == 0 {
			return
		}
		for _, r := range requests {
			s.complete(refreshed{r, p.usage(context.Background(), r.ID, c.now), c.now})
		}
	}
}

func TestSchedulerFrequencyAndScales(t *testing.T) {
	modes := []struct {
		name     string
		interval time.Duration
		baseline int
	}{{"fixed", 15 * time.Second, 1440}, {"fixed", 30 * time.Second, 720}, {"fixed", time.Minute, 360}, {"adaptive", time.Minute, 270}, {"fixed", 5 * time.Minute, 72}}
	for _, n := range []int{1, 6, 20, 50, 100, 500} {
		for _, mode := range modes {
			t.Run(fmt.Sprintf("%d/%s/%s", n, mode.name, mode.interval), func(t *testing.T) {
				s, c, p, settings := schedulerFixture(n)
				settings.Mode = mode.name
				settings.Interval = mode.interval
				drainScheduler(s, c, p, settings)
				p.calls = 0
				p.perProfile = map[string]int{}
				for range 3600 {
					c.advance(time.Second)
					drainScheduler(s, c, p, settings)
				}
				for id, calls := range p.perProfile {
					if calls == 0 {
						t.Fatalf("starved %s", id)
					}
				}
				if len(p.perProfile) != n {
					t.Fatal("a profile was skipped")
				}
				if n == 6 {
					t.Logf("mock calls/hour=%d theoretical=%d (initial excluded, positive jitter and 1s tick included)", p.calls, mode.baseline)
					if p.calls > mode.baseline || p.calls < mode.baseline*90/100 {
						t.Fatalf("unexpected call frequency: %d", p.calls)
					}
				}
			})
		}
	}
}

func TestSchedulerPolicies(t *testing.T) {
	s, c, p, settings := schedulerFixture(6)
	drainScheduler(s, c, p, settings)
	for _, entry := range s.Profiles {
		entry.LastAttemptAt = c.now
		entry.Pending = -1
	}
	c.advance(29 * time.Second)
	if got := s.due(c.now, "id-000", settings, 2); len(got) != 0 {
		t.Fatal("early refresh")
	}
	c.advance(3 * time.Second)
	got := s.due(c.now, "id-000", settings, 2)
	if len(got) != 1 || got[0].ID != "id-000" {
		t.Fatalf("selected policy: %+v", got)
	}
	if duplicate := s.due(c.now, "id-000", settings, 2); len(duplicate) != 0 {
		t.Fatal("duplicate in flight")
	}
	s.manual([]string{"id-000"}, "id-000", c.now)
	if s.Profiles["id-000"].Pending >= 0 {
		t.Fatal("manual queued duplicate")
	}
	s.complete(refreshed{got[0], p.usage(context.Background(), got[0].ID, c.now), c.now})
	c.advance(92 * time.Second)
	got = s.due(c.now, "id-000", settings, 2)
	if len(got) != 2 {
		t.Fatal("background due or concurrency broken")
	}
	if s.Active != 2 {
		t.Fatal("wrong active workers")
	}
	if more := s.due(c.now, "id-000", settings, 2); len(more) != 0 {
		t.Fatal("concurrency exceeded")
	}
}

func TestSchedulerManualBackoffAuthenticationAndPriority(t *testing.T) {
	s, c, p, settings := schedulerFixture(6)
	drainScheduler(s, c, p, settings)
	settings.Mode = "manual"
	c.advance(time.Hour)
	if got := s.due(c.now, "id-000", settings, 2); len(got) != 0 {
		t.Fatal("periodic refresh in manual mode")
	}
	until := c.now.Add(time.Minute)
	s.Profiles["id-001"].Result.RetryAfter = &until
	s.Profiles["id-002"].Result.NeedsLogin = true
	ids := []string{"id-003", "id-002", "id-001", "id-000", "missing"}
	s.manual(ids, "id-000", c.now)
	got := s.due(c.now, "id-000", settings, 2)
	if len(got) != 2 || got[0].ID != "id-000" || got[1].ID != "id-003" {
		t.Fatalf("manual priorities/protection: %+v", got)
	}
	for _, r := range got {
		s.complete(refreshed{r, p.usage(context.Background(), r.ID, c.now), c.now})
	}
	s.manual(ids, "id-000", c.now)
	if got = s.due(c.now, "id-000", settings, 2); len(got) != 0 {
		t.Fatal("cooldown bypass")
	}
	c.advance(10 * time.Second)
	s.manual([]string{"id-000"}, "id-000", c.now)
	if got = s.due(c.now, "id-000", settings, 2); len(got) != 1 {
		t.Fatal("cooldown not released")
	}
}

func TestSchedulerResetFocusRenameRemovalAndGeneration(t *testing.T) {
	s, c, p, settings := schedulerFixture(2)
	drainScheduler(s, c, p, settings)
	entry := s.Profiles["id-001"]
	reset := c.now.Add(20 * time.Second)
	entry.Result.Snapshot.Groups = []agy.Group{{Buckets: []agy.Bucket{{Reset: &reset}}}}
	c.advance(20 * time.Second)
	got := s.due(c.now, "id-000", settings, 2)
	if len(got) != 1 || got[0].ID != entry.ID {
		t.Fatal("reset verification missing")
	}
	old := entry.Result
	old.Snapshot = &agy.Snapshot{FetchedAt: c.now, Groups: old.Snapshot.Groups}
	s.complete(refreshed{got[0], old, c.now})
	if got = s.due(c.now, "id-000", settings, 2); len(got) != 0 {
		t.Fatal("expired reset busy loop")
	}
	s.Unfocused = true
	c.advance(time.Minute)
	if got = s.due(c.now, "id-000", settings, 2); len(got) != 0 {
		t.Fatal("unfocused polling too fast")
	}
	s.Unfocused = false
	got = s.due(c.now, "id-000", settings, 2)
	if len(got) == 0 {
		t.Fatal("focus did not restore schedule")
	}
	request := got[0]
	entry = s.Profiles[request.ID]
	entry.Name = "renamed"
	r := p.usage(context.Background(), request.ID, c.now)
	s.complete(refreshed{request, r, c.now})
	if entry.Result.Name != "renamed" {
		t.Fatal("rename lost scheduling identity")
	}
	entry.Generation++
	if s.complete(refreshed{request, r, c.now}) {
		t.Fatal("old generation applied after re-authentication")
	}
	s.sync(nil, c.now, settings)
	if len(s.Profiles) != 0 {
		t.Fatal("removal retained queued work")
	}
}

func TestSchedulerClockChangesJitterAndStarvation(t *testing.T) {
	s, c, p, settings := schedulerFixture(6)
	drainScheduler(s, c, p, settings)
	for i := range 100 {
		d := scheduleJitter(fmt.Sprint(i), c.now, 30*time.Second)
		if d < 0 || d >= 1500*time.Millisecond {
			t.Fatal("unbounded jitter")
		}
	}
	c.advance(-time.Hour)
	if got := s.due(c.now, "id-000", settings, 2); len(got) != 0 {
		t.Fatal("backwards clock caused burst")
	}
	c.advance(8 * time.Hour)
	got := s.due(c.now, "id-000", settings, 2)
	if len(got) != 2 {
		t.Fatal("resume missing or unbounded")
	}
	for _, r := range got {
		s.complete(refreshed{r, p.usage(context.Background(), r.ID, c.now), c.now})
	}
	for _, entry := range s.Profiles {
		entry.Pending = 4
		entry.QueuedAt = c.now.Add(-6 * time.Minute)
	}
	selected := s.Profiles["id-000"]
	selected.Pending = 0
	selected.QueuedAt = c.now
	got = s.due(c.now, "id-000", settings, 1)
	if len(got) != 1 || got[0].ID == "id-000" {
		t.Fatal("background starvation")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	before := p.calls
	p.usage(ctx, "id-000", c.now)
	if p.calls != before {
		t.Fatal("shutdown called provider")
	}
}

func TestRefreshControlsIgnoreSearchAndRender(t *testing.T) {
	m := testManager()
	m.syncSchedule()
	m.search.SetValue("profile-1")
	m.preferences.Mode = "manual"
	for _, p := range m.schedule.Profiles {
		p.Pending = -1
	}
	m, _ = m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	count := 0
	for _, p := range m.schedule.Profiles {
		if p.InProgress || p.Pending >= 0 {
			count++
			if p.Name != "profile-1" {
				t.Fatal("selected refresh queried another account")
			}
		}
	}
	if count != 1 {
		t.Fatal("selected refresh missing")
	}
	m, _ = m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'R'}})
	count = 0
	for _, p := range m.schedule.Profiles {
		if p.InProgress || p.Pending >= 0 {
			count++
		}
	}
	if count != len(m.rows)-1 {
		t.Fatalf("all refresh filtered or authentication bypassed: %d", count)
	}
	active := m.schedule.Active
	for range 10 {
		_ = m.View()
		m, _ = m.update(tea.WindowSizeMsg{Width: 120, Height: 40})
	}
	if m.schedule.Active != active {
		t.Fatal("render dispatched provider")
	}
}

func TestSchedulerModesSelectionAndSettingsChanges(t *testing.T) {
	_, c, p, settings := schedulerFixture(6)
	settings.Mode = "manual"
	settings.SkipInitial = true
	s := newScheduler()
	rows := []profiles.Result{{ID: "id-000", Name: "first"}, {ID: "id-001", Name: "second"}}
	s.sync(rows, c.now, settings)
	c.advance(time.Hour)
	if got := s.due(c.now, "id-000", settings, 2); len(got) != 0 {
		t.Fatal("manual only with initial disabled queried provider")
	}
	settings.Mode = "fixed"
	settings.Interval = 15 * time.Second
	drainScheduler(s, c, p, settings)
	c.advance(14 * time.Second)
	if got := s.due(c.now, "id-001", settings, 2); len(got) != 0 {
		t.Fatal("fixed mode polled early after selection")
	}
	c.advance(2 * time.Second)
	if got := s.due(c.now, "id-001", settings, 2); len(got) != 2 {
		t.Fatal("fixed interval did not apply to all accounts")
	}
	m := testManager()
	m.syncSchedule()
	for _, entry := range m.schedule.Profiles {
		entry.Pending = -1
		entry.LastAttemptAt = m.now
	}
	m.draft = m.preferences
	m.draft.Mode = "manual"
	m, _ = m.update(preferencesSaved{})
	_ = m.dispatch()
	if m.schedule.Active != 0 {
		t.Fatal("settings change retained periodic work")
	}
}

func BenchmarkSchedulerTick(b *testing.B) {
	for _, n := range []int{1, 6, 20, 50, 100, 500} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			s, c, p, settings := schedulerFixture(n)
			drainScheduler(s, c, p, settings)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				_ = s.due(c.now, "id-000", settings, 2)
			}
		})
	}
}

func BenchmarkScheduledDashboardView(b *testing.B) {
	for _, n := range []int{1, 6, 20, 50, 100, 500} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			m := testManager()
			m.rows = testRows(m.now, n)
			m.width, m.height = 120, 40
			m.syncSchedule()
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				_ = m.View()
			}
		})
	}
}
