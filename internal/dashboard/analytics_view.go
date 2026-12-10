package dashboard

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"gravityquota/internal/agy"
	"gravityquota/internal/analytics"
)

var historyRangeLabels = []string{"1h", "6h", "24h", "7d", "30d", "90d"}

func (m manager) analyticsView(t theme, body area) []string {
	a := m.analytics
	width, height := body.contentWidth(), body.contentHeight()
	frame := func(title string, lines []string) []string {
		return t.frame(title, lines, body.width, min(body.height, len(lines)+2), true)
	}
	if a.page != "" {
		return m.analyticsDisclosure(t, body)
	}
	if width < 40 || height < 12 {
		return frame("Analytics", []string{"More room is needed for the chart.", "D: Data Details   ?: Help"})
	}
	lines := m.analyticsFilters(t, width)
	empty := func(title, message string) []string {
		content := append(lines, "", t.strong.Render(title))
		content = append(content, strings.Split(ansi.Wrap(message, width, ""), "\n")...)
		if a.notice != "" {
			content = append(content, strings.Split(ansi.Wrap(a.notice, width, ""), "\n")...)
		}
		return frame("Analytics", content)
	}
	if a.issue != "" {
		return empty("History unavailable", a.issue+" Press Enter to retry.")
	}
	if len(a.reports) == 0 || a.reports[0].Summary.Count == 0 {
		title, message := m.analyticsEmpty()
		return empty(title, message)
	}
	r := a.reports[0]
	current := r.Summary.Current
	if !historyFresh(r, m.now) {
		current = nil
	}
	_, reset := resetValues(r.Summary.NextReset, m.now, "Unknown")
	column := (width - 4) / 3
	labels := []string{"Remaining quota", "Quota used", "Resets in"}
	values := []string{fraction(current), metric(r.Summary.ObservedDecreasePP, " pp"), reset}
	var headings, metrics []string
	for i := range labels {
		headings = append(headings, pad(t.muted.Render(fit(labels[i], column, "...")), column))
		ink := t.strong
		if i == 0 {
			ink = t.info.Bold(true)
		}
		metrics = append(metrics, pad(ink.Render(fit(values[i], column, "...")), column))
	}
	if height >= 14 {
		lines = append(lines, "")
	}
	lines = append(lines, strings.Join(headings, "  "), strings.Join(metrics, "  "))
	// Reserve stable space for the estimate, timestamp and operation notice.
	tail := []string{t.secondary.Render(estimateMessage(r, m.preferences.History.Forecast, m.now))}
	updated := "Last updated: unknown"
	if r.Summary.LastObservation != nil {
		updated = "Last updated: " + r.Summary.LastObservation.Local().Format("Jan02 15:04:05")
	}
	status := m.analyticsHistoryStatus(r)
	if a.loading {
		status = "Updating local history..."
	}
	if width < 64 {
		tail = append(tail, t.muted.Render(updated), t.muted.Render(status))
	} else {
		tail = append(tail, t.muted.Render(updated+" | "+status))
	}
	notice := a.notice
	if strings.HasPrefix(notice, "Exported locally: ") {
		notice = "CSV exported locally (D: file path)."
	}
	if notice != "" {
		tail = append(tail, strings.Split(ansi.Wrap(notice, width, ""), "\n")...)
	}
	for i := range tail {
		// Estimates wrap as needed, even in narrow terminals.
		tail[i] = ansi.Wrap(tail[i], width, "")
	}
	tail = strings.Split(strings.Join(tail, "\n"), "\n")
	plotWidth := max(1, width-6)
	if height >= 14 {
		lines = append(lines, "")
	}
	chartHeight := max(1, min(15, height-len(lines)-len(tail)-3))
	if chartHeight >= 4 && chartHeight%2 == 0 {
		chartHeight-- // Put the 50% tick on an exact row.
	}
	switch {
	case a.mode == 3:
		lines = append(lines, t.strong.Render("Quota resets and recording gaps"))
		if len(r.Events) == 0 {
			lines = append(lines, t.muted.Render("No events in this range."))
		}
		capacity := max(0, height-len(lines)-len(tail))
		for _, e := range r.Events[max(0, len(r.Events)-capacity):] {
			lines = append(lines, fit(e.From.Local().Format("Jan02 15:04")+" - "+e.At.Local().Format("15:04")+"  "+historyEventLabel(e.Type), width, "..."))
		}
	case (r.Summary.Count < 2 || len(r.Chart) < 2) && a.mode != 2:
		lines = append(lines, t.muted.Render("A trend appears as more samples arrive."))
	case chartHeight < 3:
		lines = append(lines, t.muted.Render("More room is needed for the chart."))
	case a.mode == 1:
		lines = append(lines, t.strong.Render("Quota used (pp)"))
		chart := decreaseChart(r, plotWidth, chartHeight, t)
		lines = append(lines, chart...)
		lines = append(lines, chartTimeAxis(r.From, r.Until, plotWidth))
	default:
		lines = append(lines, t.strong.Render("Remaining quota (%)"))
		if a.mode == 2 {
			var legend []string
			room := max(1, (width-2*(len(a.reports)-1))/len(a.reports))
			for i, report := range a.reports {
				legend = append(legend, analyticsSeriesInk(t, i).Render(pad(fit(fmt.Sprintf("%d %s", i+1, report.ProfileName), room, "..."), room)))
			}
			lines = append(lines, strings.Join(legend, "  "))
			chartHeight = min(chartHeight, height-len(lines)-len(tail)-2)
			if chartHeight < 3 {
				lines = append(lines, t.muted.Render("More room is needed for comparison."))
				break
			}
			if chartHeight >= 4 && chartHeight%2 == 0 {
				chartHeight--
			}
		}
		lines = append(lines, quotaChart(a.reports, plotWidth, chartHeight, t)...)
		lines = append(lines, chartTimeAxis(r.From, r.Until, plotWidth))
	}
	lines = append(lines, tail...)
	return frame("Analytics", lines)
}

