package dashboard

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"gravityquota/internal/analytics"
	"gravityquota/internal/history"
)

var historyRanges = []time.Duration{time.Hour, 6 * time.Hour, 24 * time.Hour, 7 * 24 * time.Hour, 30 * 24 * time.Hour, 90 * 24 * time.Hour}
var historyModes = []string{"Remaining quota", "Quota used", "Compare accounts", "Quota resets"}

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
	page                         string // Local disclosure only; never starts a query.
	offset                       int
}
type analyticsLoaded struct {
	generation uint64
	state      analyticsState
	err        error
}
type historyCleared struct{ err error }

func localPanel(p panel) bool {
	return p == aboutPanel || p == actionsMenu || p == analyticsPanel || p == historyClearPrompt || p == settingsPanel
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
	if m.analytics.page != "" {
		switch key {
		case "esc", "d", "D", "?", "f1":
			m.analytics.page, m.analytics.offset = "", 0
		case "up", "k":
			m.analytics.offset = max(0, m.analytics.offset-1)
		case "down", "j":
			m.analytics.offset++
		case "pgup":
			m.analytics.offset = max(0, m.analytics.offset-max(1, m.layout().body.contentHeight()-1))
		case "pgdown":
			m.analytics.offset += max(1, m.layout().body.contentHeight()-1)
		case "home":
			m.analytics.offset = 0
		}
		body := m.layout().body
		m.analytics.offset = min(m.analytics.offset, max(0, len(m.analyticsDisclosureLines(body.contentWidth()))-max(1, body.contentHeight()-1)))
		return m, nil
	}
	switch key {
	case "d", "D":
		m.analytics.page, m.analytics.offset = "details", 0
		return m, nil
	case "?", "f1":
		m.analytics.page, m.analytics.offset = "help", 0
		return m, nil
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
		m.analytics.reports = nil // Never show the old series under new filter labels.
		return m, m.loadAnalytics()
	case "1", "2", "3", "4", "5", "6":
		m.analytics.rangeIndex = int(key[0] - '1')
		m.analytics.reports = nil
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
	return percentage(*v)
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
