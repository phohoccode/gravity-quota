package dashboard

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
)

var analyticsHelp = []string{
	"Remaining quota",
	"The percentage left in the selected account, model group and quota type. N/A means unavailable or older than 10 minutes.",
	"Quota used",
	"Observed decreases between compatible samples in this range. It is not total usage, tokens, prompts or requests. Unrecorded usage cannot be counted.",
	"Percentage points (pp)",
	"A fall from 80% to 65% is 15 pp. Decreases across gaps, resets and account session changes are excluded.",
	"Estimated time left",
	"An estimate from recent usage, assuming a similar pace. It is not a guarantee; quota may reset first.",
	"Reading the chart",
	"The trend line joins compatible observations without smoothing. The last recorded value uses a dot (o in ASCII); comparison dots use account numbers. Dense columns keep observed lows and highs. Chart positions round to terminal cells; read the numeric quota for precision.",
	"Why are there gaps?",
	"Blank time has no compatible recorded data. Lines stop at recording gaps, missing values, resets and session changes. Missing data is never shown as 0%.",
	"Why does quota rise?",
	"Quota can reset or be replenished. A rise alone does not confirm a reset. R marks a reset boundary or a quota increase; Data Details shows the evidence.",
	"Live and Cached",
	"Live comes from a successful Antigravity refresh. Cached reuses a saved snapshot and adds no sample. Analytics reads saved Live history; its timestamp can differ from Accounts.",
	"Why is there no estimate?",
	"Recent usage needs at least 3 compatible samples over 15 minutes, fresh data and a reasonably steady decrease. Resets, gaps or a flat quota can prevent an estimate.",
	"Filters and actions",
	"Tab / Shift+Tab selects a filter; Left/Right changes it. Keys 1-6 select 1h, 6h, 24h, 7d, 30d, 90d. Enter rereads local history. E exports; S opens History Settings; C clears history after confirmation.",
}

func (m manager) analyticsDetailLines() []string {
	a := m.analytics
	lines := []string{
		"Selection",
		"Account: " + choiceName(historySeries(a.profiles), a.profileID),
		"Model group: " + choiceName(a.groups, a.groupID),
		"Quota type: " + choiceName(a.buckets, a.bucketID),
		"Chart view: " + historyModes[a.mode],
	}
	if a.issue != "" {
		lines = append(lines, "Data status: "+a.issue)
	}
	if a.notice != "" {
		lines = append(lines, a.notice)
	}
	if len(a.reports) == 0 {
		return append(lines, "No history loaded for this selection.")
	}
	r := a.reports[0]
	if a.mode == 2 {
		for i, report := range a.reports {
			lines = append(lines, fmt.Sprintf("%d %s: %s remaining", i+1, report.ProfileName, fraction(report.Summary.Current)))
		}
	}
	stamp := func(at time.Time) string { return at.Local().Format("Jan02 2006 15:04:05 MST") }
	lines = append(lines, "",
		"History coverage",
		"Analysis range: "+stamp(r.From)+" to "+stamp(r.Until),
		fmt.Sprintf("Samples: %d", r.Summary.Count),
		fmt.Sprintf("History coverage: %.1f%% of %s (compatible recorded intervals)", r.Quality.Coverage*100, historyRangeLabels[a.rangeIndex]),
		fmt.Sprintf("Recording gaps: %d | Missing data: %d", r.Quality.Gaps, r.Quality.Missing),
		fmt.Sprintf("Quota resets: %d | Increases without reset data: %d", r.Summary.ResetCount, r.Summary.ReplenishmentCount),
		fmt.Sprintf("Session changes: %d | Quota period changes: %d | Same-time samples: %d", r.Quality.GenerationBoundaries, r.Quality.IncompatibleWindows, r.Quality.DuplicateTimes),
		"Data status: "+m.analyticsHistoryStatus(r),
		"Observed first / last: "+fraction(r.Summary.First)+" / "+fraction(r.Summary.Last),
		"Observed low / high: "+fraction(r.Summary.Lowest)+" / "+fraction(r.Summary.Highest),
		"Net change: "+metric(r.Summary.NetChangePP, " pp"),
		"Quota used: "+metric(r.Summary.ObservedDecreasePP, " pp")+" (observed decrease only)",
		"Average / peak decrease: "+metric(r.Summary.AverageRate, " pp/h")+" / "+metric(r.Summary.PeakRate, " pp/h"),
	)
	if r.Summary.LastObservation != nil {
		lines = append(lines, "Last updated: "+stamp(*r.Summary.LastObservation))
	}
	if r.Summary.LastReset != nil {
		lines = append(lines, "Last quota reset observed: "+stamp(*r.Summary.LastReset))
	}
	if r.Summary.NextReset != nil {
		lines = append(lines, "Next reported reset: "+stamp(*r.Summary.NextReset))
	}
	lines = append(lines, "", "Estimated time left", estimateMessage(r, m.preferences.History.Forecast, m.now),
		"Recent usage: "+metric(r.Forecast.Rate, " pp/h"),
		"Confidence: "+r.Forecast.Confidence,
		"Calculation / unavailable reason: "+r.Forecast.Reason,
		"Uses compatible samples from the last hour. Requires 3+ samples spanning 15+ minutes and data no older than 10 minutes. Estimates are limited to 24 hours.",
		"Quota used sums observed decreases; it does not measure total consumption or token usage.",
	)
	if m.svc.History != nil {
		h := m.svc.History.Health()
		lines = append(lines, fmt.Sprintf("Recording status: %s | Pending: %d | Recordings missed: %d", h.State, h.Pending, h.Missed))
	}
	if r.Quality.Truncated || r.Quality.EventsTruncated {
		lines = append(lines, "Some query results or events were truncated; select a smaller range.")
	}
	lines = append(lines, "", "Recent events (local time)")
	if len(r.Events) == 0 {
		lines = append(lines, "No events in this range.")
	}
	for _, e := range r.Events {
		lines = append(lines, stamp(e.From)+" to "+stamp(e.At)+": "+historyEventLabel(e.Type), "  "+e.Evidence)
	}
	return lines
}

func historySeries(profiles []historyChoice) []seriesChoice {
	choices := make([]seriesChoice, 0, len(profiles))
	for _, p := range profiles {
		choices = append(choices, seriesChoice{p.ID, p.Name})
	}
	return choices
}

func (m manager) analyticsDisclosure(t theme, body area) []string {
	width, height := body.contentWidth(), body.contentHeight()
	title := "Data Details"
	if m.analytics.page == "help" {
		title = "Analytics Help"
	}
	if width < 8 || height < 2 {
		return t.frame(title, []string{"Enlarge terminal."}, body.width, body.height, true)
	}
	lines := m.analyticsDisclosureLines(width)
	capacity := max(1, height-1)
	offset := min(m.analytics.offset, max(0, len(lines)-capacity))
	visible := append([]string{}, lines[offset:min(len(lines), offset+capacity)]...)
	for len(visible) < capacity {
		visible = append(visible, "")
	}
	visible = append(visible, t.muted.Render(fmt.Sprintf("%d-%d of %d | Esc: Analytics", offset+1, min(len(lines), offset+capacity), len(lines))))
	return t.frame(title, visible, body.width, body.height, true)
}

func (m manager) analyticsDisclosureLines(width int) []string {
	content := analyticsHelp
	if m.analytics.page != "help" {
		content = m.analyticsDetailLines()
	}
	var lines []string
	for _, text := range content {
		lines = append(lines, strings.Split(ansi.Wrap(text, max(1, width), ""), "\n")...)
	}
	return lines
}