func (m manager) analyticsFilters(t theme, width int) []string {
	a := m.analytics
	account := "None"
	for _, p := range a.profiles {
		if p.ID == a.profileID {
			account = p.Name
			if p.Archived {
				account += " (archived)"
			}
		}
	}
	names := []string{"Account: " + account, "Model group: " + choiceName(a.groups, a.groupID), "Quota type: " + choiceName(a.buckets, a.bucketID), "Range: " + historyRangeLabels[a.rangeIndex], "View: " + historyModes[a.mode]}
	control := func(index, room int) string {
		mark, ink := "  ", t.secondary
		if a.control == index {
			mark, ink = "> ", t.selected
		}
		return ink.Render(pad(fit(mark+names[index], room, "..."), room))
	}
	if width >= 100 {
		col := (width - 4) / 3
		return []string{control(0, col) + "  " + control(1, col) + "  " + control(2, width-2*col-4),
			control(3, 20) + "  " + control(4, width-22)}
	}
	col := (width - 2) / 2
	return []string{control(0, col) + "  " + control(1, width-col-2), control(2, width),
		control(3, 16) + "  " + control(4, width-18)}
}

func historyFresh(r analytics.Report, now time.Time) bool {
	return r.Summary.LastObservation != nil && !now.Before(*r.Summary.LastObservation) && now.Sub(*r.Summary.LastObservation) <= 10*time.Minute
}

