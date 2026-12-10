package profiles

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gravityquota/internal/agy"
	"gravityquota/internal/history"
)

type historyQuotaClient struct{ testClient }

func (c *historyQuotaClient) Usage(ctx context.Context, home string) (agy.Snapshot, string, error) {
	snapshot, id, err := c.testClient.Usage(ctx, home)
	if err == nil {
		f := .8
		snapshot.Groups = []agy.Group{{Name: "Models", Buckets: []agy.Bucket{{Name: "Bucket", Fraction: &f}}}}
	}
	return snapshot, id, err
}
func TestHistoryOnlyValidatedLiveResultsAndNoAdditionalCalls(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	client := &historyQuotaClient{testClient: testClient{identity: "mock-account"}}
	settings := history.DefaultConfig(true)
	manager := store.HistoryManager(settings, "mock")
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = manager.Close(ctx)
	})
	svc := Service{Store: store, History: manager, Client: client, Timeout: time.Second, TTL: 15 * time.Second, Workers: 2}
	if err := svc.Add(ctx, "alpha"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Login(ctx, "alpha"); err != nil {
		t.Fatal(err)
	}
	if client.calls != 1 {
		t.Fatal("login caused extra usage calls")
	}
	cached, err := svc.Query(ctx, []string{"alpha"}, false)
	if err != nil || cached[0].Status != Cached {
		t.Fatal("expected cache")
	}
	if client.calls != 1 {
		t.Fatal("cache/history triggered provider")
	}
	if _, err := svc.Query(ctx, []string{"alpha"}, true); err != nil {
		t.Fatal(err)
	}
	client.failure = errors.New("mock offline")
	_, _ = svc.Query(ctx, []string{"alpha"}, true)
	if client.calls != 3 {
		t.Fatal("unexpected provider count")
	}
	deadline := time.Now().Add(5 * time.Second)
	for manager.Health().Pending > 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	repo, err := manager.Repository(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// The writer can have drained the channel but still be committing its batch.
	var stats history.Statistics
	for time.Now().Before(deadline) {
		stats, err = repo.Stats(ctx)
		if err == nil && stats.Observations == 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil || stats.Observations != 2 {
		t.Fatalf("cached/failed observation eligibility: %+v %v health=%+v", stats, err, manager.Health())
	}
	if client.calls != 3 {
		t.Fatal("analytics query called provider")
	}
	if err := svc.Rename(ctx, "alpha", "renamed"); err != nil {
		t.Fatal(err)
	}
	stats, err = repo.Stats(ctx)
	if err != nil || stats.Profiles[0].Name != "renamed" {
		t.Fatal("history did not follow rename")
	}
	if err := svc.RemoveWithHistory(ctx, "renamed", true); err != nil {
		t.Fatal(err)
	}
	stats, err = repo.Stats(ctx)
	if err != nil || stats.Observations != 2 || !stats.Profiles[0].Archived {
		t.Fatal("explicit archive lost data")
	}
	if err := svc.CloseHistory(); err != nil {
		t.Fatal(err)
	}
}

func TestHistoryMigrationPrivacyAndPrivateFiles(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "new")
	store, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	settings, err := store.LoadDashboardSettings(ctx)
	if err != nil || !settings.History.Enabled {
		t.Fatal("new installation history default")
	}
	legacy := newTestStore(t)
	if err := writePrivateJSON(filepath.Join(legacy.Root, "dashboard.json"), map[string]any{"refresh_interval": "30s"}); err != nil {
		t.Fatal(err)
	}
	loaded, err := legacy.LoadDashboardSettings(ctx)
	if err != nil || loaded.History.Enabled {
		t.Fatal("legacy installation silently enabled history")
	}
	path, guard, err := store.HistoryPath(ctx)
	if err != nil {
		t.Fatal(err)
	}
	db, err := history.Open(ctx, path, history.Options{Guard: guard})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := guard(); err != nil {
		t.Fatal(err)
	}
	if err := checkACL(filepath.Dir(path), true, true); err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{"", "-wal", "-shm"} {
		if _, err := os.Stat(path + suffix); err == nil {
			if err := checkACL(path+suffix, false, false); err != nil {
				t.Fatal(err)
			}
		}
	}
}

type tokenMetadataClient struct{ historyQuotaClient }

func (c *tokenMetadataClient) Usage(ctx context.Context, home string) (agy.Snapshot, string, error) {
	snapshot, id, err := c.historyQuotaClient.Usage(ctx, home)
	if err == nil {
		// Metadata-only mock. No real token is read or changed.
		err = os.WriteFile(filepath.Join(home, ".gemini", "antigravity-cli", "antigravity-oauth-token"), []byte(time.Now().UTC().Format(time.RFC3339Nano)), 0600)
	}
	return snapshot, id, err
}

func TestHistoryGenerationSurvivesVerifiedTokenMetadataAndRemoteDisable(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	client := &tokenMetadataClient{historyQuotaClient{testClient{identity: "mock-account"}}}
	prefs, err := store.LoadDashboardSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	manager := store.HistoryManager(prefs.History, "mock")
	svc := Service{Store: store, History: manager, Client: client, Timeout: time.Second, TTL: time.Minute, Workers: 1}
	t.Cleanup(func() { _ = svc.CloseHistory() })
	if err := svc.Add(ctx, "alpha"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Login(ctx, "alpha"); err != nil {
		t.Fatal(err)
	}
	generation := func() string {
		t.Helper()
		var value string
		if err := store.With(ctx, "alpha", func(p Profile) error { s, err := p.Load(); value = s.HistoryGeneration; return err }); err != nil {
			t.Fatal(err)
		}
		return value
	}
	first := generation()
	if _, err := svc.Query(ctx, []string{"alpha"}, true); err != nil {
		t.Fatal(err)
	}
	if generation() != first {
		t.Fatal("verified token metadata rotation split the trend")
	}
	if err := svc.Login(ctx, "alpha"); err != nil {
		t.Fatal(err)
	}
	if generation() == first {
		t.Fatal("explicit sign-in did not rotate generation")
	}
	prefs.History.Enabled = false
	if err := store.SaveDashboardSettings(ctx, prefs); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Query(ctx, []string{"alpha"}, true); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for manager.Enabled() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if manager.Enabled() {
		t.Fatal("existing collector ignored another session's disable")
	}
}
