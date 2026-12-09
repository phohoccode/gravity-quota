package dashboard

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"gravityquota/internal/agy"
	"gravityquota/internal/profiles"
)

func TestLiveQuotaRendersProviderFractions(t *testing.T) {
	root, name, binary := os.Getenv("GQ_AUDIT_LIVE_ROOT"), os.Getenv("GQ_AUDIT_LIVE_PROFILE"), os.Getenv("GQ_AUDIT_LIVE_AGY")
	if root == "" || name == "" || binary == "" {
		t.Skip("set GQ_AUDIT_LIVE_ROOT, GQ_AUDIT_LIVE_PROFILE and GQ_AUDIT_LIVE_AGY for the live parser-to-dashboard check")
	}
	store, err := profiles.OpenExisting(root)
	if err != nil {
		t.Fatal("could not open the existing protected profile store")
	}
	client, err := agy.Open(binary)
	if err != nil {
		t.Fatal("could not open the requested Antigravity CLI")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	service := profiles.Service{Store: store, Client: client, Timeout: 30 * time.Second, TTL: time.Minute, Workers: 1}
	results, err := service.Query(ctx, []string{name}, true)
	if err != nil {
		t.Fatalf("live quota query failed: %v", err)
	}
	if len(results) != 1 || results[0].Status != profiles.Live || results[0].Snapshot == nil {
		t.Fatal("live quota refresh did not produce a verified snapshot for the selected account")
	}
	snapshot := *results[0].Snapshot
	if len(snapshot.Groups) == 0 {
		t.Fatal("live Antigravity returned no quota groups")
	}

	model := testManager()
	model.rows = []profiles.Result{{Name: "audit", Status: profiles.Live, Snapshot: &snapshot}}
	model.selected, model.width, model.height = 0, 160, 50
	lines := model.quotaRows(model.palette(), model.layout().quotaGrid)
	visible := ansi.Strip(strings.Join(lines, "\n"))
	want := make(map[string]int)
	buckets := 0
	for _, group := range snapshot.Groups {
		for _, bucket := range group.Buckets {
			buckets++
			if bucket.Fraction != nil {
				want[percentage(*bucket.Fraction)]++
			}
		}
	}
	for value, count := range want {
		if got := strings.Count(visible, value); got != count {
			t.Fatalf("dashboard rendered %d occurrences of a live quota percentage, expected %d", got, count)
		}
	}
	t.Logf("live identity binding matched; parsed and rendered %d groups, %d buckets, %d remaining-fraction values", len(snapshot.Groups), buckets, len(want))
}
