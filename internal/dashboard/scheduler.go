package dashboard

import (
	"context"
	"hash/fnv"
	"sort"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"gravityquota/internal/profiles"
)

const manualCooldown = 10 * time.Second
const staleThreshold = 5 * time.Minute

func refreshModeLabel(mode string) string {
	switch mode {
	case "adaptive":
		return "Adaptive"
	case "manual":
		return "Manual Only"
	default:
		return "Fixed Interval"
	}
}

// All scheduling state belongs to the Bubble Tea event loop. Workers receive
// immutable requests and return messages; there are no per-profile timers.
type profileSchedule struct {
	ID, Name                                                  string
	LastAttemptAt, NextRefreshAt, LastManualAt, ResetVerified time.Time
	Interval                                                  time.Duration
	InProgress                                                bool
	Initial                                                   bool
	Pending                                                   int
	QueuedAt                                                  time.Time
	Generation                                                uint64
	Cancel                                                    context.CancelFunc
	Result                                                    profiles.Result // Snapshot.FetchedAt, Failures, RetryAfter and NeedsLogin are authoritative.
}

type scheduler struct {
	Profiles  map[string]*profileSchedule
	Active    int
	Unfocused bool
	LastNow   time.Time
}

type refreshRequest struct {
	ID, Name   string
	Generation uint64
	At         time.Time
	Force      bool
}
type refreshed struct {
	Request refreshRequest
	Result  profiles.Result
	At      time.Time
}

func newScheduler() *scheduler { return &scheduler{Profiles: make(map[string]*profileSchedule)} }

func (m manager) rowStatus(t theme, r profiles.Result) (string, lipgloss.Style) {
	if !r.NeedsLogin && m.schedule != nil {
		if p := m.schedule.Profiles[resultID(r)]; p != nil && p.InProgress {
			return "Refreshing", t.info
		}
	}
	if r.Snapshot != nil && r.Error == "" {
		age := m.now.Sub(r.Snapshot.FetchedAt)
		ttl := m.svc.TTL
		if ttl <= 0 {
			ttl = 15 * time.Second
		}
		if age >= staleThreshold {
			r.Status = profiles.Stale
		} else if age >= ttl {
			r.Status = profiles.Cached
		}
	}
	return statusLabel(t, r)
}

func resultID(r profiles.Result) string {
	if r.ID != "" {
		return r.ID
	}
	return r.Name
}

func (s *scheduler) sync(rows []profiles.Result, now time.Time, settings profiles.DashboardSettings) {
	present := make(map[string]bool, len(rows))
	for _, r := range rows {
		id := resultID(r)
		present[id] = true
		p := s.Profiles[id]
		if p == nil {
			p = &profileSchedule{ID: id, Name: r.Name, Result: r, Pending: -1, Initial: true}
			s.Profiles[id] = p
			p.NextRefreshAt = now
			if settings.SkipInitial {
				p.Initial = false
				p.LastAttemptAt = now
				p.NextRefreshAt = now.Add(settings.Interval)
			} else {
				p.Pending = 4
				p.QueuedAt = now
			}
		}
		p.Name = r.Name
		p.Result = r
	}
	for id, p := range s.Profiles {
		if !present[id] {
			if p.Cancel != nil {
				p.Cancel()
			}
			delete(s.Profiles, id)
		}
	}
}

func (p *profileSchedule) lastSuccess() time.Time {
	if p.Result.Snapshot != nil {
		return p.Result.Snapshot.FetchedAt
	}
	return time.Time{}
}
func (p *profileSchedule) reset() time.Time {
	var reset time.Time
	if p.Result.Snapshot != nil {
		for _, g := range p.Result.Snapshot.Groups {
			for _, b := range g.Buckets {
				if b.Reset != nil && b.Reset.After(p.ResetVerified) && b.Reset.After(p.lastSuccess()) && (reset.IsZero() || b.Reset.Before(reset)) {
					reset = *b.Reset
				}
			}
		}
	}
	return reset
}

// Positive jitter is bounded to 5%; it never makes polling faster than policy.
func scheduleJitter(id string, at time.Time, interval time.Duration) time.Duration {
	h := fnv.New64a()
	_, _ = h.Write([]byte(id + at.UTC().Format(time.RFC3339Nano)))
	bound := interval / 20
	if bound <= 0 {
		return 0
	}
	return time.Duration(h.Sum64() % uint64(bound))
}

func (s *scheduler) interval(p *profileSchedule, selected string, settings profiles.DashboardSettings, now time.Time) time.Duration {
	if settings.Mode == "fixed" || settings.Mode == "" {
		return settings.Interval
	}
	if s.Unfocused {
		return 5 * time.Minute
	}
	reset := p.reset()
	if p.ID == selected || (!reset.IsZero() && reset.Sub(now) <= 2*time.Minute) {
		return 30 * time.Second
	}
	return 2 * time.Minute
}

func (s *scheduler) manual(ids []string, selected string, now time.Time) {
	for _, id := range ids {
		p := s.Profiles[id]
		if p == nil || p.InProgress || p.Result.NeedsLogin || (!p.LastManualAt.IsZero() && now.Sub(p.LastManualAt) < manualCooldown) || (p.Result.RetryAfter != nil && now.Before(*p.Result.RetryAfter)) {
			continue
		}
		p.LastManualAt = now
		p.Initial = false
		priority := 3
		if id == selected {
			priority = 0
		}
		if p.Pending < 0 || priority < p.Pending {
			p.Pending = priority
			p.QueuedAt = now
		}
	}
}

