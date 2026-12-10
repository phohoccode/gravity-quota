package dashboard

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"gravityquota/internal/agy"
	"gravityquota/internal/history"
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
	verifyAnalyticsSnapshot(t, snapshot, true)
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

// Opt-in audit picks one already authenticated account. It performs one normal
// quota refresh, writes history only through that refresh when enabled, and
// never logs account names, bindings, credentials or quota values.
func TestLiveAnalyticsPipeline(t *testing.T) {
	root := os.Getenv("GQ_AUDIT_ANALYTICS_LIVE_ROOT")
	if root == "" {
		t.Skip("set GQ_AUDIT_ANALYTICS_LIVE_ROOT for one authorized Live account audit")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	store, err := profiles.OpenExisting(root)
	if err != nil {
		t.Fatal("existing private store unavailable")
	}
	names, err := store.List(ctx)
	if err != nil {
		t.Fatal("account catalog unavailable")
	}
	client, version, err := agy.Ready(ctx, os.Getenv("GQ_AUDIT_LIVE_AGY"))
	if err != nil {
		t.Fatal("official Antigravity CLI unavailable")
	}
	settings, err := store.LoadDashboardSettings(ctx)
	if err != nil {
		t.Fatal("history settings unavailable")
	}
	svc := profiles.Service{Store: store, Client: client, Timeout: 30 * time.Second, TTL: time.Minute, Workers: 1}
	svc.History = store.HistoryManager(settings.History, version)
	defer svc.CloseHistory()
	cached, err := svc.CachedResults(ctx, names)
	if err != nil {
		t.Fatal("validated cache unavailable")
	}
	for _, row := range cached {
		if row.NeedsLogin || row.Snapshot == nil {
			continue
		}
		rows, err := svc.Query(ctx, []string{row.Name}, true)
		if err != nil || len(rows) != 1 || rows[0].Status != profiles.Live || rows[0].Snapshot == nil {
			t.Fatal("verified Live refresh failed")
		}
		snapshot := *rows[0].Snapshot
		verifyAnalyticsSnapshot(t, snapshot, true)
		if settings.History.Enabled {
			expected, err := history.Normalize(rows[0].ID, "Audit", "auditgeneration", version, snapshot)
			if err != nil {
				t.Fatal("Live snapshot identity normalization failed")
			}
			want := make(map[string]history.Sample)
			for _, sample := range expected.Samples {
				want[sample.GroupID+sample.BucketID] = sample
			}
			matched := 0
			deadline := time.NewTimer(5 * time.Second)
			defer deadline.Stop()
			ticker := time.NewTicker(25 * time.Millisecond)
			defer ticker.Stop()
			for svc.History.Health().Written == 0 {
				select {
				case <-deadline.C:
					t.Fatal("Live history was not committed")
				case <-ticker.C:
				}
			}
			m := testManager()
			m.ctx, m.svc, m.rows, m.now = ctx, svc, rows, snapshot.FetchedAt
			m.analytics.profileID = rows[0].ID
			msg := m.loadAnalytics()().(analyticsLoaded)
			if msg.err != nil {
				t.Fatal("actual Live history could not be analyzed")
			}
			for _, group := range msg.state.groups {
				m.analytics.groupID, m.analytics.bucketID = group.ID, ""
				groups := m.loadAnalytics()().(analyticsLoaded)
				if groups.err != nil {
					t.Fatal("Live model group query failed")
				}
				for _, bucket := range groups.state.buckets {
					m.analytics.groupID, m.analytics.bucketID = group.ID, bucket.ID
					loaded := m.loadAnalytics()().(analyticsLoaded)
					if loaded.err != nil || len(loaded.state.reports) != 1 {
						t.Fatal("Live quota type query failed")
					}
					r := loaded.state.reports[0]
					if sample, ok := want[r.GroupID+r.BucketID]; ok {
						if r.Summary.LastObservation == nil || !r.Summary.LastObservation.Equal(snapshot.FetchedAt) {
							t.Fatal("actual history did not preserve the Live timestamp")
						}
						if sample.Fraction == nil || sample.Disabled {
							if r.Summary.Current != nil {
								t.Fatal("actual history invented current quota")
							}
						} else if r.Summary.Current == nil || *r.Summary.Current != *sample.Fraction {
							t.Fatal("actual history and Live snapshot quota disagree")
						}
						matched++
					}
				}
			}
			if matched != len(want) {
				t.Fatal("not all current Live quota types were found in actual history")
			}
		}
		t.Logf("LIVE PASS: agy %s, one verified refresh, %d groups; parser/normalization/SQLite/Accounts/Analytics/chart matched; production recording enabled=%t", version, len(snapshot.Groups), settings.History.Enabled)
		return
	}
	t.Fatal("no already authenticated account with a validated snapshot is available")
}
