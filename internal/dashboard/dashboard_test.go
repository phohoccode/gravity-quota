package dashboard

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"gravityquota/internal/agy"
	"gravityquota/internal/profiles"
)

func TestSignInReturnsToLiveDashboard(t *testing.T) {
	m := testManager()
	m.ctx = context.Background()
	m.panel, m.target = signInPrompt, "profile-2"
	m.search.SetValue("profile-1")
	m, _ = m.startSignIn()
	m, _ = m.update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if m.auth.phase != authenticating || !strings.Contains(m.View(), "Sign in to profile-2") {
		t.Fatal("authentication did not retain the profile and handle a terminal resize")
	}
	m, _ = m.update(signInEvent{phase: verifying})
	if m.busy != "Verifying Google account" {
		t.Fatal("identity verification was not shown")
	}
	m, _ = m.update(signInEvent{phase: refreshing})
	row := profiles.Result{Name: m.target, Status: profiles.Live, Snapshot: &agy.Snapshot{FetchedAt: m.now}}
	m, _ = m.update(signInEvent{phase: authSuccess, result: row})
	selected, _ := m.account()
	if m.panel != accounts || m.busy != "" || selected.Name != row.Name || selected.Status != profiles.Live ||
		m.search.Value() != "" || !strings.Contains(m.notice, "Signed in") {
		t.Fatalf("sign-in did not return to the selected live account: %+v", selected)
	}
	m.panel, m.target = signInPrompt, selected.Name
	m, _ = m.startSignIn()
	m, _ = m.key(tea.KeyMsg{Type: tea.KeyCtrlC})
	if !errors.Is(m.auth.ctx.Err(), context.Canceled) {
		t.Fatal("Ctrl+C did not cancel authentication")
	}
	m, _ = m.update(signInEvent{phase: authCancelled, err: context.Canceled})
	selected, _ = m.account()
	if m.panel != accounts || m.auth.cancel != nil || selected.Status != profiles.Live || !strings.Contains(m.issue, "cancelled") {
		t.Fatal("cancelled sign-in did not restore the previous dashboard")
	}
}

func testManager() manager {
	m := newManager(ManagementOptions{Version: "0.2.0"})
	m.renderer = lipgloss.NewRenderer(io.Discard)
	m.renderer.SetColorProfile(termenv.TrueColor)
	m.plainTerminal = false
	m.providerVersion = "1.5.27"
	m.now = time.Date(2026, 12, 9, 7, 0, 0, 0, time.UTC)
	m.rows = testRows(m.now, 32)
	m.selectName("profile-1")
	return m
}

func TestManagerLayouts(t *testing.T) {
	tests := []struct {
		name, want string
		configure  func(*manager)
	}{
		{"dashboard", "Provider α 模型", func(*manager) {}},
		{"add", "Add account", func(m *manager) { *m, _ = m.beginForm(addForm, "") }},
		{"rename", "Rename account", func(m *manager) { *m, _ = m.beginForm(renameForm, "profile-1") }},
		{"sign-in", "Google sign-in", func(m *manager) { m.panel, m.target = signInPrompt, "profile-1" }},
		{"remove", "Remove account", func(m *manager) { m.panel, m.target = removePrompt, "profile-1" }},
		{"settings", "Automatic refresh", func(m *manager) { m.panel, m.draft = settingsPanel, m.preferences }},
		{"help", "Keyboard shortcuts", func(m *manager) { m.panel = shortcuts }},
		{"overview", "All accounts", func(m *manager) { m.panel = overview }},
		{"dependency", "Set up Antigravity", func(m *manager) { m.providerVersion, m.dependencyErr = "", agy.ErrNotInstalled }},
		{"install", "Install Antigravity", func(m *manager) { m.panel, m.providerVersion = installPrompt, "" }},
		{"loading", "Checking setup", func(m *manager) { m.providerVersion, m.busy = "", "Checking setup" }},
		{"empty", "Add your first account", func(m *manager) { m.rows = nil }},
		{"error", "Data unavailable", func(m *manager) { m.providerVersion, m.storageErr = "", errors.New("private diagnostic details") }},
	}
	sizes := []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 100, Height: 30}, {Width: 120, Height: 40},
		{Width: 160, Height: 50}, {Width: 200, Height: 60}, {Width: 80, Height: 24}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := testManager()
			tt.configure(&m)
			for _, size := range sizes {
				m, _ = m.update(size)
				lines := strings.Split(m.View(), "\n")
				if len(lines) != size.Height {
					t.Fatalf("%dx%d rendered %d rows", size.Width, size.Height, len(lines))
				}
				for i, line := range lines {
					if !utf8.ValidString(line) || ansi.StringWidth(line) != size.Width {
						t.Fatalf("%dx%d, row %d has width %d: %q", size.Width, size.Height, i, ansi.StringWidth(line), line)
					}
				}
				plain := ansi.Strip(strings.Join(lines, "\n"))
				if !strings.Contains(plain, tt.want) || strings.Contains(plain, "private diagnostic") {
					t.Fatalf("%dx%d rendered unexpected content:\n%s", size.Width, size.Height, plain)
				}
				if strings.TrimSpace(ansi.Strip(lines[len(lines)-1])) == "" {
					t.Fatal("footer was not pinned to the bottom")
				}
			}
		})
	}
}

