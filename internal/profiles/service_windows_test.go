package profiles

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gravityquota/internal/agy"
)

type testClient struct {
	identity string
	failure  error
	calls    int
}

func (c *testClient) Login(_ context.Context, home string) (string, error) {
	dir := filepath.Join(home, ".gemini", "antigravity-cli")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	// Metadata-only fixture for the profile store. It contains no credentials.
	return c.identity, os.WriteFile(filepath.Join(dir, "antigravity-oauth-token"), []byte("test fixture"), 0600)
}

func (c *testClient) Usage(context.Context, string) (agy.Snapshot, string, error) {
	c.calls++
	return agy.Snapshot{FetchedAt: time.Now().UTC(), Groups: []agy.Group{}}, c.identity, c.failure
}

func TestCacheBackoffAndAccountBinding(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "managed"))
	if err != nil {
		t.Fatal(err)
	}
	client := &testClient{identity: "test-account-a"}
	svc := Service{Store: store, Client: client, Timeout: time.Second, TTL: time.Minute, Workers: 1}
	ctx := context.Background()
	if err := svc.Add(ctx, "alpha"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Login(ctx, "alpha"); err != nil {
		t.Fatal(err)
	}
	get := func(force bool) Result {
		t.Helper()
		rows, err := svc.Query(ctx, []string{"alpha"}, force)
		if err != nil {
			t.Fatal(err)
		}
		return rows[0]
	}
	if got := get(false); got.Status != "cached" || got.Snapshot == nil || client.calls != 1 {
		t.Fatalf("unexpected cache lookup: %+v", got)
	}
	client.failure = errors.New("test transient failure")
	if got := get(true); got.Status != "stale" || got.Snapshot == nil || got.RetryAfter == nil {
		t.Fatalf("transient failure did not mark the cache stale: %+v", got)
	}
	if got := get(true); got.Status != "stale" || client.calls != 2 {
		t.Fatalf("manual refresh bypassed the active backoff: %+v", got)
	}
	client.failure = nil
	client.identity = "test-account-b"
	err = svc.With(ctx, "alpha", func(p Profile) error {
		state, err := p.Load()
		if err != nil {
			return err
		}
		state.RetryAfter = time.Time{}
		return p.Save(state)
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := get(true); got.Status != Unavailable || got.Snapshot != nil || !got.NeedsLogin || got.Error != ErrAccountChanged.Error() {
		t.Fatalf("wrong-account response was not suppressed: %+v", got)
	}
}

func TestConcurrentForcedQueriesCoalesce(t *testing.T) {
	store := newTestStore(t)
	setup := Service{Store: store, Client: &testClient{identity: "mock-account"}, Timeout: time.Second}
	addTestSession(t, setup, "alpha")

	started, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	client := mockUsage(func(ctx context.Context, _ string) (agy.Snapshot, string, error) {
		if calls.Add(1) == 1 {
			close(started)
			select {
			case <-release:
			case <-ctx.Done():
				return agy.Snapshot{}, "", ctx.Err()
			}
		}
		return agy.Snapshot{FetchedAt: time.Now().UTC(), Groups: []agy.Group{}}, "mock-account", nil
	})
	svc := Service{Store: store, Client: client, Timeout: time.Second, Workers: 1}
	ctx := context.Background()
	first := make(chan Result, 1)
	go func() { first <- svc.lookupSince(ctx, "alpha", true, time.Now().UTC()) }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("first refresh did not start")
	}
	secondRequestedAt := time.Now().UTC()
	second := make(chan Result, 1)
	go func() { second <- svc.lookupSince(ctx, "alpha", true, secondRequestedAt) }()
	close(release)

	select {
	case got := <-first:
		if got.Status != Live {
			t.Fatalf("first request status = %q, want live", got.Status)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("first refresh did not finish")
	}
	select {
	case got := <-second:
		if got.Status != Cached {
			t.Fatalf("queued duplicate status = %q, want cached", got.Status)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("queued duplicate did not finish")
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("overlapping forced requests called the provider %d times, want 1", got)
	}
}

func TestLookupFailureLifecycle(t *testing.T) {
	for _, test := range []struct {
		name       string
		failure    error
		status     string
		needsLogin bool
	}{
		{"offline", agy.ErrNetwork, Stale, false},
		{"rate-limit", agy.ErrRateLimited, Stale, false},
		{"timeout", context.DeadlineExceeded, Stale, false},
		{"revoked-or-expired-refresh-token", agy.ErrAuthentication, Unavailable, true},
		{"unverified-runtime", agy.ErrIsolation, Unavailable, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := context.Background()
			store := newTestStore(t)
			client := &testClient{identity: "mock-account"}
			svc := Service{Store: store, Client: client, Timeout: time.Second, TTL: time.Minute}
			addTestSession(t, svc, "alpha")
			client.failure = test.failure
			for range 2 {
				result := svc.lookup(ctx, "alpha", true)
				if result.Status != test.status || result.NeedsLogin != test.needsLogin ||
					(result.Snapshot != nil) != (test.status == Stale) || (result.RetryAfter != nil) == test.needsLogin {
					t.Fatalf("unexpected failed lookup: %+v", result)
				}
			}
			if client.calls != 2 {
				t.Fatalf("an unchanged failed session was retried too early: %d calls", client.calls)
			}
			if test.needsLogin {
				client.failure = nil
				if err := svc.Login(ctx, "alpha"); err != nil {
					t.Fatal(err)
				}
				if got := svc.lookup(ctx, "alpha", false); got.Status != Cached || got.NeedsLogin {
					t.Fatalf("verified sign-in did not clear reauthentication: %+v", got)
				}
			} else {
				client.failure = nil
				if err := svc.With(ctx, "alpha", func(p Profile) error {
					state, err := p.Load()
					if err != nil {
						return err
					}
					state.RetryAfter = time.Time{}
					return p.Save(state)
				}); err != nil {
					t.Fatal(err)
				}
				if got := svc.lookup(ctx, "alpha", true); got.Status != Live || got.Snapshot == nil || got.NeedsLogin {
					t.Fatalf("recovered provider did not return to live quota: %+v", got)
				}
			}
		})
	}
}

func TestCorruptStateAndMissingProfileFailClosed(t *testing.T) {
	ctx := context.Background()
	client := &testClient{identity: "mock-account"}
	svc := Service{Store: newTestStore(t), Client: client, Timeout: time.Second}
	addTestSession(t, svc, "alpha")
	if err := svc.With(ctx, "alpha", func(p Profile) error {
		return os.WriteFile(filepath.Join(p.Path, "gq-state.json"), []byte("{broken"), 0600)
	}); err != nil {
		t.Fatal(err)
	}
	rows, err := svc.Query(ctx, []string{"alpha", "missing"}, true)
	if err != nil || len(rows) != 2 {
		t.Fatalf("unexpected query result: %+v, %v", rows, err)
	}
	for _, row := range rows {
		if row.Status != Unavailable || row.Snapshot != nil || row.Error == "" || row.NeedsLogin {
			t.Fatalf("invalid profile exposed quota or requested sign-in: %+v", row)
		}
	}
	if client.calls != 1 {
		t.Fatal("invalid profiles reached the runtime")
	}
}

func TestRejectedSignInKeepsActiveProfile(t *testing.T) {
	client := &testClient{identity: "mock-account"}
	svc := Service{Store: newTestStore(t), Client: client, Timeout: time.Second, TTL: time.Minute}
	addTestSession(t, svc, "alpha")
	client.identity = "other-account"
	if err := svc.Login(context.Background(), "alpha"); !errors.Is(err, ErrAccountChanged) {
		t.Fatalf("wrong-account sign-in returned %v", err)
	}
	if got := svc.lookup(context.Background(), "alpha", false); got.Status != Cached || got.NeedsLogin {
		t.Fatalf("wrong-account sign-in disturbed the active session: %+v", got)
	}
}

func TestVerifiedSignInKeepsAccountWhenQuotaFails(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "managed"))
	if err != nil {
		t.Fatal(err)
	}
	client := &testClient{identity: "test-account-a", failure: agy.ErrNetwork}
	svc := Service{Store: store, Client: client, Timeout: time.Second, TTL: time.Minute, Workers: 1}
	ctx := context.Background()
	if err := svc.Add(ctx, "alpha"); err != nil {
		t.Fatal(err)
	}
	row, err := svc.SignIn(ctx, "alpha", nil)
	if err != nil || row.NeedsLogin || row.Status != Unavailable || row.Error != agy.ErrNetwork.Error() {
		t.Fatalf("verified sign-in with failed quota = %+v, %v", row, err)
	}
	client.failure = nil
	live := svc.lookup(ctx, "alpha", true)
	if live.Status != Live || live.Snapshot == nil {
		t.Fatalf("signed-in account could not fetch quota after recovery: %+v", live)
	}
	client.failure = agy.ErrRateLimited
	row, err = svc.SignIn(ctx, "alpha", nil)
	if err != nil || row.NeedsLogin || row.Status != Stale || row.Snapshot == nil ||
		!row.Snapshot.FetchedAt.Equal(live.Snapshot.FetchedAt) {
		t.Fatalf("re-authentication lost the last verified quota: %+v, %v", row, err)
	}
}

func TestQueryWorkerLimitAndCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := newTestStore(t)
	setup := Service{Store: store, Client: &testClient{identity: "mock-account"}, Timeout: time.Second}
	names := []string{"alpha", "beta", "gamma", "delta", "epsilon"}
	for _, name := range names {
		addTestSession(t, setup, name)
	}
	started := make(chan struct{}, len(names))
	var active atomic.Int32
	client := mockUsage(func(ctx context.Context, _ string) (agy.Snapshot, string, error) {
		active.Add(1)
		defer active.Add(-1)
		started <- struct{}{}
		<-ctx.Done()
		return agy.Snapshot{}, "", ctx.Err()
	})
	svc := Service{Store: store, Client: client, Timeout: 5 * time.Second, Workers: 2}
	finished := make(chan error, 1)
	go func() {
		_, err := svc.Query(ctx, names, true)
		finished <- err
	}()
	for range 2 {
		select {
		case <-started:
		case <-time.After(3 * time.Second):
			t.Fatal("workers did not start")
		}
	}
	select {
	case <-started:
		t.Fatal("query exceeded the worker limit")
	case <-time.After(150 * time.Millisecond):
	}
	cancel()
	select {
	case err := <-finished:
		if !errors.Is(err, context.Canceled) || active.Load() != 0 || len(started) != 0 {
			t.Fatalf("cancellation left workers or ran queued profiles: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancellation did not stop the workers")
	}
}

