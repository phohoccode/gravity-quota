package dashboard

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"gravityquota/internal/agy"
)

func (m manager) quotaRows(t theme, grid quotaGrid) []string {
	result, ok := m.account()
	if !ok {
		return []string{t.muted.Render("No matching accounts. Clear the filter to see your accounts.")}
	}
	label, style := m.rowStatus(t, result)
	if m.schedule != nil {
		if p := m.schedule.Profiles[resultID(result)]; p != nil && p.InProgress {
			label, style = "Refreshing", t.info
		}
	}
	rows := []string{splitLine(t.strong.Render(result.Name), style.Render(label), grid.width, t.glyph("…", "..."))}
	if m.schedule != nil {
		updated, next := "—", "Paused"
		if result.Snapshot != nil {
			updated = result.Snapshot.FetchedAt.Local().Format("15:04:05")
		}
		if p := m.schedule.Profiles[resultID(result)]; p != nil && !result.NeedsLogin && m.preferences.Mode != "manual" {
			next = p.NextRefreshAt.Local().Format("15:04:05")
		}
		mode := refreshModeLabel(m.preferences.Mode)
		rows = append(rows, t.muted.Render(fit("Last updated "+updated+"   Next refresh "+next, grid.width, "...")), t.muted.Render("Refresh mode "+mode+"   Status "+label))
	}
	if result.NeedsLogin {
		instruction := "Press L to open Antigravity."
		if m.watchOnly {
			instruction = "Open GravityQuota to sign in again."
		}
		return append(rows, "", t.warning.Render("Google sign-in is needed."), t.text.Render(instruction))
	}
	if result.Snapshot == nil {
		if result.Error != "" {
			return append(rows, "", t.danger.Render("Quota unavailable."), t.text.Render("Press R to retry."))
		}
		return append(rows, "", t.muted.Render("Waiting for quota..."))
	}
	if result.Error != "" {
		message := "Showing the last available quota."
		if result.RetryAfter != nil {
			message += " Retry after " + result.RetryAfter.Local().Format("15:04:05") + "."
		}
		rows = append(rows, t.warning.Render(message))
	}
	if len(result.Snapshot.Groups) == 0 {
		return append(rows, "", t.muted.Render("Antigravity hasn't reported any quota groups."))
	}
	rows = append(rows, "", grid.header(t))
	for _, group := range result.Snapshot.Groups {
		rows = append(rows, t.info.Bold(true).Render(group.Name))
		for i, bucket := range group.Buckets {
			if i > 0 {
				rows = append(rows, "")
			}
			rows = append(rows, grid.bucketRows(t, bucket, m.now)...)
		}
		rows = append(rows, "")
	}
	return rows[:len(rows)-1]
}

type quotaGrid struct {
	width, label, bar, value, timestamp, countdown int
	gap, resetInset                                int
	stackReset                                     bool
}

const quotaResetPrefix = "Reset "

func newQuotaGrid(width int) quotaGrid {
	const (
		minLabel = 12
		minBar   = 12
		maxBar   = 30
		value    = 11 // "Unavailable", or a percentage including 100.0%.
		date     = 12 // "Jan 02 15:04".
		timer    = 15 // Up to six digits for days in a Go duration.
	)
	g := quotaGrid{width: width, gap: min(2, width/8)}
	g.stackReset = width < minLabel+minBar+value+date+timer+4*g.gap
	g.value = min(value, max(0, width-2*g.gap-2))
	available := max(0, width-2*g.gap-g.value)
	if !g.stackReset {
		available -= date + timer + 2*g.gap
	}
	g.bar = min(available/2, max(minBar, min(maxBar, available*2/5)))
	g.label = available - g.bar
	g.timestamp, g.countdown = date, timer
	if g.stackReset {
		g.timestamp = min(ansi.StringWidth(quotaResetPrefix)+date, max(0, width-g.gap))
		g.countdown = min(timer, max(0, width-g.timestamp-g.gap))
		g.resetInset = min(g.label+g.gap, max(0, width-g.timestamp-g.gap-g.countdown))
	}
	return g
}

func (g quotaGrid) header(t theme) string {
	heading := g.columns(t, t.muted.Render("Limit"), t.muted.Render("Progress"), t.muted.Render("Remaining"))
	if !g.stackReset {
		heading += g.resetColumns(t, "Reset at", "Resets in")
	}
	return heading
}