func TestSearchMouseAndQuotaScroll(t *testing.T) {
	m := testManager()
	m, _ = m.update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m, _ = m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m, _ = m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("profile-2")})
	m, _ = m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.matching()) != 11 || m.searching {
		t.Fatal("filter was not applied")
	}
	sidebar := m.layout().sidebar
	m, _ = m.mouse(tea.MouseMsg{X: 4, Y: sidebar.y + 3, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if row, _ := m.account(); row.Name != "profile-20" {
		t.Fatalf("mouse chose %q", row.Name)
	}
	m, _ = m.key(tea.KeyMsg{Type: tea.KeyEsc})
	if len(m.matching()) != 32 {
		t.Fatal("escape did not clear the filter")
	}
	m, _ = m.update(tea.WindowSizeMsg{Width: 80, Height: 24})
	quota := m.layout().quota
	m, _ = m.mouse(tea.MouseMsg{X: quota.x + 4, Y: quota.y + 2, Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress})
	if m.quotaOffset == 0 || !m.quotaFocus {
		t.Fatal("scroll wheel did not scroll the quota pane")
	}
	layout := m.layout()
	first, ok := layout.footerKey(1, layout.statusY+1)
	if !ok || first.String() != "/" {
		t.Fatal("footer binding was not clickable")
	}
}

func TestCountdownRefreshAndFallback(t *testing.T) {
	m := testManager()
	m.watchOnly = true
	m, _ = m.update(loaded{results: m.rows, at: m.now})
	m.syncSchedule()
	for _, p := range m.schedule.Profiles {
		p.Pending = -1
		p.LastAttemptAt = m.now
	}
	m, _ = m.update(tick(m.now.Add(time.Second)))
	if m.busy != "" || !strings.Contains(m.View(), "29s") {
		t.Fatal("countdown tick did not update independently of quota")
	}
	m.now = m.now.Add(31 * time.Second)
	_ = m.dispatch()
	if m.schedule.Active != 2 {
		t.Fatal("scheduled refresh did not start")
	}
	m, _ = m.update(loaded{results: m.rows, at: m.now})
	for _, p := range m.schedule.Profiles {
		if p.InProgress {
			m.schedule.complete(refreshed{Request: refreshRequest{ID: p.ID, At: m.now}, Result: p.Result, At: m.now})
		}
	}
	m, _ = m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	if m.schedule.Active == 0 {
		t.Fatal("manual refresh did not start")
	}
	m.preferences.ASCII = true
	m.renderer.SetColorProfile(termenv.Ascii)
	plain := m.View()
	if strings.ContainsAny(plain, "\x1b╭─▌█░") || !strings.Contains(plain, "#") || !strings.Contains(plain, "50.0%") {
		t.Fatalf("ASCII fallback lacks quota or contains styling:\n%s", plain)
	}
}

func TestQuotaUsesRealUnitsAndSemanticColors(t *testing.T) {
	tm := testManager().palette()
	for _, tc := range []struct {
		fraction float64
		color    lipgloss.Style
	}{{.83, tm.success}, {.50, tm.info}, {.30, tm.info}, {.2, tm.warning}, {.10, tm.warning}, {.05, tm.danger}} {
		bar, label, style := meter(tm, agy.Bucket{Fraction: &tc.fraction}, 20)
		if ansi.StringWidth(bar) != 20 || style.Render(label) != tc.color.Render(label) {
			t.Fatalf("incorrect meter for %v", tc.fraction)
		}
	}
	count := int64(43)
	bar, label, _ := meter(tm, agy.Bucket{Count: &count}, 20)
	if bar != "" || label != "43 left" {
		t.Fatal("count-only quota was presented as a percentage")
	}
}

func TestFormAndConfirmationTransitions(t *testing.T) {
	m := testManager()
	m, _ = m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m, _ = m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if m.panel != addForm || m.input.Value() != "q" {
		t.Fatal("the global quit shortcut handled text typed in the form")
	}
	m, _ = m.key(tea.KeyMsg{Type: tea.KeyEsc})
	m, _ = m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	cancelled, _ := m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if cancelled.panel != accounts || cancelled.busy != "" {
		t.Fatal("remove confirmation did not start with Cancel selected")
	}
	m, _ = m.key(tea.KeyMsg{Type: tea.KeyLeft})
	m, command := m.key(tea.KeyMsg{Type: tea.KeyEnter})
	if m.busy != "Removing account" || command == nil {
		t.Fatal("confirmed removal did not schedule a command")
	}
}

func TestDashboardSnapshot(t *testing.T) {
	m := testManager()
	m.width, m.height = 80, 24
	m.now = time.Date(2026, 12, 9, 7, 0, 0, 0, time.Local)
	m.rows = testRows(m.now, 4)[:2]
	rows := strings.Split(ansi.Strip(m.View()), "\n")
	for i := range rows {
		rows[i] = strings.TrimRight(rows[i], " ")
	}
	actual := strings.Join(rows, "\n") + "\n"
	path := filepath.Join("testdata", "dashboard-80.golden")
	if os.Getenv("UPDATE_GRAVITYQUOTA_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(actual), 0644); err != nil {
			t.Fatal(err)
		}
	}
	expected, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if actual != strings.ReplaceAll(string(expected), "\r\n", "\n") {
		t.Fatalf("dashboard snapshot changed:\n%s", actual)
	}
}

