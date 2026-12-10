package history

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"gravityquota/internal/agy"
)

type ManagerOptions struct {
	Open   func(context.Context) (*Store, error)
	Exists func() bool
	// Current holds the existing profile lock through commit, updating the display
	// name after a rename and refusing a deleted/reauthenticated generation.
	Current         func(context.Context, Observation, func(Observation) error) error
	ProviderVersion string
}
type queued struct {
	observation  Observation
	fence        uint64
	profileFence uint64
}
type Health struct {
	State       string `json:"state"`
	Submitted   uint64 `json:"submitted"`
	Written     uint64 `json:"written"`
	Missed      uint64 `json:"missed"`
	NotInserted uint64 `json:"not_inserted"`
	Pending     int    `json:"pending"`
	Message     string `json:"message,omitempty"`
}
type Manager struct {
	options                                 ManagerOptions
	config                                  Config
	mu                                      sync.RWMutex
	input                                   chan queued
	done                                    chan struct{}
	started, closed                         bool
	enabled                                 atomic.Bool
	fence                                   atomic.Uint64
	profileFences                           map[string]uint64
	submitted, written, missed, notInserted atomic.Uint64
	healthMu                                sync.Mutex
	message                                 string
	repoMu                                  sync.Mutex
	repo                                    *Store
	ctx                                     context.Context
	cancel                                  context.CancelFunc
	lastMaintenance                         time.Time
}

