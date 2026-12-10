package history

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func closeManager(t *testing.T, m *Manager) {
	t.Helper()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := m.Close(ctx); err != nil {
			t.Errorf("close manager: %v", err)
		}
	})
}

func TestRemoteClearFencesQueueAndRecovers(t *testing.T) {
	s := testStore(t)
	other, err := Open(context.Background(), s.path, Options{AllowSynthetic: true})
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	m := NewManager(DefaultConfig(true), ManagerOptions{Open: func(context.Context) (*Store, error) { return s, nil }})
	closeManager(t, m)
	// Open before clear so this writer observes a different privacy epoch.
	if _, err := m.Repository(context.Background()); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if err := other.Clear(context.Background(), "", now); err != nil {
		t.Fatal(err)
	}
	o := fixture(now.Add(time.Second), "pending_before_epoch_seen")
	o.Source = "live"
	m.write(queued{observation: o})
	if m.Health().Written != 0 || m.Health().NotInserted != 1 {
		t.Fatal("stale writer crossed privacy epoch")
	}
	o.ID = "fresh_after_epoch_seen"
	m.write(queued{observation: o, fence: m.fence.Load()})
	stats, err := other.Stats(context.Background())
	if err != nil || stats.Observations != 1 {
		t.Fatalf("writer failed to recover: %+v %v", stats, err)
	}
}

func TestSQLiteBusyDoesNotEnterProfileLease(t *testing.T) {
	s := testStore(t)
	other, err := Open(context.Background(), s.path, Options{AllowSynthetic: true})
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	tx, err := other.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	var entered atomic.Bool
	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Millisecond)
	defer cancel()
	_, err = s.insertBatch(ctx, []Observation{fixture(time.Now().UTC(), "busy")}, func(_ context.Context, o Observation, persist func(Observation) error) error {
		entered.Store(true)
		return persist(o)
	})
	if err == nil || entered.Load() {
		t.Fatalf("busy write entered profile lease: %v", err)
	}
}

func TestReadOnlyManagerCloseHonorsDeadline(t *testing.T) {
	gate, entered := make(chan struct{}), make(chan struct{})
	m := NewManager(DefaultConfig(false), ManagerOptions{Open: func(context.Context) (*Store, error) {
		close(entered)
		<-gate
		return nil, errors.New("closed test opener")
	}})
	readDone := make(chan struct{})
	go func() { defer close(readDone); _, _ = m.Repository(context.Background()) }()
	<-entered
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if err := m.Close(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("unbounded close: %v", err)
	}
	close(gate)
	<-readDone
	closeManager(t, m)
}

