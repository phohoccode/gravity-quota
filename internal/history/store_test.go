package history

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gravityquota/internal/agy"
)

func fixture(at time.Time, id string) Observation {
	f := .8
	r := at.Add(time.Hour)
	o, err := Normalize("profile1", "alpha", "generation1", "mock", agy.Snapshot{FetchedAt: at, Groups: []agy.Group{{Name: "Models", Buckets: []agy.Bucket{{Name: "Weekly", Window: "provider-window", Fraction: &f, Reset: &r}}}}})
	if err != nil {
		panic(err)
	}
	o.ID = id
	o.Source = "synthetic"
	return o
}
func testStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(context.Background(), filepath.Join(t.TempDir(), "history.db"), Options{AllowSynthetic: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}
func TestNormalizeEligibilityAndDynamicSchema(t *testing.T) {
	now := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	o := fixture(now, "obs1")
	if o.Validate(false) == nil {
		t.Fatal("synthetic observation accepted in production")
	}
	o.Source = "live"
	if err := o.Validate(false); err != nil {
		t.Fatal(err)
	}
	o.Samples[0].Fraction = nil
	if err := o.Validate(false); err != nil {
		t.Fatal(err)
	}
	bad := math.NaN()
	o.Samples[0].Fraction = &bad
	if o.Validate(false) == nil {
		t.Fatal("NaN accepted")
	}
	f := .5
	g := agy.Group{Name: "duplicate", Buckets: []agy.Bucket{{Name: "same", Fraction: &f}, {Name: "same", Fraction: &f}}}
	normalized, err := Normalize("profile1", "alpha", "generation1", "mock", agy.Snapshot{FetchedAt: now, Groups: []agy.Group{g, g}})
	if err != nil {
		t.Fatal(err)
	}
	if len(normalized.Samples) != 4 || normalized.Samples[0].GroupID == normalized.Samples[2].GroupID || normalized.Samples[0].BucketID == normalized.Samples[1].BucketID {
		t.Fatal("duplicate labels were merged")
	}
	g.ID = "stable"
	g.Buckets[0].ID = "bucket"
	one, err := Normalize("profile1", "alpha", "generation1", "mock", agy.Snapshot{FetchedAt: now, Groups: []agy.Group{g}})
	if err != nil {
		t.Fatal(err)
	}
	g.Name = "renamed"
	g.Buckets[0].Name = "renamed"
	two, err := Normalize("profile1", "alpha", "generation1", "mock", agy.Snapshot{FetchedAt: now, Groups: []agy.Group{g}})
	if err != nil || one.Samples[0].GroupID != two.Samples[0].GroupID || one.Samples[0].BucketID != two.Samples[0].BucketID {
		t.Fatal("provider IDs did not survive rename")
	}
}
func TestTransactionalStorageAndIdempotency(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	now := time.Now().UTC()
	one := fixture(now, "obs1")
	two := fixture(now, "obs2")
	if n, err := s.InsertBatch(ctx, []Observation{one, two}); err != nil || n != 2 {
		t.Fatalf("insert %d %v", n, err)
	}
	if n, err := s.InsertBatch(ctx, []Observation{one}); err != nil || n != 0 {
		t.Fatal("observation ID not idempotent")
	}
	invalid := fixture(now, "bad")
	invalid.Samples[0].GroupID = "invalid"
	if _, err := s.InsertBatch(ctx, []Observation{fixture(now, "obs3"), invalid}); err == nil {
		t.Fatal("invalid batch accepted")
	}
	stats, err := s.Stats(ctx)
	if err != nil || stats.Observations != 2 || stats.Samples != 2 {
		t.Fatalf("partial transaction: %+v %v", stats, err)
	}
	f := Filter{ProfileID: "profile1", From: now.Add(-time.Hour), Until: now.Add(time.Hour)}
	count := 0
	if err := s.Walk(ctx, f, func(p Point) error {
		count++
		if p.Fraction == nil || *p.Fraction != .8 || p.Source != "synthetic" {
			t.Fatal("changed quota")
		}
		return nil
	}); err != nil || count != 2 {
		t.Fatalf("walk %d %v", count, err)
	}
	plan, err := s.Explain(ctx, f)
	if err != nil || !strings.Contains(plan, "samples_series_time") {
		t.Fatalf("missing time index: %s %v", plan, err)
	}
}
func TestRetentionClearAndArchivedProfile(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	now := time.Now().UTC()
	old := fixture(now.Add(-31*24*time.Hour), "old")
	latest := fixture(now.Add(-time.Minute), "latest")
	if _, err := s.InsertBatch(ctx, []Observation{old, latest}); err != nil {
		t.Fatal(err)
	}
	n, err := s.Cleanup(ctx, 30, now)
	if err != nil || n != 1 {
		t.Fatalf("retention: %d %v", n, err)
	}
	if err := s.Lifecycle(ctx, "profile1", "renamed", false, false); err != nil {
		t.Fatal(err)
	}
	series, err := s.Series(ctx, "profile1")
	if err != nil || len(series) != 1 || series[0].ProfileName != "renamed" {
		t.Fatal("rename lost history")
	}
	if err := s.Clear(ctx, "profile1", now); err != nil {
		t.Fatal(err)
	}
	if n, err := s.InsertBatch(ctx, []Observation{latest}); err != nil || n != 0 {
		t.Fatal("clear resurrected queued observation")
	}
	if _, err := s.InsertBatch(ctx, []Observation{fixture(now.Add(time.Second), "new")}); err != nil {
		t.Fatal(err)
	}
	if err := s.Lifecycle(ctx, "profile1", "renamed", true, true); err != nil {
		t.Fatal(err)
	}
	if n, err := s.InsertBatch(ctx, []Observation{fixture(now.Add(2*time.Second), "late")}); err != nil || n != 0 {
		t.Fatal("archived profile accepted write")
	}
	stats, err := s.Stats(ctx)
	if err != nil || stats.Observations != 1 || !stats.Profiles[0].Archived {
		t.Fatal("archive erased history")
	}
	if err := s.Lifecycle(ctx, "profile1", "renamed", true, false); err != nil {
		t.Fatal(err)
	}
	stats, _ = s.Stats(ctx)
	if stats.Observations != 0 {
		t.Fatal("profile history not deleted")
	}
}
func TestCorruptionAndNewerSchemaPreserved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	if err := os.WriteFile(path, []byte("broken database"), 0600); err != nil {
		t.Fatal(err)
	}
	if s, err := Open(context.Background(), path, Options{}); err == nil {
		_ = s.Close()
		t.Fatal("corruption accepted")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "broken database" {
		t.Fatal("corrupt database was deleted or replaced")
	}
	s := testStore(t)
	if _, err := s.db.Exec("PRAGMA user_version=99"); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	if other, err := Open(context.Background(), s.path, Options{}); err == nil {
		_ = other.Close()
		t.Fatal("future schema accepted")
	}
}