func (g quotaGrid) bucketRows(t theme, bucket agy.Bucket, now time.Time) []string {
	label := bucket.Name
	if label == "" {
		label = bucket.Window
	}
	bar, value, style := meter(t, bucket, g.bar)
	line := g.columns(t, t.text.Render(label), bar, style.Bold(true).Render(value))
	timestamp, remaining := resetValues(bucket.Reset, now, t.glyph("—", "-"))
	if g.stackReset {
		return []string{line, strings.Repeat(" ", g.resetInset) + g.resetFields(t, quotaResetPrefix+timestamp, remaining)}
	}
	return []string{line + g.resetColumns(t, timestamp, remaining)}
}

func (g quotaGrid) columns(t theme, label, bar, value string) string {
	gap := strings.Repeat(" ", g.gap)
	tail := t.glyph("…", "...")
	left := pad(fit(label, g.label, tail), g.label) + gap
	if bar == "" {
		// Long counts can use the empty progress region while retaining the
		// same right edge as percentages.
		width := g.bar + g.gap + g.value
		return left + lipgloss.PlaceHorizontal(width, lipgloss.Right, fit(value, width, tail))
	}
	return left + pad(fit(bar, g.bar, tail), g.bar) + gap +
		lipgloss.PlaceHorizontal(g.value, lipgloss.Right, fit(value, g.value, tail))
}

func (g quotaGrid) resetColumns(t theme, timestamp, countdown string) string {
	return strings.Repeat(" ", g.gap) + g.resetFields(t, timestamp, countdown)
}

func (g quotaGrid) resetFields(t theme, timestamp, countdown string) string {
	tail := t.glyph("…", "...")
	return pad(fit(t.muted.Render(timestamp), g.timestamp, tail), g.timestamp) + strings.Repeat(" ", g.gap) +
		pad(fit(t.muted.Render(countdown), g.countdown, tail), g.countdown)
}

func meter(t theme, bucket agy.Bucket, width int) (string, string, lipgloss.Style) {
	if bucket.Disabled {
		return "", "Disabled", t.muted
	}
	if bucket.Fraction == nil {
		switch {
		case bucket.Exhausted:
			return "", "Exhausted", t.danger
		case bucket.Count != nil:
			color := t.info
			if *bucket.Count == 0 {
				color = t.danger
			}
			return "", fmt.Sprintf("%d left", *bucket.Count), color
		default:
			return "", "Unavailable", t.muted
		}
	}
	fraction := *bucket.Fraction
	if math.IsNaN(fraction) || fraction < 0 || fraction > 1 {
		return "", "Unavailable", t.muted
	}
	valueColor, meterColor := t.success, mochaSuccess
	switch {
	case fraction < .10:
		valueColor, meterColor = t.danger, mochaError
	case fraction < .30:
		valueColor, meterColor = t.warning, mochaWarning
	case fraction < .70:
		valueColor, meterColor = t.info, mochaInfo
	}
	bar := progress.New(progress.WithWidth(width), progress.WithoutPercentage(), progress.WithSolidFill(meterColor), progress.WithColorProfile(t.profile))
	if t.ascii {
		bar.Full, bar.Empty = '#', '-'
	} else {
		bar.Full, bar.Empty = '█', '░'
	}
	bar.EmptyColor = mochaBorder
	return bar.ViewAs(fraction), percentage(fraction), valueColor
}

func percentage(fraction float64) string {
	display := fmt.Sprintf("%.1f", fraction*100)
	if fraction > 0 && display == "0.0" {
		display = "<0.1"
	} else if fraction < 1 && display == "100.0" {
		display = ">99.9"
	} else if fraction > 0 && fraction < 1 {
		rounded := math.Round(fraction*1000) / 10
		for _, limit := range []float64{10, 30, 70} {
			if rounded == limit && fraction < limit/100 {
				display = fmt.Sprintf("<%.1f", limit)
				break
			}
		}
	}
	return display + "%"
}

func resetValues(reset *time.Time, now time.Time, missing string) (string, string) {
	if reset == nil {
		return missing, missing
	}
	timestamp := reset.Local().Format("Jan 02 15:04")
	remaining := reset.Sub(now)
	if remaining <= 0 {
		return timestamp, "Due"
	}
	return timestamp, countdown(remaining)
}

func countdown(d time.Duration) string {
	d = max(time.Second, d.Round(time.Second))
	hours := int(d / time.Hour)
	minutes := int(d/time.Minute) % 60
	seconds := int(d/time.Second) % 60
	switch {
	case hours >= 24:
		return fmt.Sprintf("%dd %02dh %02dm", hours/24, hours%24, minutes)
	case hours > 0:
		return fmt.Sprintf("%dh %02dm %02ds", hours, minutes, seconds)
	case minutes > 0:
		return fmt.Sprintf("%dm %02ds", minutes, seconds)
	default:
		return fmt.Sprintf("%ds", seconds)
	}
}
