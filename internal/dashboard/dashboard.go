package dashboard

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"gravityquota/internal/agy"
	"gravityquota/internal/profiles"
)

func Print(w io.Writer, results []profiles.Result) error {
	_, err := fmt.Fprintln(w, format(results, time.Now()))
	return err
}

func Watch(ctx context.Context, svc profiles.Service, names []string, interval time.Duration) error {
	ctx, cancel := context.WithCancel(ctx)
	var queryMu sync.Mutex
	defer func() {
		cancel()
		// Wait for an in-flight query to release its locks and reap subprocesses.
		queryMu.Lock()
		queryMu.Unlock()
	}()
	m := model{ctx: ctx, interval: interval, loading: true, now: time.Now(), query: func(force bool) ([]profiles.Result, error) {
		queryMu.Lock()
		defer queryMu.Unlock()
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return svc.Query(ctx, names, force)
	}}
	_, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithContext(ctx)).Run()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

type tick time.Time
type loaded struct {
	results []profiles.Result
	err     error
	at      time.Time
}

type model struct {
	ctx           context.Context
	query         func(force bool) ([]profiles.Result, error)
	interval      time.Duration
	results       []profiles.Result
	err           error
	loading       bool
	now           time.Time
	nextRefresh   time.Time
	nextManual    time.Time
	top           int
	width, height int
}

func (m model) Init() tea.Cmd { return tea.Batch(m.fetch(false), m.clock()) }

func (m model) fetch(force bool) tea.Cmd {
	return func() tea.Msg {
		rows, err := m.query(force)
		return loaded{results: rows, err: err, at: time.Now()}
	}
}

func (m model) clock() tea.Cmd {
	return func() tea.Msg {
		timer := time.NewTimer(time.Second)
		defer timer.Stop()
		select {
		case <-m.ctx.Done():
			return nil
		case now := <-timer.C:
			return tick(now)
		}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch value := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = value.Width, value.Height
	case tea.KeyMsg:
		switch value.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "r":
			now := time.Now()
			if !m.loading && !now.Before(m.nextManual) {
				m.loading = true
				m.nextManual = now.Add(5 * time.Second)
				cmd = m.fetch(true)
			}
		case "down", "j":
			m.top++
		case "up", "k":
			m.top = max(0, m.top-1)
		case "pgdown":
			m.top += max(1, m.height-5)
		case "pgup":
			m.top = max(0, m.top-max(1, m.height-5))
		}
	case tick:
		m.now = time.Time(value)
		cmd = m.clock()
		if !m.loading && !m.now.Before(m.nextRefresh) {
			m.loading = true
			cmd = tea.Batch(cmd, m.fetch(false))
		}
	case loaded:
		m.results, m.err, m.loading = value.results, value.err, false
		m.nextRefresh = value.at.Add(m.interval)
	}
	m.top = min(m.top, max(0, len(m.content())-max(1, m.height-4)))
	return m, cmd
}

func (m model) content() []string {
	if m.err != nil {
		return []string{m.err.Error()}
	}
	if m.loading && len(m.results) == 0 {
		return []string{"Loading quota…"}
	}
	return compactRows(m.results, m.now, m.width)
}

func (m model) View() string {
	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#00598D", Dark: "#7DD3FC"}).Render("GravityQuota")
	footer := fmt.Sprintf("↑/↓ scroll   r refresh   q quit   ·   %s interval", m.interval)
	if m.loading {
		footer += "   ·   refreshing…"
	}
	lines := m.content()
	if m.width > 0 {
		lineStyle := lipgloss.NewStyle().MaxWidth(m.width)
		for i := range lines {
			lines[i] = lineStyle.Render(lines[i])
		}
		footer = lineStyle.Render(footer)
	}
	if m.height > 0 {
		visible := max(1, m.height-4)
		start := min(m.top, max(0, len(lines)-visible))
		lines = lines[start:min(len(lines), start+visible)]
	}
	return title + "\n\n" + strings.Join(lines, "\n") + "\n\n" + footer
}

const noProfiles = "No profiles loaded. Use gq add <name> and gq login <name>."

