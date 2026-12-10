package dashboard

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"gravityquota/internal/agy"
	"gravityquota/internal/analytics"
	"gravityquota/internal/profiles"
)

func TestAnalyticsDisclosureNavigationDuringRefresh(t *testing.T) {
	m := analyticsFixture(testManager())
	m.syncSchedule()
	for _, key := range []string{"d", "?"} {
		m.analytics.loading, m.analytics.generation = true, 7
		pending := m.analytics
		var cmd tea.Cmd
		m, cmd = m.analyticsKey(key)
		if cmd != nil || m.analytics.page == "" || m.panel != analyticsPanel || m.schedule.Active != 0 {
			t.Fatal("local disclosure dispatched work or left Analytics")
		}
		m, _ = m.analyticsKey("down")
		m.analytics.control = 4
		m, _ = m.update(analyticsLoaded{generation: 7, state: pending})
		if m.analytics.page == "" || m.analytics.offset == 0 || m.analytics.control != 4 {
			t.Fatal("refresh replaced navigation made while the query was pending")
		}
		for range 200 {
			m, _ = m.analyticsKey("down")
		}
		end := m.analytics.offset
		m, _ = m.analyticsKey("up")
		if m.analytics.offset != end-1 {
			t.Fatal("scrolling past the end made navigation unresponsive")
		}
		m, cmd = m.analyticsKey("esc")
		if cmd != nil || m.panel != analyticsPanel || m.analytics.page != "" || m.analytics.offset != 0 {
			t.Fatal("Esc did not return to Analytics without a query")
		}
	}
	for _, section := range []string{"Samples:", "History coverage:", "Recording gaps:", "Missing data:", "Quota resets:", "Analysis range:", "Calculation / unavailable reason:"} {
		if !strings.Contains(strings.Join(m.analyticsDetailLines(), "\n"), section) {
			t.Fatal("advanced information missing", section)
		}
	}
}

func TestAnalyticsCompactLayoutsKeepStatusVisible(t *testing.T) {
	for _, plain := range []bool{false, true} {
		for _, size := range []tea.WindowSizeMsg{{Width: 44, Height: 24}, {Width: 62, Height: 24}, {Width: 80, Height: 24}, {Width: 100, Height: 30}, {Width: 120, Height: 40}, {Width: 160, Height: 50}} {
			for mode := range historyModes {
				for _, page := range []string{"", "details", "help"} {
					m := analyticsFixture(testManager())
					m.width, m.height = size.Width, size.Height
					m.preferences.ASCII = plain
					if plain {
						m.renderer.SetColorProfile(termenv.Ascii)
					}
					m.analytics.mode, m.analytics.page = mode, page
					m.analytics.profiles[0].Name = strings.Repeat("Long account ", 16)
					m.analytics.groups[0].Name = strings.Repeat("模型 ", 40)
					m.analytics.buckets[0].Name = strings.Repeat("Quota ", 40)
					m.analytics.notice = "Exported locally: " + strings.Repeat("long directory/", 20) + "history.csv"
					if mode == 2 {
						m.analytics.reports = append(m.analytics.reports, m.analytics.reports[0], m.analytics.reports[0])
						for i := range m.analytics.reports {
							m.analytics.reports[i].ProfileName = strings.Repeat("比較 account ", 16)
						}
					}
					body := m.layout().body
					view := m.analyticsView(m.palette(), body)
					if len(view) > body.height {
						t.Fatalf("body overflow at %dx%d mode %d page %s", size.Width, size.Height, mode, page)
					}
					text := ansi.Strip(strings.Join(view, "\n"))
					if page == "" && !strings.Contains(text, "Last updated:") {
						t.Fatalf("timestamp was clipped at %dx%d mode %d:\n%s", size.Width, size.Height, mode, text)
					}
					for _, line := range strings.Split(m.View(), "\n") {
						if ansi.StringWidth(line) != size.Width {
							t.Fatal("horizontal overflow")
						}
					}
					if plain && strings.Contains(m.View(), "\x1b") {
						t.Fatal("NO_COLOR/ASCII fallback emitted escapes")
					}
					if dir := os.Getenv("GQ_ANALYTICS_PREVIEW_DIR"); dir != "" && page != "" && size.Width == 80 && !plain {
						if err := os.WriteFile(filepath.Join(dir, "analytics-"+page+"-80x24.txt"), []byte(ansi.Strip(m.View())), 0600); err != nil {
							t.Fatal(err)
						}
					}
				}
			}
		}
	}
}