func TestOrderedWalkRetentionAndUnsafeMetadata(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	now := time.Now().UTC()
	obs := []Observation{fixture(now, "later"), fixture(now.Add(-48*time.Hour), "older")}
	obs[1].Generation = "old_generation"
	if _, err := s.InsertBatch(ctx, obs); err != nil {
		t.Fatal(err)
	}
	var ids []string
	err := s.Walk(ctx, Filter{From: now.Add(-72 * time.Hour), Until: now.Add(time.Minute)}, func(p Point) error { ids = append(ids, p.ObservationID); return nil })
	if err != nil || strings.Join(ids, ",") != "older,later" {
		t.Fatalf("SQL order: %v %v", ids, err)
	}
	if _, err := s.Cleanup(ctx, 7, now.Add(6*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	var seriesCount int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM series").Scan(&seriesCount); err != nil || seriesCount != 1 {
		t.Fatalf("orphan series: %d %v", seriesCount, err)
	}
	if _, err := s.db.Exec("UPDATE profiles SET name=?; UPDATE series SET group_name=?", "\x1b]52;c;untrusted\a", "\x1b[31munsafe"); err != nil {
		t.Fatal(err)
	}
	list, err := s.Series(ctx, "")
	if err != nil || len(list) != 1 || strings.ContainsAny(list[0].ProfileName+list[0].Group, "\x1b\a") {
		t.Fatal("unsafe series metadata", err)
	}
	catalog, err := s.ProfileCatalog(ctx)
	if err != nil || strings.ContainsAny(catalog[0].Name, "\x1b\a") {
		t.Fatal("unsafe catalog", err)
	}
	stats, err := s.Stats(ctx)
	if err != nil || strings.ContainsAny(stats.Profiles[0].Name, "\x1b\a") {
		t.Fatal("unsafe stats", err)
	}
	if _, err := s.db.Exec("UPDATE series SET group_key=?", strings.Repeat("z", 64)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Series(ctx, ""); !errors.Is(err, ErrInvalidRecord) {
		t.Fatalf("invalid key accepted: %v", err)
	}
}

func TestCollectorQueueFenceAndDisabledPreference(t *testing.T) {
	s := testStore(t)
	m := NewManager(DefaultConfig(true), ManagerOptions{Open: func(context.Context) (*Store, error) { return s, nil }, Current: func(context.Context, Observation, func(Observation) error) error { return ErrDisabled }})
	closeManager(t, m)
	o := fixture(time.Now().UTC(), "disabled")
	o.Source = "live"
	m.write(queued{observation: o})
	if m.Enabled() || m.Health().Written != 0 {
		t.Fatal("remote disable ignored")
	}
	for i := range 3 {
		o.ID = fmt.Sprint("queued_", i)
		m.write(queued{observation: o})
	}
	if m.Health().Written != 0 || m.Health().NotInserted != 4 {
		t.Fatal("queued writes survived disable")
	}
}

func TestPermissionFailurePreservesDatabase(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	if _, err := s.InsertBatch(ctx, []Observation{fixture(time.Now().UTC(), "saved")}); err != nil {
		t.Fatal(err)
	}
	// Simulate the audited filesystem guard denying access after initial open.
	s.options.Guard = func() error { return fs.ErrPermission }
	if _, err := s.InsertBatch(ctx, []Observation{fixture(time.Now().UTC(), "denied")}); !errors.Is(err, fs.ErrPermission) {
		t.Fatal("permission failure reported success", err)
	}
	if err := s.Clear(ctx, "", time.Now().UTC()); !errors.Is(err, fs.ErrPermission) {
		t.Fatal("clear bypassed guard", err)
	}
	s.options.Guard = nil
	stats, err := s.Stats(ctx)
	if err != nil || stats.Observations != 1 {
		t.Fatal("permission error changed saved data", err)
	}
}

func TestRetentionClockPauseAndExplicitResume(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	now := time.Now().UTC()
	if _, err := s.InsertBatch(ctx, []Observation{fixture(now.Add(-40*24*time.Hour), "expired")}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("INSERT INTO metadata VALUES('cleanup_clock',?)", now.Add(time.Hour).UnixNano()); err != nil {
		t.Fatal(err)
	}
	m := NewManager(DefaultConfig(true), ManagerOptions{})
	closeManager(t, m)
	m.maintenance(s)
	stats, err := s.Stats(ctx)
	if err != nil || stats.Observations != 1 || !strings.Contains(m.Health().Message, "paused") {
		t.Fatal("uncertain clock caused automatic deletion", err)
	}
	if n, err := s.Cleanup(ctx, 30, now); err != nil || n != 1 {
		t.Fatal("explicit maintenance failed", err)
	}
	var clock int64
	if err := s.db.QueryRow("SELECT value FROM metadata WHERE key='cleanup_clock'").Scan(&clock); err != nil || clock != now.UnixNano() {
		t.Fatal("explicit cleanup did not reset shared clock", err)
	}
}

func TestMaintenanceReportsBusyCheckpoint(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	now := time.Now().UTC()
	if _, err := s.InsertBatch(ctx, []Observation{fixture(now, "before_reader")}); err != nil {
		t.Fatal(err)
	}
	rows, err := s.db.QueryContext(ctx, "SELECT observed_at FROM observations")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if !rows.Next() {
		t.Fatal("missing read snapshot")
	}
	if _, err := s.InsertBatch(ctx, []Observation{fixture(now.Add(time.Second), "after_reader")}); err != nil {
		t.Fatal(err)
	}
	if err := s.Maintain(ctx, false); err == nil || !strings.Contains(err.Error(), "busy") {
		t.Fatal("incomplete checkpoint reported success", err)
	}
	_ = rows.Close()
	if err := s.Maintain(ctx, false); err != nil {
		t.Fatal("checkpoint did not recover", err)
	}
}
