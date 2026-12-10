package history

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func TestBoundedCollectorBackpressureAndShutdown(t *testing.T) {
	s := testStore(t)
	gate := make(chan struct{})
	defer func() {
		select {
		case <-gate:
		default:
			close(gate)
		}
	}()
	entered := make(chan struct{}, 1)
	manager := NewManager(DefaultConfig(true), ManagerOptions{Open: func(context.Context) (*Store, error) { return s, nil }, Current: func(ctx context.Context, o Observation, persist func(Observation) error) error {
		select {
		case entered <- struct{}{}:
		default:
		}
		select {
		case <-gate:
			return persist(o)
		case <-ctx.Done():
			return ctx.Err()
		}
	}})
	closeManager(t, manager)
	now := time.Now().UTC()
	start := time.Now()
	for i := range 600 {
		o := fixture(now, fmt.Sprintf("obs%d", i))
		o.Source = "live"
		manager.Submit(o)
	}
	if time.Since(start) > time.Second {
		t.Fatal("enqueue blocked on database")
	}
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("writer did not start")
	}
	health := manager.Health()
	if health.Pending > 256 || health.Missed == 0 || health.State != "degraded" {
		t.Fatalf("unbounded or silent queue loss: %+v", health)
	}
	close(gate)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := manager.Close(ctx); err != nil {
		t.Fatal(err)
	}
	health = manager.Health()
	if health.Pending != 0 || health.Written == 0 || manager.Submit(fixture(now, "after_close")) {
		t.Fatalf("shutdown lost state: %+v", health)
	}
}
func TestCollectorRejectsObsoleteAndStorageFailure(t *testing.T) {
	now := time.Now().UTC()
	o := fixture(now, "obs1")
	o.Source = "live"
	s := testStore(t)
	m := NewManager(DefaultConfig(true), ManagerOptions{Open: func(context.Context) (*Store, error) { return s, nil }, Current: func(context.Context, Observation, func(Observation) error) error { return ErrObsolete }})
	closeManager(t, m)
	if !m.Submit(o) {
		t.Fatal("enqueue failed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := m.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if m.Health().Written != 0 || m.Health().Missed != 1 {
		t.Fatal("obsolete write accepted")
	}
	broken := NewManager(DefaultConfig(true), ManagerOptions{Open: func(context.Context) (*Store, error) { return nil, errors.New("disk unavailable") }})
	closeManager(t, broken)
	broken.Submit(o)
	if err := broken.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if broken.Health().Missed != 1 || broken.Health().Written != 0 {
		t.Fatal("database error reported success")
	}
	disabled := NewManager(DefaultConfig(false), ManagerOptions{Open: func(context.Context) (*Store, error) { t.Fatal("disabled history opened database"); return nil, nil }})
	closeManager(t, disabled)
	if disabled.Submit(o) {
		t.Fatal("disabled history accepted observation")
	}
	if err := disabled.Close(ctx); err != nil {
		t.Fatal(err)
	}
}
func TestDatabaseFullRollsBackObservation(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	var pages int64
	if err := s.db.QueryRow("PRAGMA page_count").Scan(&pages); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(fmt.Sprintf("PRAGMA max_page_count=%d", pages)); err != nil {
		t.Fatal(err)
	}
	o := fixture(time.Now().UTC(), "large")
	base := o.Samples[0]
	o.Samples = nil
	for i := range MaxSamples {
		v := base
		v.BucketID = key(fmt.Sprint(i))
		v.Bucket = fmt.Sprintf("bucket-%d", i)
		o.Samples = append(o.Samples, v)
	}
	if _, err := s.InsertBatch(ctx, []Observation{o}); err == nil {
		t.Fatal("simulated SQLITE_FULL not reached")
	}
	stats, err := s.Stats(ctx)
	if err != nil || stats.Observations != 0 || stats.Samples != 0 {
		t.Fatalf("partial observation after SQLITE_FULL: %+v %v", stats, err)
	}
}
func TestFailedMigrationIsTransactional(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	s, err := Open(context.Background(), path, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("DROP TABLE metadata; PRAGMA user_version=0"); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	if another, err := Open(context.Background(), path, Options{}); err == nil {
		_ = another.Close()
		t.Fatal("conflicting migration succeeded")
	}
	// A failed migration must not have left its first CREATE TABLE behind.
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE name='metadata'").Scan(&n); err != nil || n != 0 {
		t.Fatal("partial schema migration persisted")
	}
}