func TestAnalyticsEstimateLanguageAndFreshness(t *testing.T) {
	m := analyticsFixture(testManager())
	base := m.analytics.reports[0]
	for reason, want := range map[string]string{
		"Insufficient data": "Not enough history yet",
		"No observed decrease in the recent compatible window":        "No quota decrease detected",
		"Observed decrease rate is too inconsistent":                  "Usage varies too much to estimate",
		"Latest historical data is not fresh enough":                  "Waiting for fresh data",
		"Provider reset timestamp is in the past; refresh Live quota": "Waiting for fresh data",
	} {
		r := base
		r.Forecast.Reason = reason
		if got := estimateMessage(r, true, m.now); got != want {
			t.Fatalf("%s: %s", reason, got)
		}
	}
	zero := 0.0
	base.Summary.Current = &zero
	if estimateMessage(base, true, m.now) != "Quota exhausted" {
		t.Fatal("zero quota was not exhausted")
	}
	if estimateMessage(base, true, m.now.Add(11*time.Minute)) != "Waiting for fresh data" {
		t.Fatal("stale quota shown as current")
	}
	m.now = m.now.Add(11 * time.Minute)
	text := ansi.Strip(strings.Join(m.analyticsView(m.palette(), m.layout().body), "\n"))
	if !strings.Contains(text, "N/A") || !strings.Contains(text, "Waiting for fresh data") {
		t.Fatal("a cached report stayed fresh without new observations")
	}
}

func TestAnalyticsEmptyStates(t *testing.T) {
	for _, state := range []struct{ name, want string }{{"none", "No history yet"}, {"loading", "Waiting for history"}, {"login", "Sign in again"}, {"offline", "No connection"}, {"waiting", "Waiting for an update"}, {"groups", "No model groups found"}, {"range", "No data in this time range"}} {
		m := analyticsFixture(testManager())
		m.rows = nil
		m.analytics.reports = nil
		switch state.name {
		case "loading":
			m.analytics.loading = true
		case "login":
			m.rows = []profiles.Result{{ID: "p", NeedsLogin: true}}
		case "offline":
			m.rows = []profiles.Result{{ID: "p", Error: agy.ErrNetwork.Error()}}
		case "waiting":
			m.rows = []profiles.Result{{ID: "p"}}
		case "groups":
			m.rows = []profiles.Result{{ID: "p", Snapshot: &agy.Snapshot{}}}
		case "range":
			m.analytics.reports = []analytics.Report{{}}
		}
		got, _ := m.analyticsEmpty()
		if got != state.want {
			t.Fatalf("%s: %s", state.name, got)
		}
	}
}

func TestAnalyticsFilterChangeDropsOldSeries(t *testing.T) {
	for control := range 5 {
		m := analyticsFixture(testManager())
		m.ctx = context.Background()
		m.analytics.control = control
		m, _ = m.analyticsKey("right")
		if len(m.analytics.reports) != 0 || !m.analytics.loading {
			t.Fatal("old report remained visible under new filter labels")
		}
		m.analytics.cancel()
	}
}

func TestAnalyticsRefreshKeepsChartLayout(t *testing.T) {
	for _, width := range []int{62, 80, 100, 120} {
		m := analyticsFixture(testManager())
		m.width, m.height = width, 30
		before := m.analyticsView(m.palette(), m.layout().body)
		m.analytics.loading = true
		after := m.analyticsView(m.palette(), m.layout().body)
		if len(before) != len(after) {
			t.Fatal("refresh moved the Analytics frame")
		}
		for i := range before {
			if strings.Contains(ansi.Strip(before[i]), "Last updated:") != strings.Contains(ansi.Strip(after[i]), "Last updated:") {
				t.Fatal("refresh moved the chart or timestamp")
			}
		}
	}
	// A cached estimate must stop when the provider's stated reset passes.
	m := analyticsFixture(testManager())
	r := m.analytics.reports[0]
	reset, depletion, hours := m.now.Add(time.Minute), m.now.Add(time.Hour), 1.0
	r.Summary.NextReset = &reset
	r.Forecast.At, r.Forecast.Hours = &depletion, &hours
	if estimateMessage(r, true, m.now.Add(2*time.Minute)) != "Waiting for fresh data" {
		t.Fatal("estimate survived a provider reset without fresh data")
	}
}

func TestAnalyticsUnicodeWithoutColor(t *testing.T) {
	m := analyticsFixture(testManager())
	m.width, m.height = 100, 30
	// runManager selects this profile when NO_COLOR is set. Unicode is an
	// independent preference and must remain available with colors disabled.
	m.renderer.SetColorProfile(termenv.Ascii)
	m.preferences.ASCII = false
	for _, page := range []string{"", "help", "details"} {
		m.analytics.page = page
		view := m.View()
		if strings.Contains(view, "\x1b") || !strings.Contains(view, "│") {
			t.Fatal("disabling colors also disabled Unicode or emitted ANSI")
		}
	}
}

func TestAnalyticsComparisonKeepsSparseSelectedAccount(t *testing.T) {
	m := analyticsFixture(testManager())
	m.width, m.height = 120, 34
	other := m.analytics.reports[0]
	other.ProfileName = "Other account"
	m.analytics.reports[0].Summary.Count = 1
	m.analytics.reports[0].Chart = m.analytics.reports[0].Chart[:1]
	m.analytics.reports = append(m.analytics.reports, other)
	m.analytics.mode = 2
	view := ansi.Strip(strings.Join(m.analyticsView(m.palette(), m.layout().body), "\n"))
	if !strings.Contains(view, "Other account") || !strings.Contains(view, "100%") {
		t.Fatal("a sparse selected account hid the comparison chart")
	}
}
