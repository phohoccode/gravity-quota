package dashboard

import (
	"fmt"
	"math"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"gravityquota/internal/agy"
)

func (m manager) quotaRows(t theme, width int) []string {
	result, ok := m.account()
	if !ok {
		return []string{t.muted.Render("No matching accounts. Clear the filter to see your accounts.")}
	}
	label, style := statusLabel(t, result)
	rows := []string{splitLine(t.strong.Render(result.Name), style.Render(label), width, t.glyph("…", "..."))}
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
	for _, group := range result.Snapshot.Groups {
		rows = append(rows, "", t.info.Bold(true).Render(group.Name))
		for _, bucket := range group.Buckets {
			rows = append(rows, quotaBucket(t, bucket, m.now, width)...)
		}
	}
	return rows
}

func quotaBucket(t theme, bucket agy.Bucket, now time.Time, width int) []string {
	label := "  " + bucket.Name
	if bucket.Name == "" {
		label = "  " + bucket.Window
	}
	barWidth := min(26, max(8, (width-40)/3))
	bar, value, valueStyle := meter(t, bucket, barWidth)
	measure := valueStyle.Bold(true).Render(value)
	if bar != "" {
		measure = bar + " " + measure
	}
	reset := t.muted.Render(resetLabel(bucket.Reset, now, t.glyph(" · ", " / ")))
	details := measure + "  " + reset
	tail := t.glyph("…", "...")
	if ansi.StringWidth(label)+ansi.StringWidth(details)+2 <= width {
		return []string{splitLine(t.text.Render(label), details, width, tail)}
	}
	if ansi.StringWidth(details)+2 <= width {
		return []string{t.text.Render(label), splitLine("  "+measure, reset, width, tail)}
	}
	return []string{t.text.Render(label), "  " + measure, "  " + reset}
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
				display = fmt.Sprintf("<%g", limit)
				break
			}
		}
	}
	return display + "%"
}

func resetLabel(reset *time.Time, now time.Time, separator string) string {
	if reset == nil {
		return "Reset time unavailable"
	}
	local := reset.Local()
	remaining := reset.Sub(now)
	if remaining <= 0 {
		return "Reset due" + separator + local.Format("Jan 2 15:04")
	}
	return local.Format("Jan 2 15:04") + separator + "in " + countdown(remaining)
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