func TestBackoffIsExponentialAndBounded(t *testing.T) {
	for i, want := range []time.Duration{5, 10, 20, 40, 80, 160, 300, 300} {
		if got := retryDelay(i + 1); got != want*time.Second {
			t.Fatalf("failure %d backoff = %s, want %s", i+1, got, want*time.Second)
		}
	}
}

func newTestStore(t testing.TB) Store {
	t.Helper()
	store, err := Open(filepath.Join(t.TempDir(), "managed"))
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func addTestSession(t testing.TB, svc Service, name string) {
	t.Helper()
	if err := svc.Add(context.Background(), name); err != nil {
		t.Fatal(err)
	}
	if err := svc.Login(context.Background(), name); err != nil {
		t.Fatal(err)
	}
}

func BenchmarkCachedQueryProfileScales(b *testing.B) {
	for _, count := range []int{1, 5, 10, 20, 50, 100, 500} {
		b.Run(fmt.Sprintf("%d", count), func(b *testing.B) {
			store := newTestStore(b)
			svc := Service{Store: store, Client: &testClient{identity: "mock-account"}, Timeout: time.Second, TTL: time.Hour, Workers: 2}
			names := make([]string, count)
			for i := range names {
				names[i] = fmt.Sprintf("profile-%d", i+1)
				addTestSession(b, svc, names[i])
			}
			ctx := context.Background()
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				rows, err := svc.Query(ctx, names, false)
				if err != nil || len(rows) != len(names) || rows[len(rows)-1].Status != Cached {
					b.Fatal("benchmark failed to load its cached profiles")
				}
			}
		})
	}
}

type mockUsage func(context.Context, string) (agy.Snapshot, string, error)

func (f mockUsage) Login(ctx context.Context, path string) (string, error) {
	return (&testClient{}).Login(ctx, path)
}

func (f mockUsage) Usage(ctx context.Context, path string) (agy.Snapshot, string, error) {
	return f(ctx, path)
}

func mockIdentity(path string) string {
	name := filepath.Base(path)
	for _, prefix := range []string{".login-", ".migrate-", "p-"} {
		if profile, ok := strings.CutPrefix(name, prefix); ok {
			name = profile
			break
		}
	}
	return "mock-account-" + name
}