func format(results []profiles.Result, now time.Time) string {
	if len(results) == 0 {
		return noProfiles
	}
	var lines []string
	for _, result := range results {
		lines = append(lines, result.Name+"  ["+result.Status+"]")
		if result.Error != "" {
			lines = append(lines, "  "+result.Error)
		}
		if result.RetryAfter != nil {
			lines = append(lines, "  Retry after "+result.RetryAfter.Local().Format("15:04:05 MST"))
		}
		if result.Snapshot != nil {
			lines = append(lines, "  Fetched "+result.Snapshot.FetchedAt.Local().Format("2006-01-02 15:04:05 MST"))
			for _, group := range result.Snapshot.Groups {
				lines = append(lines, "  "+group.Name)
				for _, bucket := range group.Buckets {
					lines = append(lines, "    "+formatBucket(bucket, now))
				}
			}
			if len(result.Snapshot.Groups) == 0 {
				lines = append(lines, "  No quota groups reported")
			}
		}
		lines = append(lines, "")
	}
	return strings.Join(lines[:len(lines)-1], "\n")
}

func compactRows(results []profiles.Result, now time.Time, width int) []string {
	if len(results) == 0 {
		return []string{noProfiles}
	}
	var lines []string
	for _, result := range results {
		header := lipgloss.NewStyle().Bold(true).Render(result.Name) + "  " + statusBadge(result.Status)
		if result.Snapshot != nil {
			header += "  " + result.Snapshot.FetchedAt.Local().Format("15:04:05")
		}
		lines = append(lines, header)
		if result.Error != "" {
			note := result.Error
			if result.RetryAfter != nil {
				note += " • retry " + result.RetryAfter.Local().Format("15:04:05")
			}
			lines = append(lines, "  "+note)
		}
		if result.Snapshot == nil {
			continue
		}
		if len(result.Snapshot.Groups) == 0 {
			lines = append(lines, "  No quota groups reported")
		}
		for _, group := range result.Snapshot.Groups {
			line := "  " + group.Name
			for _, bucket := range group.Buckets {
				cell := compactBucket(bucket, now)
				if width > 0 && lipgloss.Width(line+"  │  "+cell) > width {
					lines = append(lines, line)
					line = "    " + cell
				} else {
					line += "  │  " + cell
				}
			}
			lines = append(lines, line)
		}
	}
	return lines
}

func statusBadge(status string) string {
	color := lipgloss.AdaptiveColor{Light: "#555555", Dark: "#B0B8C3"}
	switch status {
	case profiles.Live:
		color = lipgloss.AdaptiveColor{Light: "#116342", Dark: "#86EFAC"}
	case profiles.Stale:
		color = lipgloss.AdaptiveColor{Light: "#835300", Dark: "#FDE68A"}
	case profiles.Unavailable:
		color = lipgloss.AdaptiveColor{Light: "#992931", Dark: "#FDA4AF"}
	}
	return lipgloss.NewStyle().Bold(true).Foreground(color).Render("[" + status + "]")
}

func compactBucket(bucket agy.Bucket, now time.Time) string {
	label := bucket.Name
	if bucket.Window != "" {
		label = bucket.Window
	}
	remaining := remainingQuota(bucket, true)
	if bucket.Reset == nil {
		return label + " " + remaining + " · reset unknown"
	}
	wait := bucket.Reset.Sub(now)
	if wait <= 0 {
		return label + " " + remaining + " · reset due"
	}
	return fmt.Sprintf("%s %s · %s", label, remaining, max(time.Second, wait.Round(time.Second)))
}

func formatBucket(bucket agy.Bucket, now time.Time) string {
	label := bucket.Name
	if bucket.Window != "" && !strings.EqualFold(bucket.Window, label) {
		label += " (" + bucket.Window + ")"
	}
	reset := "reset time unavailable"
	if bucket.Reset != nil {
		wait := bucket.Reset.Sub(now)
		reset = "reset due " + bucket.Reset.Local().Format("2006-01-02 15:04 MST")
		if wait > 0 {
			reset = "resets " + bucket.Reset.Local().Format("2006-01-02 15:04 MST") +
				" (in " + max(time.Second, wait.Round(time.Second)).String() + ")"
		}
	}
	return label + " · " + remainingQuota(bucket, false) + " · " + reset
}

func remainingQuota(bucket agy.Bucket, compact bool) string {
	unit := " remaining"
	if compact && bucket.Count == nil {
		unit = ""
	}
	switch {
	case bucket.Disabled:
		return "disabled"
	case bucket.Count != nil:
		return fmt.Sprintf("%d%s", *bucket.Count, unit)
	case bucket.Fraction != nil:
		return fmt.Sprintf("%.1f%%%s", *bucket.Fraction*100, unit)
	case bucket.Exhausted:
		return "exhausted"
	default:
		return "quota unavailable"
	}
}