func estimateMessage(r analytics.Report, enabled bool, now time.Time) string {
	switch {
	case !enabled:
		return "Estimated time left: disabled in Settings"
	case !historyFresh(r, now):
		return "Waiting for fresh data"
	case r.Summary.NextReset != nil && !r.Summary.NextReset.After(now):
		return "Waiting for fresh data"
	case r.Summary.Current != nil && *r.Summary.Current == 0:
		return "Quota exhausted"
	case r.Forecast.At != nil && r.Forecast.Hours != nil && !r.Forecast.At.Before(now):
		if r.Forecast.ResetBeforeDepletion {
			return "Quota may reset before running out"
		}
		return "Estimated time left: about " + estimateDuration(r.Forecast.At.Sub(now))
	}
	switch r.Forecast.Reason {
	case "No observed decrease in the recent compatible window":
		return "No quota decrease detected"
	case "Observed decrease rate is too inconsistent":
		return "Usage varies too much to estimate"
	case "Latest historical data is not fresh enough", "Provider reset timestamp is in the past; refresh Live quota", "Estimate would already be in the past":
		return "Waiting for fresh data"
	case "Quota bucket is disabled":
		return "This quota type is unavailable"
	case "Estimated depletion is outside the supported 24-hour horizon":
		return "No estimate within the next 24 hours"
	default:
		return "Not enough history yet"
	}
}

func estimateDuration(d time.Duration) string {
	minutes := max(1, int(math.Ceil(d.Minutes())))
	if minutes < 60 {
		return fmt.Sprintf("%dm", minutes)
	}
	return fmt.Sprintf("%dh %02dm", minutes/60, minutes%60)
}

func historyEventLabel(kind string) string {
	switch kind {
	case "observed_reset_transition":
		return "Quota reset"
	case "reset_boundary_unknown":
		return "Reset time changed"
	case "inferred_replenishment", "unexpected_quota_increase":
		return "Quota increased"
	case "observation_gap":
		return "Recording gap"
	case "identity_generation_boundary":
		return "Account session changed"
	case "quota_window_changed":
		return "Quota period changed"
	case "ambiguous_same_timestamp":
		return "Samples share a timestamp"
	default:
		return "Data boundary"
	}
}

func (m manager) analyticsEmpty() (string, string) {
	if m.analytics.loading {
		return "Waiting for history", "Loading local history..."
	}
	for _, row := range m.rows {
		if resultID(row) != m.analytics.profileID {
			continue
		}
		switch {
		case row.NeedsLogin:
			return "Sign in again", "Return to Accounts and sign in to resume quota updates."
		case row.Error == agy.ErrNetwork.Error():
			return "No connection", "Saved history remains available. New samples resume when the connection returns."
		case row.Error != "":
			return "Waiting for an update", "Quota could not be refreshed. Return to Accounts to retry."
		case row.Snapshot != nil && len(row.Snapshot.Groups) == 0:
			return "No model groups found", "Antigravity has not reported a model group for this account."
		case row.Snapshot == nil:
			return "Waiting for an update", "History will appear after a successful Live refresh."
		}
	}
	if len(m.analytics.groups) > 0 && len(m.analytics.reports) > 0 {
		return "No data in this time range", "Choose a wider range with Left/Right or keys 1-6."
	}
	if m.svc.History != nil && !m.svc.History.Enabled() {
		return "No history yet", "History collection is off. Press S to open History Settings."
	}
	return "No history yet", "Quota history will appear automatically as new data is collected."
}

func (m manager) analyticsHistoryStatus(r analytics.Report) string {
	for _, row := range m.rows {
		if resultID(row) == m.analytics.profileID {
			if row.NeedsLogin {
				return "Sign in again"
			}
			if row.Error == agy.ErrNetwork.Error() {
				return "Offline; saved history"
			}
			if row.Error != "" {
				return "Update unavailable"
			}
		}
	}
	if m.svc.History != nil {
		if !m.svc.History.Enabled() {
			return "Recording off"
		}
		if m.svc.History.Health().Missed > 0 {
			return "Recording incomplete (D)"
		}
	}
	if !historyFresh(r, m.now) {
		return "Waiting for fresh data"
	}
	if r.Quality.Gaps > 0 || r.Quality.Missing > 0 {
		return "History has gaps (D)"
	}
	return "Saved Live history"
}
func analyticsSeriesInk(t theme, index int) lipgloss.Style {
	switch index {
	case 1:
		return t.brand
	case 2:
		return t.success
	default:
		return t.info
	}
}

