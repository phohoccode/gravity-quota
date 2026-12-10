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
	r := analytics.Report{ProfileID: "p", ProfileName: "Synthetic account", From: m.now.Add(-time.Hour), Until: m.now, Summary: analytics.Summary{Current: &f, Count: 4}, Quality: analytics.Quality{Coverage: .5, Gaps: 1}, Forecast: analytics.Forecast{Reason: "Insufficient data"}}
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
	if !strings.Contains(text, "R") || !strings.Contains(text, "┆") {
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
