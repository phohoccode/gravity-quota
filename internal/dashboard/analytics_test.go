package dashboard

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"gravityquota/internal/analytics"
)

func analyticsFixture(m manager) manager {
	f := .5
	m.panel = analyticsPanel
	m.analytics.profiles = []historyChoice{{"p", "Synthetic account", false}}
	m.analytics.profileID = "p"
	m.analytics.groups = []seriesChoice{{"g", "Models"}}
	m.analytics.buckets = []seriesChoice{{"b", "Weekly"}}
	m.analytics.groupID, m.analytics.bucketID = "g", "b"
	r := analytics.Report{ProfileID: "p", GroupID: "g", BucketID: "b", ProfileName: "Synthetic account", From: m.now.Add(-time.Hour), Until: m.now, Summary: analytics.Summary{Current: &f, Count: 4, LastObservation: &m.now}, Quality: analytics.Quality{Coverage: .5, Gaps: 1}, Forecast: analytics.Forecast{Reason: "Insufficient data"}}
	r.Chart = []analytics.Bin{{At: r.From, Min: &f, Max: &f, Last: &f, Gap: true}, {At: r.Until, Min: &f, Max: &f, Last: &f, Reset: true}}
	r.Decreases = []analytics.DecreaseBin{{At: m.now, PP: 10}}
	r.Events = []analytics.Event{{Type: "observation_gap", From: r.From, At: m.now}}
	m.analytics.reports = []analytics.Report{r}
	return m
}