func NewManager(config Config, options ManagerOptions) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	m := &Manager{config: config, options: options, done: make(chan struct{}), ctx: ctx, cancel: cancel, profileFences: map[string]uint64{}}
	m.enabled.Store(config.Enabled)
	return m
}
func (m *Manager) degraded(message string, n uint64) {
	m.missed.Add(n)
	m.healthMu.Lock()
	m.message = message
	m.healthMu.Unlock()
}
func (m *Manager) Enabled() bool { return m != nil && m.enabled.Load() }
func (m *Manager) Record(id, name, generation string, snapshot agy.Snapshot) bool {
	if !m.Enabled() {
		return false
	}
	observation, err := Normalize(id, name, generation, m.options.ProviderVersion, snapshot)
	if err != nil {
		m.degraded("invalid quota observation rejected", 1)
		return false
	}
	return m.Submit(observation)
}
func (m *Manager) Submit(o Observation) bool {
	if !m.Enabled() {
		return false
	}
	if err := o.Validate(false); err != nil {
		m.degraded("invalid quota observation rejected", 1)
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return false
	}
	if !m.started {
		m.started = true
		m.input = make(chan queued, 256)
		go m.run()
	}
	select {
	case m.input <- queued{o, m.fence.Load(), m.profileFences[o.ProfileID]}:
		m.submitted.Add(1)
		return true
	default:
		m.degraded("write queue full; observations missed", 1)
		return false
	}
}
func (m *Manager) Repository(ctx context.Context) (*Store, error) {
	m.repoMu.Lock()
	defer m.repoMu.Unlock()
	m.mu.RLock()
	closed := m.closed
	m.mu.RUnlock()
	if closed {
		return nil, errors.New("history has closed")
	}
	if m.repo != nil {
		return m.repo, nil
	}
	if m.options.Open == nil {
		return nil, errors.New("history storage is unavailable")
	}
	store, err := m.options.Open(ctx)
	if err != nil {
		return nil, err
	}
	m.repo = store
	return store, nil
}
func (m *Manager) healthStore(ctx context.Context) (*Store, error) {
	// Close permits already queued writes to drain through this private path.
	m.repoMu.Lock()
	defer m.repoMu.Unlock()
	if m.repo != nil {
		return m.repo, nil
	}
	if m.options.Open == nil {
		return nil, errors.New("history storage unavailable")
	}
	s, err := m.options.Open(ctx)
	if err == nil {
		m.repo = s
	}
	return s, err
}
func (m *Manager) Health() Health {
	if m == nil {
		return Health{State: "disabled"}
	}
	h := Health{State: "ready", Submitted: m.submitted.Load(), Written: m.written.Load(), Missed: m.missed.Load(), NotInserted: m.notInserted.Load()}
	m.mu.RLock()
	if m.input != nil {
		h.Pending = len(m.input)
	}
	m.mu.RUnlock()
	m.healthMu.Lock()
	h.Message = m.message
	m.healthMu.Unlock()
	if !m.enabled.Load() {
		h.State = "disabled"
	} else if h.Missed > 0 {
		h.State = "degraded"
	} else if h.Pending > 0 {
		h.State = "pending"
	}
	return h
}
func (m *Manager) run() {
	defer close(m.done)
	defer func() {
		m.repoMu.Lock()
		if m.repo != nil {
			_ = m.repo.Close()
		}
		m.repoMu.Unlock()
	}()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	batch := make([]queued, 0, 32)
	flush := func() {
		for _, q := range batch {
			m.write(q)
		}
		batch = batch[:0]
	}
	for {
		select {
		case q, ok := <-m.input:
			if !ok {
				flush()
				return
			}
			batch = append(batch, q)
			if len(batch) == cap(batch) {
				flush()
			}
		case <-ticker.C:
			flush()
		case <-m.ctx.Done():
			m.degraded("shutdown deadline reached; observations missed", uint64(len(batch)+len(m.input)))
			return
		}
	}
}
func temporary(err error) bool {
	var code interface{ Code() int }
	return errors.As(err, &code) && (code.Code()&255 == 5 || code.Code()&255 == 6)
}
func (m *Manager) currentFence(q queued) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return q.fence == m.fence.Load() && q.profileFence == m.profileFences[q.observation.ProfileID]
}
func (m *Manager) invalidate(id string) {
	if id == "" {
		m.fence.Add(1)
		return
	}
	m.mu.Lock()
	m.profileFences[id]++
	m.mu.Unlock()
}
func (m *Manager) write(q queued) {
	if !m.currentFence(q) {
		m.notInserted.Add(1)
		return
	}
	if m.ctx.Err() != nil {
		m.degraded("history shutdown interrupted a write", 1)
		return
	}
	for attempt := 0; attempt < 3; attempt++ {
		ctx, cancel := context.WithTimeout(m.ctx, 3*time.Second)
		repo, err := m.healthStore(ctx)
		if err == nil {
			current := func(ctx context.Context, o Observation, persist func(Observation) error) error {
				if !m.currentFence(q) {
					return ErrObsolete
				}
				if m.options.Current != nil {
					return m.options.Current(ctx, o, persist)
				}
				return persist(o)
			}
			var n int
			n, err = repo.insertBatch(ctx, []Observation{q.observation}, current)
			if err == nil {
				m.written.Add(uint64(n))
				if n == 0 {
					m.notInserted.Add(1)
				}
			}
		}
		cancel()
		if err == nil {
			m.maintenance(repo)
			return
		}
		if errors.Is(err, ErrCleared) {
			m.invalidate("")
			m.notInserted.Add(1)
			return
		}
		if errors.Is(err, ErrDisabled) {
			m.invalidate("")
			m.enabled.Store(false)
			m.notInserted.Add(1)
			return
		}
		if errors.Is(err, ErrObsolete) {
			m.degraded("profile/session changed before history commit", 1)
			return
		}
		if !temporary(err) || attempt == 2 {
			m.degraded("database unavailable; observation missed", 1)
			return
		}
		timer := time.NewTimer(time.Duration(attempt+1) * 50 * time.Millisecond)
		select {
		case <-timer.C:
		case <-m.ctx.Done():
			timer.Stop()
			m.degraded("history shutdown interrupted a retry", 1)
			return
		}
	}
}
func (m *Manager) maintenance(repo *Store) {
	now := time.Now().UTC()
	if !m.lastMaintenance.IsZero() && now.Sub(m.lastMaintenance) < 24*time.Hour {
		return
	}
	m.lastMaintenance = now
	if m.config.RetentionDays == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(m.ctx, 2*time.Second)
	defer cancel()
	// Large offline/clock jumps require explicit cleanup rather than silently
	// deleting on an uncertain clock. This marker is shared across app sessions.
	var previous int64
	err := repo.db.QueryRowContext(ctx, "SELECT value FROM metadata WHERE key='cleanup_clock'").Scan(&previous)
	if err == nil && (now.Sub(time.Unix(0, previous)) > 7*24*time.Hour || now.Before(time.Unix(0, previous))) {
		m.healthMu.Lock()
		m.message = "retention cleanup paused after a clock/offline gap; run maintenance"
		m.healthMu.Unlock()
		return
	}
	if _, err := repo.Cleanup(ctx, m.config.RetentionDays, now); err != nil {
		m.healthMu.Lock()
		m.message = "retention cleanup incomplete; run maintenance"
		m.healthMu.Unlock()
		return
	}
}
func (m *Manager) Clear(ctx context.Context, id string) error {
	m.invalidate(id)
	repo, err := m.Repository(ctx)
	if err != nil {
		return err
	}
	return repo.Clear(ctx, id, time.Now().UTC())
}
func (m *Manager) Lifecycle(ctx context.Context, id, name string, deleted, retain bool) error {
	if m == nil {
		return nil
	}
	if deleted {
		m.invalidate(id)
	}
	if m.options.Exists != nil && !m.options.Exists() {
		return nil
	}
	repo, err := m.Repository(ctx)
	if err != nil {
		return err
	}
	return repo.Lifecycle(ctx, id, name, deleted, retain)
}
func (m *Manager) Close(ctx context.Context) error {
	if m == nil {
		return nil
	}
	m.enabled.Store(false)
	m.mu.Lock()
	if !m.closed {
		m.closed = true
		if m.started {
			close(m.input)
		} else {
			go func() {
				defer close(m.done)
				m.repoMu.Lock()
				defer m.repoMu.Unlock()
				if m.repo != nil {
					_ = m.repo.Close()
				}
			}()
		}
	}
	m.mu.Unlock()
	select {
	case <-m.done:
		m.cancel()
		return nil
	case <-ctx.Done():
		m.cancel()
		return ctx.Err()
	}
}