func (s *scheduler) due(now time.Time, selected string, settings profiles.DashboardSettings, slots int) []refreshRequest {
	// A backwards wall-clock change rebases scheduling deadlines, never cache timestamps/backoff.
	if !s.LastNow.IsZero() && now.Before(s.LastNow) {
		for _, p := range s.Profiles {
			p.NextRefreshAt = now.Add(p.Interval)
		}
	}
	s.LastNow = now
	var queue []*profileSchedule
	for _, p := range s.Profiles {
		interval := s.interval(p, selected, settings, now)
		p.Interval = interval
		if p.Result.RetryAfter != nil && now.Before(*p.Result.RetryAfter) {
			p.NextRefreshAt = *p.Result.RetryAfter
		}
		if p.InProgress || p.Result.NeedsLogin || (p.Result.RetryAfter != nil && now.Before(*p.Result.RetryAfter)) {
			continue
		}
		deadline := p.NextRefreshAt
		if !p.LastAttemptAt.IsZero() && !now.Before(p.LastAttemptAt) {
			deadline = p.LastAttemptAt.Add(interval + scheduleJitter(p.ID, p.LastAttemptAt, interval))
		}
		if p.Result.RetryAfter != nil && p.Result.Error != "" {
			deadline = *p.Result.RetryAfter
		}
		reset := p.reset()
		if settings.Mode == "adaptive" && !s.Unfocused && !reset.IsZero() && reset.Before(deadline) {
			deadline = reset
		}
		p.NextRefreshAt = deadline
		if settings.Mode != "manual" && !now.Before(deadline) && p.Pending < 0 {
			p.Pending = 4
			if p.ID == selected {
				p.Pending = 2
			}
			if !reset.IsZero() && !now.Before(reset) {
				p.Pending = 1
			}
			p.QueuedAt = deadline
		}
		if p.Pending == 2 && p.ID != selected {
			p.Pending = 4
		}
		if settings.Mode != "manual" && !now.Before(deadline) && p.Pending >= 0 {
			priority := 4
			if p.ID == selected {
				priority = 2
			}
			if !reset.IsZero() && !now.Before(reset) {
				priority = 1
			}
			p.Pending = min(p.Pending, priority)
		}
		if p.Pending >= 0 {
			queue = append(queue, p)
		}
	}
	sort.Slice(queue, func(i, j int) bool {
		a, b := queue[i], queue[j]
		// After five minutes waiting, every queued account gets a turn.
		ap, bp := a.Pending, b.Pending
		if now.Sub(a.QueuedAt) >= 5*time.Minute {
			ap = -1
		}
		if now.Sub(b.QueuedAt) >= 5*time.Minute {
			bp = -1
		}
		if ap != bp {
			return ap < bp
		}
		if !a.QueuedAt.Equal(b.QueuedAt) {
			return a.QueuedAt.Before(b.QueuedAt)
		}
		return a.ID < b.ID
	})
	var requests []refreshRequest
	for _, p := range queue {
		if s.Active >= slots {
			break
		}
		p.InProgress = true
		p.Pending = -1
		p.LastAttemptAt = now
		s.Active++
		requests = append(requests, refreshRequest{p.ID, p.Name, p.Generation, now, !p.Initial})
		p.Initial = false
	}
	return requests
}

func (s *scheduler) complete(msg refreshed) bool {
	s.Active = max(0, s.Active-1)
	p := s.Profiles[msg.Request.ID]
	if p == nil || p.Generation != msg.Request.Generation {
		return false
	}
	p.InProgress = false
	if p.Cancel != nil {
		p.Cancel()
		p.Cancel = nil
	}
	if msg.Result.ID != "" && msg.Result.ID != p.ID {
		return false
	}
	reset := p.reset()
	if !reset.IsZero() && !msg.Request.At.Before(reset) {
		p.ResetVerified = reset
	}
	p.Result = msg.Result
	p.Result.Name = p.Name
	p.NextRefreshAt = msg.At.Add(p.Interval + scheduleJitter(p.ID, msg.At, p.Interval))
	return true
}

func (m *manager) syncSchedule() {
	if m.schedule == nil {
		m.schedule = newScheduler()
	}
	m.schedule.sync(m.rows, m.now, m.preferences)
}

func (m *manager) dispatch() tea.Cmd {
	m.syncSchedule()
	if !m.ready() || m.busy != "" || m.auth.cancel != nil {
		return nil
	}
	selected := ""
	if r, ok := m.account(); ok {
		selected = resultID(r)
	}
	slots := m.svc.Workers
	if slots <= 0 {
		slots = 2
	}
	requests := m.schedule.due(m.now, selected, m.preferences, slots)
	cmds := make([]tea.Cmd, 0, len(requests))
	for _, request := range requests {
		ctx := m.ctx
		if ctx == nil {
			ctx = context.Background()
		}
		ctx, cancel := context.WithCancel(ctx)
		m.schedule.Profiles[request.ID].Cancel = cancel
		svc, jobs := m.svc, m.jobs
		cmds = append(cmds, func() tea.Msg {
			if jobs != nil {
				jobs.RLock()
				defer jobs.RUnlock()
			}
			if ctx.Err() != nil {
				return refreshed{Request: request, At: time.Now()}
			}
			r := svc.QueryProfile(ctx, request.Name, request.ID, request.Force)
			return refreshed{request, r, time.Now()}
		})
	}
	return tea.Batch(cmds...)
}

func (m manager) manualRefresh(all bool) (manager, tea.Cmd) {
	m.syncSchedule()
	r, ok := m.account()
	selected := ""
	if ok {
		selected = resultID(r)
	}
	ids := []string{}
	if all {
		for _, r := range m.rows {
			ids = append(ids, resultID(r))
		}
	} else if ok {
		ids = append(ids, selected)
	}
	m.schedule.manual(ids, selected, m.now)
	return m, m.dispatch()
}
