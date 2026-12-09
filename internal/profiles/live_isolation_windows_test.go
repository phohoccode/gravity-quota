package profiles

import (
	"context"
	"os"
	"testing"
	"time"

	"gravityquota/internal/agy"
)

func TestLiveMultiAccountIsolation(t *testing.T) {
	root, binary := os.Getenv("GQ_AUDIT_LIVE_ROOT"), os.Getenv("GQ_AUDIT_LIVE_AGY")
	if root == "" || binary == "" {
		t.Skip("set GQ_AUDIT_LIVE_ROOT and GQ_AUDIT_LIVE_AGY for the live profile isolation check")
	}
	store, err := OpenExisting(root)
	if err != nil {
		t.Fatal("could not open the existing protected profile store")
	}
	names, err := store.List(context.Background())
	if err != nil {
		t.Fatal("could not list existing profiles")
	}
	type boundProfile struct {
		name, binding string
	}
	selected := make([]boundProfile, 0, 2)
	seen := make(map[string]bool)
	for _, name := range names {
		var state State
		if err := store.With(context.Background(), name, func(profile Profile) error {
			var loadErr error
			state, loadErr = profile.Load()
			return loadErr
		}); err != nil || state.Binding == "" || seen[state.Binding] {
			continue
		}
		seen[state.Binding] = true
		selected = append(selected, boundProfile{name: name, binding: state.Binding})
		if len(selected) == 2 {
			break
		}
	}
	if len(selected) != 2 {
		t.Skip("two distinct existing account bindings are required")
	}
	client, err := agy.Open(binary)
	if err != nil {
		t.Fatal("could not open the requested Antigravity CLI")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	service := Service{Store: store, Client: client, Timeout: 40 * time.Second, TTL: time.Minute, Workers: 2}
	results, err := service.Query(ctx, []string{selected[0].name, selected[1].name}, true)
	if err != nil || len(results) != 2 {
		t.Fatal("live refresh failed for the selected profiles")
	}
	for i, result := range results {
		if result.Status != Live || result.Snapshot == nil {
			t.Fatalf("profile %d did not return a verified live snapshot", i+1)
		}
		var state State
		if err := store.With(ctx, selected[i].name, func(profile Profile) error {
			var loadErr error
			state, loadErr = profile.Load()
			return loadErr
		}); err != nil || state.Binding != selected[i].binding || state.Snapshot == nil {
			t.Fatalf("profile %d changed its account binding or lost its snapshot", i+1)
		}
	}
	t.Log("two distinct account bindings remained isolated through concurrent live refresh")
}