func TestTerminalColorProfiles(t *testing.T) {
	for _, tc := range []struct {
		profile termenv.Profile
		code    string
	}{{termenv.TrueColor, "\x1b[38;2;"}, {termenv.ANSI256, "\x1b[38;5;"}, {termenv.Ascii, ""}} {
		m := testManager()
		m.renderer.SetColorProfile(tc.profile)
		bar, _, _ := meter(m.palette(), agy.Bucket{Fraction: m.rows[0].Snapshot.Groups[0].Buckets[0].Fraction}, 16)
		if tc.code == "" {
			if strings.Contains(bar, "\x1b") || !strings.Contains(bar, "█") {
				t.Fatal("monochrome erased Unicode or emitted color escapes")
			}
		} else if !strings.Contains(bar, tc.code) {
			t.Fatalf("progress bar lacks %s color", tc.profile.Name())
		}
	}
}

func BenchmarkManagerView32Profiles(b *testing.B) {
	m := testManager()
	m.width, m.height = 120, 40
	b.ReportAllocs()
	for b.Loop() {
		_ = m.View()
	}
}

func BenchmarkManagerViewProfileScales(b *testing.B) {
	for _, count := range []int{1, 5, 10, 20, 50, 100, 500} {
		b.Run(fmt.Sprintf("%d", count), func(b *testing.B) {
			m := testManager()
			m.rows = testRows(m.now, count)
			m.selectName("profile-1")
			m.width, m.height = 120, 40
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				_ = m.View()
			}
		})
	}
}

func testRows(now time.Time, count int) []profiles.Result {
	reset, fraction := now.Add(30*time.Second), 0.5
	buckets := []agy.Bucket{
		{Name: "Weekly budget", Window: "weekly", Fraction: &fraction, Reset: &reset},
		{Name: "Short window", Window: "5h", Fraction: &fraction},
	}
	snapshot := &agy.Snapshot{FetchedAt: now, Groups: []agy.Group{
		{Name: "Provider α 模型", Buckets: buckets},
		{Name: "Provider long-window allocation", Buckets: buckets},
		{Name: "Provider shared allocation", Buckets: buckets},
	}}
	results := make([]profiles.Result, count)
	for i := range results {
		results[i] = profiles.Result{Name: fmt.Sprintf("profile-%d", i+1), Status: profiles.Live, Snapshot: snapshot}
	}
	if len(results) > 1 {
		results[1].Status = profiles.Cached
	}
	if len(results) > 2 {
		results[2].Status = profiles.Stale
	}
	if len(results) > 3 {
		results[3].Status, results[3].NeedsLogin, results[3].Snapshot = profiles.Unavailable, true, nil
	}
	return results
}