func chartTimeAxis(from, until time.Time, width int) string {
	format := "15:04"
	if from.Local().Format("2006-01-02") != until.Local().Format("2006-01-02") {
		format = "Jan02 15:04"
	}
	left, right := from.Local().Format(format), until.Local().Format(format)
	text := []rune(strings.Repeat(" ", width))
	put := func(at int, value string) {
		for i, c := range value {
			if at+i >= 0 && at+i < len(text) {
				text[at+i] = c
			}
		}
	}
	put(0, left)
	if width >= 45 {
		middle := from.Add(until.Sub(from) / 2).Local().Format(format)
		put((width-len(middle))/2, middle)
	}
	if width >= len(left)+len(right)+1 {
		put(width-len(right), right)
	}
	return "      " + string(text)
}

func quotaChart(reports []analytics.Report, width, height int, t theme) []string {
	if width <= 0 || height <= 0 {
		return nil
	}
	// The UI caps comparison at three accounts. Store small palette indexes
	// instead of an ANSI string header in every terminal cell.
	glyphs := make([]string, 1, 2+4*len(reports))
	glyphs[0] = " "
	glyphID := func(glyph string) uint16 {
		glyphs = append(glyphs, glyph)
		return uint16(len(glyphs) - 1)
	}
	cells := make([][]uint16, height)
	for y := range cells {
		cells[y] = make([]uint16, width)
	}
	put := func(x, y int, glyph uint16) {
		if x >= 0 && x < width && y >= 0 && y < height {
			cells[y][x] = glyph
		}
	}
	labels := map[int]int{}
	if height >= 2 {
		labels[0] = 100
		labels[height-1] = 0
	}
	if height >= 3 && height%2 == 1 {
		labels[(height-1)/2] = 50
	}
	gridGlyph := glyphID(t.border.Render(t.glyph("·", ".")))
	for y := range labels {
		for x := 0; x < width; x += 4 {
			put(x, y, gridGlyph)
		}
	}
	for series, r := range reports {
		ink := analyticsSeriesInk(t, series)
		trendGlyph := glyphID(ink.Render(t.glyph("─", "-")))
		verticalGlyph := glyphID(ink.Render(t.glyph("│", "|")))
		markerText := t.glyph("●", "o")
		if len(reports) > 1 {
			markerText = fmt.Sprint(series + 1)
		}
		marker := glyphID(ink.Bold(true).Render(markerText))
		resetMarker := glyphID(ink.Bold(true).Render("R"))
		span := r.Until.Sub(r.From)
		if span <= 0 {
			continue
		}
		pointY := func(v float64) int { return max(0, min(height-1, int(math.Round((1-v)*float64(height-1))))) }
		pointX := func(at time.Time) int {
			return max(0, min(width-1, int(math.Round(float64(at.Sub(r.From))/float64(span)*float64(width-1)))))
		}
		at := func(value, fallback time.Time) time.Time {
			if value.IsZero() {
				return fallback // Also support reports produced before timestamp metadata.
			}
			return value
		}
		// Rasterize straight trend guides; no curve fitting or synthetic samples.
		// Keeping all binned extrema makes cost bounded without stride sampling.
		line := func(x0, y0, x1, y1 int) {
			dx, dy := x1-x0, y1-y0
			steps := max(dx, int(math.Abs(float64(dy))))
			for step := 0; step <= steps; step++ {
				x, y := x0, y0
				if steps > 0 {
					x += int(math.Round(float64(dx) * float64(step) / float64(steps)))
					y += int(math.Round(float64(dy) * float64(step) / float64(steps)))
				}
				glyph := trendGlyph
				if dx == 0 && dy != 0 {
					glyph = verticalGlyph
				}
				put(x, y, glyph)
			}
		}
		var previous *analytics.Bin
		lastIndex := -1
		for i, bin := range r.Chart {
			if bin.Last != nil {
				lastIndex = i
			}
		}
		for i, bin := range r.Chart {
			firstX := pointX(at(bin.FirstAt, bin.At))
			lastX := pointX(at(bin.LastAt, bin.At))
			safe := !bin.Gap && !bin.Reset
			if safe && previous != nil && previous.Last != nil && bin.First != nil && !previous.Gap && !previous.Reset {
				line(pointX(at(previous.LastAt, previous.At)), pointY(*previous.Last), firstX, pointY(*bin.First))
			}
			if safe && bin.First != nil && bin.Last != nil {
				line(firstX, pointY(*bin.First), lastX, pointY(*bin.Last))
			}
			// At uncertain boundaries draw only observed extrema, never a vertical
			// envelope that would visually join a reset or missing interval.
			for _, sample := range []struct {
				value *float64
				time  time.Time
			}{{bin.First, bin.FirstAt}, {bin.Min, bin.MinAt}, {bin.Max, bin.MaxAt}, {bin.Last, bin.LastAt}} {
				if sample.value != nil {
					put(pointX(at(sample.time, bin.At)), pointY(*sample.value), trendGlyph)
				}
			}
			glyph := uint16(0)
			switch {
			case bin.Reset:
				glyph = resetMarker
			case i == lastIndex || (bin.Last != nil && (bin.Gap || previous == nil || previous.Last == nil || previous.Gap || previous.Reset)):
				glyph = marker
			}
			if bin.Last != nil && glyph != 0 {
				put(lastX, pointY(*bin.Last), glyph)
			}
			previousBin := bin
			previous = &previousBin
		}
	}
	lines := []string{}
	for y, row := range cells {
		var rendered strings.Builder
		size := 0
		for _, cell := range row {
			size += len(glyphs[cell])
		}
		rendered.Grow(size)
		for _, cell := range row {
			rendered.WriteString(glyphs[cell])
		}
		label := "     "
		if v, ok := labels[y]; ok {
			label = fmt.Sprintf("%3d%% ", v)
		}
		lines = append(lines, t.muted.Render(label+t.glyph("│", "|"))+rendered.String())
	}
	return append(lines, t.border.Render("     "+t.glyph("└", "+")+strings.Repeat(t.glyph("─", "-"), width)))
}
func decreaseChart(r analytics.Report, width, height int, t theme) []string {
	if width <= 0 || height <= 0 || !r.Until.After(r.From) {
		return nil
	}
	values := make([]float64, width)
	for _, bin := range r.Decreases {
		x := max(0, min(width-1, int(float64(bin.At.Sub(r.From))/float64(r.Until.Sub(r.From))*float64(width-1))))
		values[x] += bin.PP
	}
	maximum := 0.0
	for _, v := range values {
		maximum = max(maximum, v)
	}
	if maximum == 0 {
		if r.Summary.ObservedDecreasePP == nil {
			return []string{t.muted.Render("Not enough history yet")}
		}
		return []string{t.muted.Render("No quota decrease detected")}
	}
	lines := []string{}
	barGlyph := t.info.Render(t.glyph("█", "#"))
	gridGlyph := t.border.Render(t.glyph("·", "."))
	for y := range height {
		var b strings.Builder
		for _, v := range values {
			if v > 0 && float64(height-y) <= v/maximum*float64(height) {
				b.WriteString(barGlyph)
			} else if y == 0 || y == height-1 {
				b.WriteString(gridGlyph)
			} else {
				b.WriteByte(' ')
			}
		}
		label := "     "
		if y == 0 {
			label = pad(fit(fmt.Sprintf("%.1f", maximum), 4, ""), 4) + " "
		} else if y == height-1 {
			label = "  0  "
		}
		lines = append(lines, t.muted.Render(label+t.glyph("│", "|"))+b.String())
	}
	return append(lines, t.muted.Render("     "+t.glyph("└", "+")+strings.Repeat(t.glyph("─", "-"), width)))
}
