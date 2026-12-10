package dashboard

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"gravityquota/internal/agy"
	"gravityquota/internal/analytics"
)

var historyRangeLabels = []string{"1h", "6h", "24h", "7d", "30d", "90d"}

func (m manager) analyticsView(t theme, body area) []string {
	a := m.analytics
	width, height := body.contentWidth(), body.contentHeight()
	frame := func(lines []string) []string {
		return t.frame("Analytics", lines, body.width, min(body.height, len(lines)+2), true)
	}
	if width < 40 || height < 8 {
		return frame([]string{"Enlarge the terminal to view history."})
	}
	selected := "N/A"
	for _, p := range a.profiles {
		if p.ID == a.profileID {
			selected = p.Name
			if p.Archived {
				selected += " (archived)"
			}
		}
	}
	control := func(index int, text string) string {
		if a.control == index {
			return t.selected.Render("> " + text + " ")
		}
		return t.secondary.Render("  " + text + " ")
	}
	lines := []string{
		control(0, "Account: "+selected),
		control(1, "Group: "+choiceName(a.groups, a.groupID)),
		control(2, "Bucket: "+choiceName(a.buckets, a.bucketID)),
		control(3, "Range: "+historyRangeLabels[a.rangeIndex]) + "  " + control(4, "View: "+historyModes[a.mode]),
		"",
	}
	if a.issue != "" {
		return frame(append(lines, t.warning.Render(a.issue), t.muted.Render("Live quota monitoring continues independently.")))
	}
	if len(a.reports) == 0 || a.reports[0].Summary.Count == 0 {
		message := "No history recorded in this range yet."
		if a.loading {
			message = "Loading local history..."
		}
		lines = append(lines, t.strong.Render(message), t.text.Render("Successful Live refreshes add observations here."))
		if m.svc.History != nil && !m.svc.History.Enabled() {
			lines = append(lines, t.warning.Render("Collection is disabled. Press S to open Settings."))
		}
		return frame(lines)
	}
	r := a.reports[0]
	if height >= 22 {
		column := max(1, (width-6)/3)
		lines = append(lines,
			t.muted.Render(pad("REMAINING", column)+"   "+pad("OBSERVED DECREASE", column)+"   OBSERVATIONS"),
			pad(t.info.Bold(true).Render(fraction(r.Summary.Current)), column)+"   "+pad(t.strong.Render(metric(r.Summary.ObservedDecreasePP, " pp")), column)+"   "+t.strong.Render(fmt.Sprint(r.Summary.Count)),
		)
	} else {
		lines = append(lines, t.strong.Render(fmt.Sprintf("Remaining %s   Decrease %s   Samples %d", fraction(r.Summary.Current), metric(r.Summary.ObservedDecreasePP, " pp"), r.Summary.Count)))
	}
	lines = append(lines, "")
	sparse := r.Summary.Count < 3 || len(r.Chart) < 2
	plotWidth := max(1, width-6)
	showLatest := r.Summary.LastObservation != nil && ((sparse && a.mode != 2) || height >= 20)
	showLegend := height >= 20 && (a.mode == 0 || a.mode == 2) && (!sparse || a.mode == 2)
	footerRows := 1 // coverage
	if a.mode != 2 {
		footerRows++
	}
	if showLatest {
		footerRows++
	}
	if showLegend {
		footerRows++
	}
	if a.mode == 2 {
		footerRows += len(a.reports)
	}
	if height >= 26 {
		footerRows++
	}
	chartHeight := max(1, min(9, height-len(lines)-3-footerRows))
	switch {
	case a.mode == 3:
		lines = append(lines, t.strong.Render("Latest event intervals"))
		if len(r.Events) == 0 {
			lines = append(lines, t.muted.Render("No reset or gap events observed yet."))
		}
		capacity := max(1, height-len(lines)-4)
		for _, e := range r.Events[max(0, len(r.Events)-capacity):] {
			lines = append(lines, fit(e.From.Local().Format("Jan02 15:04")+" - "+e.At.Local().Format("15:04")+"  "+strings.ReplaceAll(e.Type, "_", " "), width, "..."))
		}
	case sparse && a.mode != 2:
		lines = append(lines, t.warning.Bold(true).Render("Still collecting history"))
		if r.Summary.Last != nil {
			bar, value, color := meter(t, agy.Bucket{Fraction: r.Summary.Last}, min(36, max(4, width-30)))
			lines = append(lines, "Latest observed  "+bar+"  "+color.Bold(true).Render(value))
		}
		lines = append(lines, t.text.Render(fmt.Sprintf("%d observations in %s. Blank time has no recorded history.", r.Summary.Count, historyRangeLabels[a.rangeIndex])))
		if a.rangeIndex > 0 {
			lines = append(lines, t.muted.Render("Press 1 for a closer 1h view. Live refreshes add more points."))
		} else {
			lines = append(lines, t.muted.Render("A trend appears as more Live observations are recorded."))
		}
	case a.mode == 1:
		lines = append(lines, t.strong.Render("Observed decrease (percentage points)"))
		lines = append(lines, decreaseChart(r, plotWidth, chartHeight, t)...)
		lines = append(lines, chartTimeAxis(r.From, r.Until, plotWidth))
	default:
		lines = append(lines, t.strong.Render("Remaining quota (%)"))
		lines = append(lines, quotaChart(a.reports, plotWidth, chartHeight, t)...)
		lines = append(lines, chartTimeAxis(r.From, r.Until, plotWidth))
		if showLegend {
			lines = append(lines, t.muted.Render(t.glyph("● sample   ─ visual guide   ┆ gap   R boundary", "o sample   - visual guide   : gap   R boundary")))
		}
	}
	if a.mode == 2 {
		for i, report := range a.reports {
			lines = append(lines, analyticsSeriesInk(t, i).Render(fmt.Sprintf("%d  %s  %s", i+1, report.ProfileName, fraction(report.Summary.Current))))
		}
	}
	if showLatest {
		lines = append(lines, t.muted.Render("Latest sample: "+r.Summary.LastObservation.Local().Format("Jan02 15:04:05")+" (local time)"))
	}
	forecast := "Forecast: " + r.Forecast.Reason
	switch {
	case !m.preferences.History.Forecast:
		forecast = "Forecast: disabled"
	case r.Forecast.At != nil:
		forecast = fmt.Sprintf("Estimated depletion ~%.1fh (%s confidence)", *r.Forecast.Hours, r.Forecast.Confidence)
		if r.Forecast.ResetBeforeDepletion {
			forecast = "Provider reset precedes estimated depletion; estimate may not apply"
		}
	case r.Summary.Count < 3:
		forecast = "Forecast needs 3+ observations across at least 15 minutes."
	}
	if a.mode != 2 {
		lines = append(lines, t.muted.Render(fit(forecast, width, "...")))
	}
	lines = append(lines, t.muted.Render(fmt.Sprintf("Recorded %.1f%% of %s   Gaps %d   Missing %d   Resets %d", r.Quality.Coverage*100, historyRangeLabels[a.rangeIndex], r.Quality.Gaps, r.Quality.Missing, r.Summary.ResetCount)))
	if height >= 26 {
		lines = append(lines, t.secondary.Render(fmt.Sprintf("Observed %s %s %s   Low %s   High %s", fraction(r.Summary.First), t.glyph("→", "->"), fraction(r.Summary.Last), fraction(r.Summary.Lowest), fraction(r.Summary.Highest))))
	}
	if a.loading {
		lines = append(lines, t.muted.Render("Updating local history..."))
	}
	if a.notice != "" {
		lines = append(lines, t.success.Render(fit(a.notice, width, "...")))
	}
	if m.svc.History != nil && m.svc.History.Health().Missed > 0 {
		lines = append(lines, t.warning.Render(fmt.Sprintf("History: %d observations missed", m.svc.History.Health().Missed)))
	}
	return frame(lines)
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
	cells := make([][]string, height)
	for y := range cells {
		cells[y] = strings.Split(strings.Repeat(" ", width), "")
	}
	put := func(x, y int, glyph string) {
		if x >= 0 && x < width && y >= 0 && y < height {
			cells[y][x] = glyph
		}
	}
	labels := map[int]int{0: 100, height - 1: 0}
	if height >= 5 {
		for _, v := range []int{75, 50, 25} {
			labels[int(math.Round(float64(100-v)/100*float64(height-1)))] = v
		}
	} else if height >= 3 {
		labels[height/2] = 50
	}
	for y := range labels {
		for x := range width {
			put(x, y, t.glyph("·", "."))
		}
	}
	for series, r := range reports {
		ink := analyticsSeriesInk(t, series)
		span := r.Until.Sub(r.From)
		if span <= 0 {
			continue
		}
		pointY := func(v float64) int { return max(0, min(height-1, int(math.Round((1-v)*float64(height-1))))) }
		pointX := func(at time.Time) int {
			return max(0, min(width-1, int(float64(at.Sub(r.From))/float64(span)*float64(width))))
		}
		var previous *analytics.Bin
		for _, bin := range r.Chart {
			x := pointX(bin.At)
			// Connect compatible binned observations only; no joins across gaps,
			// missing values, identity/window boundaries, or reset evidence.
			if previous != nil && previous.Last != nil && bin.First != nil && !previous.Gap && !previous.Reset && !bin.Gap && !bin.Reset {
				px := pointX(previous.At)
				for col := px + 1; col < x; col++ {
					v := *previous.Last + (*bin.First-*previous.Last)*float64(col-px)/float64(x-px)
					put(col, pointY(v), t.glyph("─", "-"))
				}
			}
			if bin.Gap {
				for y := range height {
					put(x, y, t.glyph("┆", ":"))
				}
			}
			if bin.Min != nil && bin.Max != nil {
				for y := pointY(*bin.Max); y <= pointY(*bin.Min); y++ {
					put(x, y, ink.Render(t.glyph("│", "|")))
				}
			}
			glyph := t.glyph("●", "o")
			if len(reports) > 1 {
				glyph = fmt.Sprint(series + 1)
			}
			if bin.Reset {
				glyph = "R"
			}
			if bin.Last != nil {
				put(x, pointY(*bin.Last), ink.Bold(true).Render(glyph))
			}
			previousBin := bin
			previous = &previousBin
		}
	}
	lines := []string{}
	for y, row := range cells {
		label := "     "
		if v, ok := labels[y]; ok {
			label = fmt.Sprintf("%3d%% ", v)
		}
		lines = append(lines, t.muted.Render(label+t.glyph("│", "|"))+t.border.Render(strings.Join(row, "")))
	}
	return append(lines, t.muted.Render("     "+t.glyph("└", "+")+strings.Repeat(t.glyph("─", "-"), width)))
}

func decreaseChart(r analytics.Report, width, height int, t theme) []string {
	if width <= 0 || height <= 0 || !r.Until.After(r.From) {
		return nil
	}
	values := make([]float64, width)
	for _, bin := range r.Decreases {
		x := max(0, min(width-1, int(float64(bin.At.Sub(r.From))/float64(r.Until.Sub(r.From))*float64(width))))
		values[x] += bin.PP
	}
	maximum := 0.0
	for _, v := range values {
		maximum = max(maximum, v)
	}
	if maximum == 0 {
		return []string{t.muted.Render("No decrease observed between compatible samples.")}
	}
	lines := []string{}
	for y := range height {
		var b strings.Builder
		for _, v := range values {
			if v > 0 && float64(height-y) <= v/maximum*float64(height) {
				b.WriteString(t.info.Render(t.glyph("█", "#")))
			} else if y == 0 || y == height-1 {
				b.WriteString(t.border.Render(t.glyph("·", ".")))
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
