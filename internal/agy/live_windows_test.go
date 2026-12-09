package agy

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"
)

func TestLiveEmptyProfile(t *testing.T) {
	binary := os.Getenv("GQ_TEST_AGY")
	if binary == "" {
		t.Skip("set GQ_TEST_AGY to verify a fresh profile does not use the host login")
	}
	client, err := Open(binary)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	home := t.TempDir()
	if err := client.verifyStorage(ctx, home); err != nil {
		t.Fatalf("empty profile could not verify file-based storage before login: %v", err)
	}
	snapshot, id, err := client.Usage(ctx, home)
	if !errors.Is(err, ErrAuthentication) || len(snapshot.Groups) != 0 || id != "" {
		t.Fatalf("empty profile returned unexpected usage or authentication state: %v", err)
	}
}

func TestLiveIsolatedAccounts(t *testing.T) {
	binary := os.Getenv("GQ_TEST_AGY")
	homes := []string{os.Getenv("GQ_TEST_PROFILE_A"), os.Getenv("GQ_TEST_PROFILE_B")}
	if binary == "" || homes[0] == "" || homes[1] == "" {
		t.Skip("set GQ_TEST_AGY and both authorized profile paths to run the live two-account test")
	}
	client, err := Open(binary)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	type response struct {
		snapshot Snapshot
		id       string
		err      error
	}
	var results [2]response
	var wg sync.WaitGroup
	for i, home := range homes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			snapshot, id, err := client.Usage(ctx, home)
			results[i] = response{snapshot, id, err}
		}()
	}
	wg.Wait()
	for i, result := range results {
		if result.err != nil || len(result.snapshot.Groups) == 0 || result.id == "" {
			t.Fatalf("profile %d could not retrieve verified quota: %v", i+1, result.err)
		}
	}
	if results[0].id == results[1].id {
		t.Fatal("both profile requests resolved to the same Google identity")
	}
	again, id, err := client.Usage(ctx, homes[0])
	if err != nil || len(again.Groups) == 0 || id != results[0].id {
		t.Fatalf("profile A did not retain its original identity: %v", err)
	}
	t.Logf("parallel A/B and a separate A request verified distinct identities, with %d/%d quota groups", len(results[0].snapshot.Groups), len(results[1].snapshot.Groups))
}
