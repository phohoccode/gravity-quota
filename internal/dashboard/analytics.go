package dashboard

import (
	"context"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"gravityquota/internal/analytics"
	"gravityquota/internal/history"
)

var historyRanges = []time.Duration{time.Hour, 6 * time.Hour, 24 * time.Hour, 7 * 24 * time.Hour, 30 * 24 * time.Hour, 90 * 24 * time.Hour}
var historyModes = []string{"Remaining quota", "Observed decrease", "Account comparison", "Reset timeline"}

type historyChoice struct {
	ID, Name string
	Archived bool
}
type seriesChoice struct{ ID, Name string }
type analyticsState struct {
	profileID, groupID, bucketID string
	profiles                     []historyChoice
	groups, buckets              []seriesChoice
	rangeIndex, control, mode    int
	loading                      bool
	issue, notice                string
	reports                      []analytics.Report
	generation                   uint64
	cancel                       context.CancelFunc
	lastWritten                  uint64
	stats                        *history.Statistics
}
type analyticsLoaded struct {
	generation uint64
	state      analyticsState
	err        error
}
type historyCleared struct{ err error }

func localPanel(p panel) bool {
	return p == aboutPanel || p == analyticsPanel || p == historyClearPrompt || p == settingsPanel
}

func (m manager) openAnalytics() (manager, tea.Cmd) {
	m.panel = analyticsPanel
	if m.analytics.profileID == "" {
		if row, ok := m.account(); ok {
			m.analytics.profileID = resultID(row)
		}
		i := slices.Index(historyRanges, m.preferences.History.DefaultRange)
		if i < 0 {
			i = 2
		}
		m.analytics.rangeIndex = i
	}
	return m, m.loadAnalytics()
}
func (m *manager) loadAnalytics() tea.Cmd {
	if m.analytics.cancel != nil {
		m.analytics.cancel()
	}
	parent := m.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 8*time.Second)
	m.analytics.cancel = cancel
	m.analytics.generation++
	m.analytics.loading = true
	m.analytics.issue = ""
	state := m.analytics
	generation := state.generation
	svc := m.svc
	rows := slices.Clone(m.rows)
	now := m.now
	if now.IsZero() {
		now = time.Now()
	}
	settings := m.preferences.History
	if svc.History != nil {
		m.analytics.lastWritten = svc.History.Health().Written
		state.lastWritten = m.analytics.lastWritten
	}
	return func() tea.Msg {
		defer cancel()
		fail := func(err error) tea.Msg { return analyticsLoaded{generation: generation, err: err} }
		if svc.History == nil {
			return fail(fmt.Errorf("history is unavailable until local storage setup completes"))
		}
		repo, err := svc.History.Repository(ctx)
		if err != nil {
			return fail(fmt.Errorf("history database unavailable; Live Dashboard remains usable"))
		}
		profiles, err := repo.ProfileCatalog(ctx)
		if err != nil {
			return fail(err)
		}
		names := map[string]historyChoice{}
		for _, p := range profiles {
			names[p.ID] = historyChoice{p.ID, p.Name, p.Archived}
		}
		for _, r := range rows {
			names[resultID(r)] = historyChoice{resultID(r), r.Name, false}
		}
		state.profiles = nil
		for _, p := range names {
			state.profiles = append(state.profiles, p)
		}
		sort.Slice(state.profiles, func(i, j int) bool { return state.profiles[i].Name < state.profiles[j].Name })
		if _, ok := names[state.profileID]; !ok && len(state.profiles) > 0 {
			state.profileID = state.profiles[0].ID
		}
		state.reports = nil
		state.groups = nil
		state.buckets = nil
		state.issue = ""
		if state.profileID == "" {
			return analyticsLoaded{generation: generation, state: state}
		}
		series, err := repo.Series(ctx, state.profileID)
		if err != nil {
			return fail(err)
		}
		groupNames := map[string]string{}
		for _, s := range series {
			groupNames[s.GroupID] = s.Group
		}
		for id, name := range groupNames {
			state.groups = append(state.groups, seriesChoice{id, name})
		}
		disambiguateSeries(state.groups)
		sort.Slice(state.groups, func(i, j int) bool {
			return state.groups[i].Name+state.groups[i].ID < state.groups[j].Name+state.groups[j].ID
		})
		if _, ok := groupNames[state.groupID]; !ok {
			state.groupID = ""
			if len(state.groups) > 0 {
				state.groupID = state.groups[0].ID
			}
		}
		bucketNames := map[string]string{}
		for _, s := range series {
			if s.GroupID == state.groupID {
				bucketNames[s.BucketID] = s.Bucket + " " + s.Window
			}
		}
		for id, name := range bucketNames {
			state.buckets = append(state.buckets, seriesChoice{id, strings.TrimSpace(name)})
		}
		disambiguateSeries(state.buckets)
		sort.Slice(state.buckets, func(i, j int) bool {
			return state.buckets[i].Name+state.buckets[i].ID < state.buckets[j].Name+state.buckets[j].ID
		})
		if _, ok := bucketNames[state.bucketID]; !ok {
			state.bucketID = ""
			if len(state.buckets) > 0 {
				state.bucketID = state.buckets[0].ID
			}
		}
		if state.groupID == "" || state.bucketID == "" {
			return analyticsLoaded{generation: generation, state: state}
		}
		filter := history.Filter{ProfileID: state.profileID, GroupID: state.groupID, BucketID: state.bucketID, From: now.Add(-historyRanges[state.rangeIndex]), Until: now}
		report, err := analytics.Analyze(ctx, repo, filter, analytics.Options{Forecast: settings.Forecast, Now: now})
		if err != nil {
			return fail(err)
		}
		state.reports = append(state.reports, report)
		if state.mode == 2 {
			for _, p := range state.profiles {
				if len(state.reports) >= 3 {
					break
				}
				if p.ID == state.profileID {
					continue
				}
				filter.ProfileID = p.ID
				report, err := analytics.Analyze(ctx, repo, filter, analytics.Options{Forecast: false, Now: now})
				if err != nil {
					return fail(err)
				}
				if report.Summary.Count > 0 {
					state.reports = append(state.reports, report)
				}
			}
		}
		return analyticsLoaded{generation: generation, state: state}
	}
}
func disambiguateSeries(choices []seriesChoice) {
	counts := map[string]int{}
	for _, c := range choices {
		counts[c.Name]++
	}
	for i := range choices {
		if counts[choices[i].Name] > 1 {
			choices[i].Name += " [" + choices[i].ID[:min(8, len(choices[i].ID))] + "]"
		}
	}
}
func cycleChoice(choices []seriesChoice, current string, step int) string {
	if len(choices) == 0 {
		return ""
	}
	i := 0
	for j, c := range choices {
		if c.ID == current {
			i = j
			break
		}
	}
	return choices[(i+step+len(choices))%len(choices)].ID
}
func (m manager) analyticsKey(key string) (manager, tea.Cmd) {
	switch key {
	case "esc":
		if m.analytics.cancel != nil {
			m.analytics.cancel()
		}
		m.analytics.generation++
		m.analytics.loading = false
		m.panel = accounts
		return m, nil
	case "tab":
		m.analytics.control = (m.analytics.control + 1) % 5
		return m, nil
	case "shift+tab":
		m.analytics.control = (m.analytics.control + 4) % 5
		return m, nil
	case "left", "right":
		step := 1
		if key == "left" {
			step = -1
		}
		switch m.analytics.control {
		case 0:
			choices := []seriesChoice{}
			for _, p := range m.analytics.profiles {
				choices = append(choices, seriesChoice{p.ID, p.Name})
			}
			m.analytics.profileID = cycleChoice(choices, m.analytics.profileID, step)
			m.analytics.groupID = ""
			m.analytics.bucketID = ""
		case 1:
			m.analytics.groupID = cycleChoice(m.analytics.groups, m.analytics.groupID, step)
			m.analytics.bucketID = ""
		case 2:
			m.analytics.bucketID = cycleChoice(m.analytics.buckets, m.analytics.bucketID, step)
		case 3:
			m.analytics.rangeIndex = (m.analytics.rangeIndex + step + len(historyRanges)) % len(historyRanges)
		case 4:
			m.analytics.mode = (m.analytics.mode + step + len(historyModes)) % len(historyModes)
		}
		return m, m.loadAnalytics()
	case "1", "2", "3", "4", "5", "6":
		m.analytics.rangeIndex = int(key[0] - '1')
		return m, m.loadAnalytics()
	case "s":
		m.panel, m.draft, m.settingIndex = settingsPanel, m.preferences, 5
		return m, m.loadHistoryStats()
	case "c":
		return m.beginConfirmation(historyClearPrompt, "Clear history")
	case "e":
		return m, m.exportSelectedHistory()
	case "enter":
		return m, m.loadAnalytics()
	}
	return m, nil
}
func fraction(v *float64) string {
	if v == nil {
		return "N/A"
	}
	return fmt.Sprintf("%.1f%%", *v*100)
}
func metric(v *float64, suffix string) string {
	if v == nil {
		return "N/A"
	}
	return fmt.Sprintf("%.1f%s", *v, suffix)
}
func choiceName(choices []seriesChoice, id string) string {
	for _, c := range choices {
		if c.ID == id {
			return c.Name
		}
	}
	return "N/A"
}
func (m manager) analyticsView(t theme, body area) []string {
	a := m.analytics
	width := body.contentWidth()
	height := body.contentHeight()
	selected := "N/A"
	for _, p := range a.profiles {
		if p.ID == a.profileID {
			selected = p.Name
			if p.Archived {
				selected += " (archived)"
			}
		}
	}
	control := func(index int, s string) string {
		if a.control == index {
			return t.info.Bold(true).Render("[" + s + "]")
		}
		return t.muted.Render(s)
	}
	lines := []string{control(0, "Account: "+selected), splitLine(control(1, "Group: "+choiceName(a.groups, a.groupID)), control(2, "Bucket: "+choiceName(a.buckets, a.bucketID)), width, "..."), splitLine(control(3, "Range: "+historyRanges[a.rangeIndex].String()), control(4, historyModes[a.mode]), width, "...")}
	if a.issue != "" {
		lines = append(lines, "", t.warning.Render(a.issue), t.muted.Render("Live quota monitoring continues independently."))
		return t.frame("Analytics", lines, body.width, body.height, true)
	}
	if len(a.reports) == 0 {
		message := "No historical observations in this range."
		if a.loading {
			message = "Loading local history..."
		}
		lines = append(lines, "", t.muted.Render(message), t.text.Render("History records validated Live refreshes only."))
		if m.svc.History != nil && !m.svc.History.Enabled() {
			lines = append(lines, t.warning.Render("Collection disabled. S opens Settings."))
		}
		return t.frame("Analytics", lines, body.width, body.height, true)
	}
	r := a.reports[0]
	lines = append(lines, t.text.Render(fmt.Sprintf("Remaining %s   Decrease %s   %d observations", fraction(r.Summary.Current), metric(r.Summary.ObservedDecreasePP, " pp"), r.Summary.Count)))
	chartHeight := max(3, min(12, height-10))
	plotWidth := max(4, width-6)
	if a.mode == 3 {
		lines = append(lines, t.strong.Render("Observed event intervals (not exact reset times)"))
		if len(r.Events) == 0 {
			lines = append(lines, t.muted.Render("No event evidence in the selected observations."))
		}
		start := max(0, len(r.Events)-max(1, height-7))
		for _, e := range r.Events[start:] {
			lines = append(lines, fit(e.From.Local().Format("Jan02 15:04")+" - "+e.At.Local().Format("15:04")+"  "+e.Type, width, "..."))
		}
	} else if a.mode == 1 {
		lines = append(lines, t.muted.Render("Observed decrease (pp; assigned to interval end)"))
		lines = append(lines, decreaseChart(r, plotWidth, chartHeight, t)...)
	} else {
		lines = append(lines, t.muted.Render("Remaining quota (%) — observations; gaps not interpolated"))
		lines = append(lines, quotaChart(a.reports, plotWidth, chartHeight, t)...)
	}
	lines = append(lines, splitLine(r.From.Local().Format("Jan02 15:04"), r.Until.Local().Format("Jan02 15:04"), width, "..."))
	if a.mode == 2 {
		for i, report := range a.reports {
			lines = append(lines, fit(fmt.Sprintf("%d %s: %s (separate entitlement)", i+1, report.ProfileName, fraction(report.Summary.Current)), width, "..."))
		}
	}
	forecast := "Estimate: Insufficient data"
	if r.Forecast.At != nil {
		forecast = fmt.Sprintf("Estimated depletion ~%.1fh (%s confidence)", *r.Forecast.Hours, r.Forecast.Confidence)
		if r.Forecast.ResetBeforeDepletion {
			forecast = "Provider reset precedes estimated depletion; not a guarantee"
		}
	} else if !m.preferences.History.Forecast {
		forecast = "Forecast disabled"
	}
	lines = append(lines, t.muted.Render(fit(forecast, width, "...")))
	lines = append(lines, t.muted.Render(fmt.Sprintf("Coverage %.1f%%   Gaps %d   Missing %d   Resets %d", r.Quality.Coverage*100, r.Quality.Gaps, r.Quality.Missing, r.Summary.ResetCount)))
	if height >= 22 {
		lines = append(lines, fmt.Sprintf("First %s  Low %s  High %s  Net %s", fraction(r.Summary.First), fraction(r.Summary.Lowest), fraction(r.Summary.Highest), metric(r.Summary.NetChangePP, " pp")), fmt.Sprintf("Rate %s  Peak %s", metric(r.Summary.AverageRate, " pp/h"), metric(r.Summary.PeakRate, " pp/h")), t.muted.Render("Estimates assume recent decreases continue; not token usage."))
	}
	if a.loading {
		lines = append(lines, t.muted.Render("Updating local history..."))
	}
	if a.notice != "" {
		lines = append(lines, t.success.Render(fit(a.notice, width, "...")))
	}
	if m.svc.History != nil {
		h := m.svc.History.Health()
		if h.State == "degraded" {
			lines = append(lines, t.warning.Render(fmt.Sprintf("History degraded: %d observation(s) missed", h.Missed)))
		}
	}
	return t.frame("Analytics", lines, body.width, body.height, true)
}

