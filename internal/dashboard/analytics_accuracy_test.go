package dashboard

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"gravityquota/internal/agy"
	"gravityquota/internal/analytics"
	"gravityquota/internal/history"
)

// Shared by synthetic and opt-in Live validation. Never logs identity or quota.
func verifyAnalyticsSnapshot(t *testing.T, snapshot agy.Snapshot, live bool) {
	t.Helper()
	ctx := context.Background()
	repo, err := history.Open(ctx, filepath.Join(t.TempDir(), "history.db"), history.Options{AllowSynthetic: !live})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	o, err := history.Normalize("auditprofile", "Audit", "auditgeneration", "audit", snapshot)
	if err != nil {
		t.Fatal("snapshot normalization failed")
	}
	if !live {
		o.Source = "synthetic"
	}
	// An identically labelled account with 100% quota must never contaminate
	// the selected account, group or bucket.
	decoy := o
	decoy.ID, decoy.ProfileID = "decoyobservation", "decoyprofile"
	decoy.Samples = append([]history.Sample{}, o.Samples...)
	one := 1.0
	for i := range decoy.Samples {
		decoy.Samples[i].Fraction = &one
	}
	if _, err := repo.InsertBatch(ctx, []history.Observation{o, decoy}); err != nil {
		t.Fatal("snapshot persistence failed")
	}
	m := testManager()
	for gi, group := range snapshot.Groups {
		for bi, bucket := range group.Buckets {
			index := bi
			for prior := 0; prior < gi; prior++ {
				index += len(snapshot.Groups[prior].Buckets)
			}
			sample := o.Samples[index]
			f := history.Filter{ProfileID: o.ProfileID, GroupID: sample.GroupID, BucketID: sample.BucketID, From: o.At.Add(-time.Minute), Until: o.At.Add(time.Minute)}
			r, err := analytics.Analyze(ctx, repo, f, analytics.Options{Now: o.At, Forecast: true})
			if err != nil || r.Summary.Count != 1 || r.ProfileID != o.ProfileID || r.GroupID != sample.GroupID || r.BucketID != sample.BucketID || r.Summary.LastObservation == nil || !r.Summary.LastObservation.Equal(snapshot.FetchedAt) {
				t.Fatal("identity, timestamp or sample count changed in history analytics")
			}
			if bucket.Fraction == nil || bucket.Disabled {
				if r.Summary.Current != nil {
					t.Fatal("missing/disabled quota became a percentage")
				}
				continue
			}
			if r.Summary.Current == nil || *r.Summary.Current != *bucket.Fraction || r.Summary.Last == nil || *r.Summary.Last != *bucket.Fraction {
				t.Fatal("quota changed in normalization, storage or analytics")
			}
			_, accountsValue, _ := meter(m.palette(), bucket, 20)
			if fraction(r.Summary.Current) != accountsValue {
				t.Fatal("Accounts and Analytics disagree for the same snapshot")
			}
			if len(r.Chart) != 1 || !r.Chart[0].LastAt.Equal(o.At) || *r.Chart[0].Last != *bucket.Fraction {
				t.Fatal("chart lost the actual value or timestamp")
			}
			chart := quotaChart([]analytics.Report{r}, 51, 11, m.palette())
			y := int((1-*bucket.Fraction)*10 + .5)
			row := []rune(ansi.Strip(chart[y]))
			if row[6+25] != '●' {
				t.Fatal("latest point was not at the actual timestamp and percentage")
			}
		}
	}
}

func TestAnalyticsSnapshotAccuracy(t *testing.T) {
	values := []float64{1, .9, .42, 0, .99996, .00001}
	reset := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	snapshot := agy.Snapshot{FetchedAt: reset.Add(-time.Hour)}
	for gi := range 2 {
		group := agy.Group{ID: fmt.Sprintf("group%d", gi), Name: "Same label"}
		for bi, value := range values {
			group.Buckets = append(group.Buckets, agy.Bucket{ID: fmt.Sprintf("bucket%d", bi), Name: "Same label", Window: "5h", Fraction: &value, Reset: &reset})
		}
		group.Buckets = append(group.Buckets, agy.Bucket{ID: "missing", Name: "Missing"})
		snapshot.Groups = append(snapshot.Groups, group)
	}
	verifyAnalyticsSnapshot(t, snapshot, false)
	if fraction(&values[4]) != ">99.9%" || fraction(&values[5]) != "<0.1%" {
		t.Fatal("rounding falsely claimed full/exhausted quota")
	}
}

func TestAnalyticsBoundaryExtremaAreDisconnected(t *testing.T) {
	m := testManager()
	m.preferences.ASCII = true
	low, high := .1, .9
	for _, reset := range []bool{true, false} {
		r := analytics.Report{From: m.now.Add(-time.Hour), Until: m.now, Chart: []analytics.Bin{{At: m.now, Min: &low, Max: &high, First: &low, Last: &high, Gap: !reset, Reset: reset}}}
		plot := quotaChart([]analytics.Report{r}, 9, 11, m.palette())
		if strings.TrimSpace(ansi.Strip(plot[4])[6:]) != "" {
			t.Fatal("uncertain bin drew a vertical trend through a gap/reset")
		}
		if !strings.Contains(ansi.Strip(plot[9]), "-") || !strings.ContainsAny(ansi.Strip(plot[1]), "Ro") {
			t.Fatal("boundary extrema were discarded")
		}
	}
}

func TestAnalyticsQuotaUsedDoesNotTreatMissingAsZero(t *testing.T) {
	m := testManager()
	r := analytics.Report{From: m.now.Add(-time.Hour), Until: m.now}
	if text := strings.Join(decreaseChart(r, 20, 5, m.palette()), ""); !strings.Contains(text, "Not enough history yet") {
		t.Fatal("missing quota usage was shown as zero")
	}
	zero := 0.0
	r.Summary.ObservedDecreasePP = &zero
	if text := strings.Join(decreaseChart(r, 20, 5, m.palette()), ""); !strings.Contains(text, "No quota decrease detected") {
		t.Fatal("observed zero decrease was shown as missing")
	}
}
