package dashboard

import (
	"math"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"gravityquota/internal/agy"
)

func TestQuotaPercentageBoundaries(t *testing.T) {
	for _, test := range []struct {
		fraction float64
		want     string
	}{
		{0, "0.0%"},
		{0.001, "0.1%"},
		{0.01, "1.0%"},
		{0.025, "2.5%"},
		{0.5, "50.0%"},
		{0.999, "99.9%"},
		{1, "100.0%"},
		{math.NaN(), "Unavailable"},
	} {
		got := percentage(test.fraction)
		if math.IsNaN(test.fraction) {
			bucket := agy.Bucket{Fraction: &test.fraction}
			_, got, _ = meter(testManager().palette(), bucket, 16)
		}
		if got != test.want {
			t.Errorf("percentage(%v) = %q, want %q", test.fraction, got, test.want)
		}
	}
}

func TestResetCountdownWithTimezoneAndClockChanges(t *testing.T) {
	previousLocal := time.Local
	defer func() { time.Local = previousLocal }()
	resetUTC := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	nowUTC := resetUTC.Add(-2 * time.Hour)
	reset := resetUTC
	for _, zone := range []*time.Location{
		time.FixedZone("UTC", 0),
		time.FixedZone("UTC+09", 9*60*60),
		time.FixedZone("UTC-08", -8*60*60),
	} {
		time.Local = zone
		stamp, remaining := resetValues(&reset, nowUTC, "—")
		if want := resetUTC.In(zone).Format("Jan 02 15:04"); stamp != want || remaining != "2h 00m 00s" {
			t.Fatalf("timezone %s produced stamp %q and countdown %q", zone, stamp, remaining)
		}
	}
	for _, test := range []struct {
		now  time.Time
		want string
	}{
		{nowUTC.Add(-time.Hour), "3h 00m 00s"},
		{nowUTC.Add(30 * time.Minute), "1h 30m 00s"},
		{resetUTC.Add(time.Second), "Due"},
	} {
		_, got := resetValues(&reset, test.now, "—")
		if got != test.want {
			t.Fatalf("clock jump to %s produced countdown %q, want %q", test.now.Format(time.RFC3339), got, test.want)
		}
	}
}

func TestQuotaGridAlignsAcrossGroupsAndResizes(t *testing.T) {
	model := testManager()
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.Local)
	later, due := now.Add(25*time.Hour), now.Add(-time.Second)
	low, half, full := .025, .50, 1.0
	values := [3]string{"2.5%", "50.0%", "100.0%"}
	model.rows[0].Snapshot.Groups = []agy.Group{
		{Name: "First group", Buckets: []agy.Bucket{
			{Name: "短", Fraction: &low, Reset: &later},
			{Name: "Longer 👩🏽‍💻 model allocation", Fraction: &half},
		}},
		{Name: "Second group", Buckets: []agy.Bucket{
			{Name: "Weekly", Fraction: &full, Reset: &due},
		}},
	}
	for _, size := range []tea.WindowSizeMsg{
		{Width: 80, Height: 24},
		{Width: 100, Height: 30},
		{Width: 120, Height: 40},
		{Width: 160, Height: 50},
		{Width: 62, Height: 24},
	} {
		model, _ = model.update(size)
		grid := model.layout().quotaGrid
		for _, now := range []time.Time{now, later.Add(-5 * time.Second)} {
			model.now = now
			rows := model.quotaRows(model.palette(), grid)
			barStart, valueEnd := grid.label+grid.gap, grid.label+2*grid.gap+grid.bar+grid.value
			count, lastBar := 0, -2
			for i, styled := range rows {
				if width := ansi.StringWidth(styled); width > grid.width {
					t.Fatalf("%dx%d: row %d uses %d cells in %d", size.Width, size.Height, i, width, grid.width)
				}
				if !strings.ContainsAny(styled, "█░") {
					continue
				}
				line := ansi.Strip(styled)
				bar := ansi.Cut(line, barStart, barStart+grid.bar)
				value := strings.TrimSpace(ansi.Cut(line, valueEnd-grid.value, valueEnd))
				if count >= len(values) || i-lastBar < 2 || ansi.StringWidth(bar) != grid.bar || strings.Trim(bar, "█░") != "" ||
					value != values[count] ||
					ansi.Cut(line, valueEnd-1, valueEnd) != "%" {
					t.Fatalf("%dx%d: misaligned quota row %q", size.Width, size.Height, line)
				}

				resetText, resetStart := line, valueEnd+grid.gap
				if grid.stackReset {
					resetText, resetStart = ansi.Strip(rows[i+1]), grid.resetInset
				}
				resetEnd := resetStart + grid.timestamp
				stamp := strings.TrimSpace(ansi.Cut(resetText, resetStart, resetEnd))
				timer := ansi.Cut(resetText, resetEnd+grid.gap, resetEnd+grid.gap+grid.countdown)
				if count == 1 {
					if !strings.HasSuffix(stamp, "—") || timer != "—"+strings.Repeat(" ", grid.countdown-1) {
						t.Fatalf("%dx%d: missing reset shifted the row %q", size.Width, size.Height, resetText)
					}
				} else if want := []*time.Time{&later, nil, &due}[count].Local().Format("Jan 02 15:04"); !strings.HasSuffix(stamp, want) {
					t.Fatalf("%dx%d: reset timestamp at wrong offset in %q", size.Width, size.Height, resetText)
				}
				lastBar, count = i, count+1
			}
			if count != 3 {
				t.Fatalf("%dx%d: rendered %d quota bars, want 3", size.Width, size.Height, count)
			}
		}
	}
}
