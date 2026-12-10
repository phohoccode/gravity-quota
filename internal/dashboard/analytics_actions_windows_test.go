package dashboard

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gravityquota/internal/agy"
	"gravityquota/internal/history"
	"gravityquota/internal/profiles"
)

func TestAnalyticsStoredSelectorsExportSettingsAndClear(t *testing.T) {
	ctx := context.Background()
	store, err := profiles.Open(filepath.Join(t.TempDir(), "private"))
	if err != nil {
		t.Fatal(err)
	}
	repo, err := history.Open(ctx, filepath.Join(t.TempDir(), "history.db"), history.Options{AllowSynthetic: true})
	if err != nil {
		t.Fatal(err)
	}
	collector := history.NewManager(history.DefaultConfig(true), history.ManagerOptions{Open: func(context.Context) (*history.Store, error) { return repo, nil }})
	defer collector.Close(ctx)
	m := testManager()
	m.ctx, m.svc, m.rows = ctx, profiles.Service{Store: store, History: collector}, nil
	m.preferences.History = history.DefaultConfig(true)
	value := .42
	snapshot := agy.Snapshot{FetchedAt: m.now, Groups: []agy.Group{
		{ID: "g1", Name: "Same model", Buckets: []agy.Bucket{{ID: "b1", Name: "Same quota", Fraction: &value}, {ID: "b2", Name: "Same quota", Fraction: &value}}},
		{ID: "g2", Name: "Same model", Buckets: []agy.Bucket{{ID: "b1", Name: "Same quota", Fraction: &value}}},
	}}
	for _, id := range []string{"profile1", "profile2"} {
		o, err := history.Normalize(id, id, "gen", "mock", snapshot)
		if err != nil {
			t.Fatal(err)
		}
		o.Source = "synthetic"
		if _, err := repo.InsertBatch(ctx, []history.Observation{o}); err != nil {
			t.Fatal(err)
		}
	}
	m.analytics.profileID = "profile1"
	m.panel = analyticsPanel
	load := func() {
		t.Helper()
		msg := m.loadAnalytics()().(analyticsLoaded)
		if msg.err != nil {
			t.Fatal(msg.err)
		}
		m, _ = m.update(msg)
	}
	load()
	if len(m.analytics.profiles) != 2 || len(m.analytics.groups) != 2 || m.analytics.groups[0].Name == m.analytics.groups[1].Name {
		t.Fatal("selectors merged accounts or identically named model groups")
	}
	for _, account := range m.analytics.profiles {
		m.analytics.profileID = account.ID
		load()
		for _, group := range m.analytics.groups {
			m.analytics.groupID, m.analytics.bucketID = group.ID, ""
			load()
			for _, bucket := range m.analytics.buckets {
				m.analytics.bucketID = bucket.ID
				load()
				r := m.analytics.reports[0]
				if r.ProfileID != account.ID || r.GroupID != group.ID || r.BucketID != bucket.ID || r.Summary.Count != 1 || *r.Summary.Current != value {
					t.Fatal("selector query mixed quota series")
				}
			}
		}
	}
	// Export the selected series; keep the complete destination in Data Details.
	exported := m.exportSelectedHistory()().(historyExported)
	if exported.err != nil {
		t.Fatal(exported.err)
	}
	data, err := os.ReadFile(exported.path)
	if err != nil || len(strings.Split(strings.TrimSpace(string(data)), "\n")) != 2 || !strings.Contains(string(data), "0.42") {
		t.Fatal("export lost the selected observation", err)
	}
	m, _ = m.update(exported)
	if !strings.Contains(strings.Join(m.analyticsDetailLines(), "\n"), exported.path) {
		t.Fatal("export path was hidden from Data Details")
	}
	if collector.Health().Submitted != 0 {
		t.Fatal("viewing or exporting Analytics recorded extra samples")
	}
	m, _ = m.analyticsKey("s")
	if m.panel != settingsPanel || m.settingIndex != 5 {
		t.Fatal("History Settings navigation changed")
	}
	m.panel = analyticsPanel
	m, _ = m.analyticsKey("c")
	if m.panel != historyClearPrompt {
		t.Fatal("clear no longer asks for confirmation")
	}
	m, _ = m.dialogKey("esc")
	if m.panel != analyticsPanel {
		t.Fatal("cancel clear did not return to Analytics")
	}
	// Execute only the selected account's confirmed clear, then reread locally.
	clearedID := m.analytics.profileID
	result := m.clearHistory()().(historyCleared)
	if result.err != nil {
		t.Fatal(result.err)
	}
	msg, cmd := m.update(result)
	m = msg
	if cmd == nil {
		t.Fatal("clear did not schedule a local reload")
	}
	m, _ = m.update(cmd())
	stats, err := repo.Stats(ctx)
	if err != nil || stats.Samples != 3 {
		t.Fatal("clear affected another account", err)
	}
	for _, report := range m.analytics.reports {
		if report.ProfileID == clearedID && report.Summary.Count != 0 {
			t.Fatal("cleared observations remained visible")
		}
	}
	// A range without observations remains empty instead of inventing 0%.
	m.now = m.now.Add(100 * time.Hour)
	m.analytics.rangeIndex = 0
	load()
	if len(m.analytics.reports) > 0 && m.analytics.reports[0].Summary.Current != nil {
		t.Fatal("empty range invented quota")
	}
}
