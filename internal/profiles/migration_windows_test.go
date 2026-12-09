package profiles

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"gravityquota/internal/agy"
)

func TestMigrationBatchVerificationAndIdempotence(t *testing.T) {
	ctx := context.Background()
	source := newTestStore(t)
	t.Setenv("LOCALAPPDATA", t.TempDir())
	destination, err := Open("")
	if err != nil {
		t.Fatal(err)
	}
	if destination.Root != filepath.Join(os.Getenv("LOCALAPPDATA"), "GravityQuota") {
		t.Fatalf("unexpected Windows default store: %s", destination.Root)
	}
	names := []string{"alpha", "beta"}
	snapshot := agy.Snapshot{FetchedAt: time.Now().UTC(), Groups: []agy.Group{{Name: "mock quota"}}}
	var failBeta bool
	var calls int
	client := mockUsage(func(_ context.Context, path string) (agy.Snapshot, string, error) {
		calls++
		id := mockIdentity(path)
		if failBeta && id == "mock-account-beta" {
			return agy.Snapshot{}, "", agy.ErrNetwork
		}
		return snapshot, id, nil
	})
	before := make(map[string]string)
	for _, name := range names {
		addTestSession(t, Service{Store: source, Client: client, Timeout: time.Second}, name)
		if err := source.With(ctx, name, func(p Profile) error {
			before[name], err = p.CheckSession()
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	svc := Service{Store: destination, Client: client, Timeout: time.Second, TTL: time.Minute}
	failBeta = true
	if err := svc.MigrateFrom(ctx, source, names); !errors.Is(err, agy.ErrNetwork) {
		t.Fatalf("migration failed with unexpected error: %v", err)
	}
	if got, err := destination.List(ctx); err != nil || len(got) != 0 {
		t.Fatalf("failed batch left profiles visible: %v, %v", got, err)
	}
	if entries, err := filepath.Glob(filepath.Join(destination.Root, ".migrate-*")); err != nil || len(entries) != 0 {
		t.Fatalf("failed batch left staging data: %v, %v", entries, err)
	}
	failBeta = false
	if err := svc.MigrateFrom(ctx, source, []string{"beta", "alpha"}); err != nil {
		t.Fatal(err)
	}
	if got, err := destination.List(ctx); err != nil || !slices.Equal(got, names) {
		t.Fatalf("successful batch did not publish both profiles: %v, %v", got, err)
	}
	for _, name := range names {
		if err := source.With(ctx, name, func(p Profile) error {
			stamp, err := p.CheckSession()
			if stamp != before[name] {
				t.Fatal("source session was changed")
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		result := svc.lookup(ctx, name, false)
		if result.Status != Cached || result.Snapshot == nil || len(result.Snapshot.Groups) != 1 {
			t.Fatalf("destination cache lost its verified session after commit: %+v", result)
		}
	}
	priorCalls := calls
	if err := svc.MigrateFrom(ctx, source, names); err != nil || calls != priorCalls {
		t.Fatalf("repeat migration was not a no-op: calls %d to %d, err %v", priorCalls, calls, err)
	}
	if err := svc.MigrateFrom(ctx, newTestStore(t), names); err == nil {
		t.Fatal("migration allowed another source to overwrite its profiles")
	}
}

func TestInterruptedMigrationHidesPartialBatchAndRecovers(t *testing.T) {
	ctx := context.Background()
	source, destination := newTestStore(t), newTestStore(t)
	for _, name := range []string{"alpha", "beta"} {
		if err := source.Add(ctx, name); err != nil {
			t.Fatal(err)
		}
	}
	journal := migrationJournal{ID: "mock-interruption", Names: []string{"alpha", "beta"}}
	if err := destination.Add(ctx, "alpha"); err != nil {
		t.Fatal(err)
	}
	if err := destination.With(ctx, "alpha", func(p Profile) error {
		return p.Save(State{MigrationID: journal.ID, Binding: "interrupted-fixture"})
	}); err != nil {
		t.Fatal(err)
	}
	if err := writePrivateJSON(destination.migrationPath(), journal); err != nil {
		t.Fatal(err)
	}
	if got, err := destination.List(ctx); err != nil || len(got) != 0 {
		t.Fatalf("partial publish was visible after interruption: %v, %v", got, err)
	}
	if err := destination.With(ctx, "alpha", func(Profile) error { return nil }); err == nil {
		t.Fatal("partial profile could be opened without recovery")
	}
	svc := Service{Store: destination, Timeout: time.Second}
	if err := svc.MigrateFrom(ctx, source, journal.Names); err != nil {
		t.Fatal(err)
	}
	if got, err := destination.List(ctx); err != nil || !slices.Equal(got, journal.Names) {
		t.Fatalf("retry did not recover and publish a complete batch: %v, %v", got, err)
	}
	if err := destination.With(ctx, "alpha", func(p Profile) error {
		state, err := p.Load()
		if state.Binding != "" || state.MigrationID == journal.ID {
			t.Fatal("retry retained partial state")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func TestPublishFailureRollsBackWithoutOverwritingConflict(t *testing.T) {
	ctx := context.Background()
	destination := newTestStore(t)
	journal := migrationJournal{ID: "mock-failed-publish", Names: []string{"alpha", "beta"}}
	if err := destination.Add(ctx, "beta"); err != nil {
		t.Fatal(err)
	}
	for _, name := range journal.Names {
		profile, _ := destination.profile(name)
		stage, err := profile.stage("migrate")
		if err != nil {
			t.Fatal(err)
		}
		if err := stage.Save(State{MigrationID: journal.ID}); err != nil {
			t.Fatal(err)
		}
	}
	if err := destination.publishMigration(ctx, journal); err == nil {
		t.Fatal("publish replaced a conflicting profile")
	}
	if got, err := destination.List(ctx); err != nil || !slices.Equal(got, []string{"beta"}) {
		t.Fatalf("rollback did not preserve exactly the preexisting profile: %v, %v", got, err)
	}
}