func TestAnalyticsLayoutsAndCharts(t *testing.T) {
	for _, ascii := range []bool{false, true} {
		for mode := range historyModes {
			for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 100, Height: 30}, {Width: 120, Height: 40}, {Width: 160, Height: 50}, {Width: 32, Height: 12}} {
				m := analyticsFixture(testManager())
				m.analytics.mode = mode
				m.preferences.ASCII = ascii
				if ascii {
					m.renderer.SetColorProfile(termenv.Ascii)
				}
				m, _ = m.update(size)
				view := m.View()
				lines := strings.Split(view, "\n")
				if len(lines) != size.Height {
					t.Fatalf("%dx%d height: %d", size.Width, size.Height, len(lines))
				}
				for _, line := range lines {
					if !utf8.ValidString(line) || ansi.StringWidth(line) != size.Width {
						t.Fatalf("%dx%d width: %q", size.Width, size.Height, line)
					}
				}
				if ascii && strings.Contains(view, "\x1b") {
					t.Fatal("ASCII view emitted ANSI")
				}
				if dir := os.Getenv("GQ_ANALYTICS_PREVIEW_DIR"); dir != "" && size.Width >= 80 && !ascii {
					if err := os.MkdirAll(dir, 0700); err != nil {
						t.Fatal(err)
					}
					name := fmt.Sprintf("analytics-%d-%dx%d.txt", mode, size.Width, size.Height)
					if err := os.WriteFile(filepath.Join(dir, name), []byte(ansi.Strip(view)), 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
	m := analyticsFixture(testManager())
	lines := quotaChart(m.analytics.reports, 30, 6, m.palette())
	text := ansi.Strip(strings.Join(lines, "\n"))
	if !strings.Contains(text, "R") || strings.Contains(text, "┆") {
		t.Fatal("gap/reset evidence lost", text)
	}
}

func TestAnalyticsNavigationCancellationAndNoDispatch(t *testing.T) {
	m := analyticsFixture(testManager())
	m.syncSchedule()
	ctx, cancel := context.WithCancel(context.Background())
	m.analytics.cancel = cancel
	m.analytics.generation = 10
	for _, key := range []tea.KeyMsg{{Type: tea.KeyTab}, {Type: tea.KeyShiftTab}} {
		model, cmd := m.Update(key)
		m = model.(manager)
		if cmd != nil || m.schedule.Active != 0 {
			t.Fatal("local focus dispatched provider")
		}
	}
	model, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = model.(manager)
	if ctx.Err() == nil || cmd != nil || m.panel != accounts || m.schedule.Active != 0 {
		t.Fatal("analytics cancellation changed provider schedule")
	}
	m, _ = m.update(analyticsLoaded{generation: 10, state: analyticsState{issue: "obsolete"}})
	if m.analytics.issue == "obsolete" {
		t.Fatal("canceled query overwrote newer state")
	}
	m, _ = m.update(analyticsLoaded{generation: m.analytics.generation, err: errors.New("private database detail\x1b]52;c;payload\a")})
	if strings.Contains(m.analytics.issue, "private") || strings.ContainsAny(m.analytics.issue, "\x1b\a") {
		t.Fatal("raw database error reached UI")
	}
	choices := []seriesChoice{{"01234567aaaa", "same"}, {"89abcdefbbbb", "same"}}
	disambiguateSeries(choices)
	if choices[0].Name == choices[1].Name {
		t.Fatal("duplicate selectors ambiguous")
	}
}

func BenchmarkAnalyticsView(b *testing.B) {
	for mode := range historyModes {
		b.Run(fmt.Sprint(mode), func(b *testing.B) {
			m := analyticsFixture(testManager())
			m.width, m.height = 120, 40
			m.analytics.mode = mode
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				_ = m.View()
			}
		})
	}
}

func TestAnalyticsSparseHistoryReadable(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 120, Height: 34}} {
		m := analyticsFixture(testManager())
		m.preferences.History.Forecast = true
		m.analytics.rangeIndex = 2
		m.analytics.groups[0].Name = "Claude and GPT models"
		m.analytics.buckets[0].Name = "Five Hour Limit Remaining 5h"
		one, zero := 1.0, 0.0
		r := &m.analytics.reports[0]
		r.From = m.now.Add(-24 * time.Hour)
		r.Summary = analytics.Summary{Current: &one, First: &one, Last: &one, Lowest: &one, Highest: &one, ObservedDecreasePP: &zero, Count: 2, LastObservation: &m.now}
		r.Quality = analytics.Quality{Coverage: .001, Gaps: 1}
		r.Chart = []analytics.Bin{{At: m.now, First: &one, Last: &one, Min: &one, Max: &one}}
		m, _ = m.update(size)
		plain := ansi.Strip(m.View())
		for _, text := range []string{"> Account:", "Range: 24h", "Not enough history yet", "Remaining quota", "Quota used", "Resets in", "100.0%", "Last updated:"} {
			if !strings.Contains(plain, text) {
				t.Fatalf("missing sparse history explanation %q at %dx%d:\n%s", text, size.Width, size.Height, plain)
			}
		}
		if strings.Contains(plain, "Remaining quota (%)") || strings.Contains(plain, "24h0m0s") || strings.Contains(plain, "History coverage") || strings.Contains(plain, "Forecast needs") {
			t.Fatal("sparse history still renders an empty full-range chart")
		}
		frame := m.analyticsView(m.palette(), m.layout().body)
		if len(frame) > 19 {
			t.Fatalf("sparse panel wastes vertical space: %d lines", len(frame))
		}
		if dir := os.Getenv("GQ_ANALYTICS_PREVIEW_DIR"); dir != "" {
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("analytics-sparse-%dx%d.txt", size.Width, size.Height)), []byte(plain), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestAnalyticsChartGuidesRespectBoundaries(t *testing.T) {
	m := testManager()
	m.preferences.ASCII = true
	value := .5
	from := m.now.Add(-time.Hour)
	for _, boundary := range []string{"none", "gap", "reset", "missing"} {
		t.Run(boundary, func(t *testing.T) {
			r := analytics.Report{From: from, Until: m.now, Chart: []analytics.Bin{{At: from, First: &value, Last: &value, Min: &value, Max: &value}, {At: m.now, First: &value, Last: &value, Min: &value, Max: &value}}}
			switch boundary {
			case "gap":
				r.Chart[1].Gap = true
			case "reset":
				r.Chart[1].Reset = true
			case "missing":
				r.Chart[0].Last = nil
			}
			lines := quotaChart([]analytics.Report{r}, 20, 5, m.palette())
			middle := ansi.Strip(lines[2])
			if boundary == "none" && !strings.Contains(middle, "-----") {
				t.Fatal("compatible samples have no guide", middle)
			}
			if boundary != "none" && strings.Contains(middle, "-----") {
				t.Fatal("chart connected across uncertain data", middle)
			}
			for _, line := range lines {
				if ansi.StringWidth(line) != 26 {
					t.Fatalf("plot axis width changed: %q", line)
				}
			}
			if !strings.Contains(ansi.Strip(lines[0]), "100%") || !strings.Contains(ansi.Strip(lines[2]), "50%") || !strings.Contains(ansi.Strip(lines[4]), "0%") {
				t.Fatal("percent axis is not readable")
			}
		})
	}
}

func TestAnalyticsDensePreview(t *testing.T) {
	m := analyticsFixture(testManager())
	m.preferences.History.Forecast = true
	m.analytics.groups[0].Name = "Models"
	m.analytics.buckets[0].Name = "Five hour quota"
	r := &m.analytics.reports[0]
	first, last, drop, hours := .95, .45, 50.0, .72
	depletion := m.now.Add(43 * time.Minute)
	r.Summary = analytics.Summary{Current: &last, First: &first, Last: &last, Lowest: &last, Highest: &first, ObservedDecreasePP: &drop, Count: 7, LastObservation: &m.now}
	r.Quality = analytics.Quality{Coverage: .8}
	r.Forecast = analytics.Forecast{At: &depletion, Hours: &hours, Confidence: "low"}
	r.Chart = nil
	for i, value := range []float64{.95, .9, .8, .74, .65, .53, .45} {
		r.Chart = append(r.Chart, analytics.Bin{At: m.now.Add(time.Duration(-48+i*8) * time.Minute), First: &value, Last: &value, Min: &value, Max: &value})
	}
	m, _ = m.update(tea.WindowSizeMsg{Width: 120, Height: 34})
	plain := ansi.Strip(m.View())
	for _, text := range []string{"100%", "0%", "Remaining quota", "Quota used", "50.0 pp", "Estimated time left: about 43m", "Last updated:"} {
		if !strings.Contains(plain, text) {
			t.Fatalf("dense chart lost %q", text)
		}
	}
	if dir := os.Getenv("GQ_ANALYTICS_PREVIEW_DIR"); dir != "" {
		if err := os.WriteFile(filepath.Join(dir, "analytics-dense-120x34.txt"), []byte(plain), 0600); err != nil {
			t.Fatal(err)
		}
	}
}
