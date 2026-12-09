package profiles

import (
	"context"
	"gravityquota/internal/agy"
	"testing"
	"time"
)

func TestRefreshSettingsMigrationAndModes(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	if err := store.SaveDashboardSettings(ctx, DashboardSettings{Interval: 30 * time.Second}); err != nil {
		t.Fatal(err)
	}
	settings, err := store.LoadDashboardSettings(ctx)
	if err != nil || settings.Mode != "fixed" || settings.Interval != 30*time.Second {
		t.Fatalf("legacy settings changed: %+v %v", settings, err)
	}
	for _, mode := range []string{"adaptive", "fixed", "manual"} {
		settings.Mode = mode
		settings.SkipInitial = true
		if err := store.SaveDashboardSettings(ctx, settings); err != nil {
			t.Fatal(err)
		}
		got, err := store.LoadDashboardSettings(ctx)
		if err != nil || got != settings {
			t.Fatalf("settings roundtrip: %+v %v", got, err)
		}
	}
	settings.Mode = "invalid"
	if err := store.SaveDashboardSettings(ctx, settings); err == nil {
		t.Fatal("invalid mode accepted")
	}
}

func TestRefreshTTLIdentityAndCacheTimestamp(t *testing.T) {
	ctx := context.Background()
	store := newTestStore(t)
	client := &testClient{identity: "mock-binding"}
	now := time.Now().UTC()
	svc := Service{Store: store, Client: client, TTL: 15 * time.Second, Timeout: time.Second, Workers: 2, Now: func() time.Time { return now }}
	addTestSession(t, svc, "alpha")
	first := svc.QueryProfile(ctx, "alpha", "", true)
	if first.ID == "" || first.Status != Live {
		t.Fatalf("initial: %+v", first)
	}
	fetched := first.Snapshot.FetchedAt
	now = fetched.Add(14 * time.Second)
	before := client.calls
	cached := svc.QueryProfile(ctx, "alpha", first.ID, false)
	if client.calls != before || cached.Status != Cached || !cached.Snapshot.FetchedAt.Equal(fetched) {
		t.Fatal("cache hit called provider or changed timestamp")
	}
	now = fetched.Add(16 * time.Second)
	_ = svc.QueryProfile(ctx, "alpha", first.ID, false)
	if client.calls != before+1 {
		t.Fatal("expired TTL did not refresh")
	}
	if err := store.Rename(ctx, "alpha", "renamed"); err != nil {
		t.Fatal(err)
	}
	rows, err := svc.CachedResults(ctx, []string{"renamed"})
	if err != nil || rows[0].ID != first.ID || rows[0].Status == Live {
		t.Fatalf("rename/cache read: %+v %v", rows, err)
	}
	before = client.calls
	_ = svc.QueryProfile(ctx, "renamed", "replaced-id", true)
	if client.calls != before {
		t.Fatal("queued request queried replacement profile")
	}
	client.failure = agy.ErrRateLimited
	now = now.Add(time.Minute)
	failed := svc.QueryProfile(ctx, "renamed", first.ID, true)
	if failed.Snapshot == nil || failed.RetryAfter == nil {
		t.Fatal("failure discarded valid quota")
	}
	before = client.calls
	_ = svc.QueryProfile(ctx, "renamed", first.ID, true)
	if client.calls != before {
		t.Fatal("forced request bypassed backoff")
	}
}