func quotaChart(reports []analytics.Report, width, height int, t theme) []string {
	cells := make([][]string, height)
	for y := range cells {
		cells[y] = make([]string, width)
		for x := range cells[y] {
			cells[y][x] = " "
		}
	}
	put := func(x, y int, glyph string) {
		if x >= 0 && x < width && y >= 0 && y < height {
			cells[y][x] = glyph
		}
	}
	for series, r := range reports {
		span := r.Until.Sub(r.From)
		if span <= 0 {
			continue
		}
		for _, bin := range r.Chart {
			x := int(float64(bin.At.Sub(r.From)) / float64(span) * float64(width))
			x = max(0, min(width-1, x))
			if bin.Gap {
				for y := range height {
					put(x, y, t.glyph("┆", ":"))
				}
			}
			if bin.Min == nil || bin.Max == nil {
				continue
			}
			y1 := int(math.Round((1 - *bin.Max) * float64(height-1)))
			y2 := int(math.Round((1 - *bin.Min) * float64(height-1)))
			for y := y1; y <= y2; y++ {
				put(x, y, t.glyph("│", "|"))
			}
			glyph := t.glyph("●", "*")
			if len(reports) > 1 {
				glyph = fmt.Sprint(series + 1)
			}
			if bin.Reset {
				glyph = "R"
			}
			if bin.Last != nil {
				put(x, int(math.Round((1-*bin.Last)*float64(height-1))), glyph)
			}
		}
	}
	lines := []string{}
	for y, row := range cells {
		label := "    "
		if y == 0 {
			label = "100 "
		} else if y == height-1 {
			label = "  0 "
		}
		lines = append(lines, t.muted.Render(label)+t.info.Render(strings.Join(row, "")))
	}
	return lines
}
func decreaseChart(r analytics.Report, width, height int, t theme) []string {
	maximum := 0.0
	for _, bin := range r.Decreases {
		maximum = max(maximum, bin.PP)
	}
	if maximum == 0 {
		return []string{t.muted.Render("No observed decreases in compatible intervals.")}
	}
	values := make([]float64, width)
	span := r.Until.Sub(r.From)
	for _, bin := range r.Decreases {
		x := int(float64(bin.At.Sub(r.From)) / float64(span) * float64(width))
		x = max(0, min(width-1, x))
		values[x] += bin.PP
	}
	maximum = 0
	for _, v := range values {
		maximum = max(maximum, v)
	}
	var lines []string
	for y := range height {
		var b strings.Builder
		for _, v := range values {
			if v > 0 && float64(height-y) <= v/maximum*float64(height) {
				b.WriteString(t.glyph("█", "#"))
			} else {
				b.WriteByte(' ')
			}
		}
		label := "    "
		if y == 0 {
			label = fmt.Sprintf("%3.0f ", maximum)
		} else if y == height-1 {
			label = "  0 "
		}
		lines = append(lines, t.muted.Render(label)+t.info.Render(b.String()))
	}
	return lines
}
