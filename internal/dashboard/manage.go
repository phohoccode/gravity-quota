package dashboard

import (
	"context"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"gravityquota/internal/agy"
	"gravityquota/internal/alerts"
	"gravityquota/internal/buildinfo"
	"gravityquota/internal/history"
	"gravityquota/internal/profiles"
	"gravityquota/internal/tray"
)

type ManagementOptions struct {
	Root, Binary string
	Timeout, TTL time.Duration
	Workers      int
}

const dashboardTitle = buildinfo.ProductName

func Manage(ctx context.Context, options ManagementOptions) error {
	m := newManager(options)
	m.busy = "Checking setup"
	return runManager(ctx, m)
}

func Watch(ctx context.Context, svc profiles.Service, names []string, interval time.Duration, providerVersion string) error {
	m := newManager(ManagementOptions{})
	m.svc, m.names, m.providerVersion = svc, names, providerVersion
	if svc.Store.Root != "" {
		if settings, err := svc.Store.LoadDashboardSettings(ctx); err == nil {
			m.preferences = settings
		}
	}
	m.preferences.Interval = interval
	m.preferences.Mode = "fixed"
	m.watchOnly, m.busy = true, "Loading quota"
	return runManager(ctx, m)
}

func runManager(ctx context.Context, m manager) error {
	if m.notifier == nil {
		m.notifier = alerts.NotifierFunc(alerts.SendToast)
	}
	output := termenv.NewOutput(os.Stdout)
	restore, err := termenv.EnableVirtualTerminalProcessing(output)
	if err == nil && restore != nil {
		defer restore()
	}
	m.renderer = lipgloss.NewRenderer(os.Stdout)
	profile := output.EnvColorProfile()
	if strings.EqualFold(os.Getenv("TERM"), "dumb") {
		profile = termenv.Ascii
	}
	m.renderer.SetColorProfile(profile)
	ctx, cancel := context.WithCancel(ctx)
	m.ctx, m.jobs = ctx, new(sync.RWMutex)
	defer func() {
		cancel()
		m.jobs.Lock()
		//lint:ignore SA2001 This lock barrier waits for the active worker before leaving the TUI.
		m.jobs.Unlock()
	}()
	finalModel, err := tea.NewProgram(m, tea.WithOutput(os.Stdout), tea.WithAltScreen(), tea.WithReportFocus(), tea.WithMouseCellMotion(), tea.WithContext(ctx)).Run()
	contextErr := ctx.Err()
	cancel()
	m.jobs.Lock()
	//lint:ignore SA2001 Wait for refresh workers before closing their collector.
	m.jobs.Unlock()
	if final, ok := finalModel.(manager); ok {
		_ = final.svc.CloseHistory()
	}
	if contextErr != nil {
		return contextErr
	}
	return err
}

type panel int

const (
	accounts panel = iota
	installPrompt
	addForm
	renameForm
	signInPrompt
	removePrompt
	settingsPanel
	shortcuts
	overview
	aboutPanel
	analyticsPanel
	historyClearPrompt
	actionsMenu
)

type manager struct {
	ctx                         context.Context
	jobs                        *sync.RWMutex
	schedule                    *scheduler
	options                     ManagementOptions
	svc                         profiles.Service
	notifier                    alerts.Notifier
	names                       []string
	watchOnly                   bool
	providerVersion             string
	storageErr, dependencyErr   error
	panel                       panel
	busy, issue, notice, target string
	rows                        []profiles.Result
	selected, quotaOffset       int
	search, input               textinput.Model
	searching                   bool
	quotaFocus                  bool
	renderer                    *lipgloss.Renderer
	monochrome                  *lipgloss.Renderer
	plainTerminal               bool
	spinner                     spinner.Model
	preferences, draft          profiles.DashboardSettings
	settingIndex                int
	actionIndex                 int
	confirmation                *huh.Confirm
	retainHistory               bool
	auth                        authentication
	aboutOffset                 int
	aboutReturn                 panel
	analytics                   analyticsState
	clearAllHistory             bool
	overviewOffset              int
	now                         time.Time
	width, height               int
}

func newManager(options ManagementOptions) manager {
	r := lipgloss.DefaultRenderer()
	monochrome := lipgloss.NewRenderer(io.Discard)
	monochrome.SetColorProfile(termenv.Ascii)
	input := textinput.New()
	input.Prompt, input.CharLimit = "", 32
	input.Validate = func(s string) error {
		if strings.ContainsFunc(s, func(r rune) bool {
			return r != '-' && (r < 'a' || r > 'z') && (r < '0' || r > '9')
		}) {
			return errors.New("use lowercase letters, numbers and hyphens")
		}
		return nil
	}
	search := textinput.New()
	search.Prompt, search.Placeholder, search.CharLimit = "", "Filter by profile name", 64
	return manager{
		options: options, renderer: r, monochrome: monochrome, plainTerminal: asciiTerminal(),
		spinner: spinner.New(spinner.WithSpinner(spinner.Spinner{Frames: []string{"|", "/", "-", "\\"}, FPS: time.Second / 8})),
		input:   input, search: search, selected: -1, now: time.Now(),
		preferences: profiles.DashboardSettings{Interval: profiles.DefaultRefreshInterval, Mode: "adaptive", History: history.DefaultConfig(false), Alerts: alerts.DefaultConfig()},
	}
}

type tick time.Time

type loaded struct {
	results []profiles.Result
	err     error
	at      time.Time
}

type setupResult struct {
	history                              *history.Manager
	rows                                 []profiles.Result
	store                                profiles.Store
	client                               agy.Client
	version                              string
	names                                []string
	preferences                          profiles.DashboardSettings
	configErr, storageErr, dependencyErr error
}

type installResult struct{ err error }
type alertTestResult struct{ err error }
type trayLaunchResult struct{ err error }
type preferencesSaved struct {
	err     error
	history *history.Manager
}
type accountChange struct {
	result profiles.Result
	form   panel
	name   string
	err    error
}

func (m manager) Init() tea.Cmd {
	load := m.setup()
	if m.watchOnly {
		load = m.job(0, func(ctx context.Context) tea.Msg {
			names := m.names
			var err error
			if len(names) == 0 {
				names, err = m.svc.List(ctx)
			}
			if err != nil {
				return loaded{err: err}
			}
			rows, err := m.svc.CachedResults(ctx, names)
			return loaded{results: rows, err: err, at: time.Now()}
		})
	}
	return tea.Batch(load, m.clock(), m.spinner.Tick, tea.SetWindowTitle(dashboardTitle))
}

func (m manager) job(limit time.Duration, work func(context.Context) tea.Msg) tea.Cmd {
	return func() tea.Msg {
		m.jobs.Lock()
		defer m.jobs.Unlock()
		if m.ctx.Err() != nil {
			return nil
		}
		if limit == 0 {
			return work(m.ctx)
		}
		ctx, cancel := context.WithTimeout(m.ctx, limit)
		defer cancel()
		return work(ctx)
	}
}

func (m manager) setup() tea.Cmd {
	return m.job(m.options.Timeout, func(ctx context.Context) tea.Msg {
		_ = m.svc.CloseHistory()
		var result setupResult
		result.store, result.storageErr = profiles.Open(m.options.Root)
		if result.storageErr == nil {
			result.names, result.storageErr = result.store.List(ctx)
		}
		if result.storageErr == nil {
			result.preferences, result.configErr = result.store.LoadDashboardSettings(ctx)
			svc := profiles.Service{Store: result.store, TTL: m.options.TTL}
			result.rows, result.storageErr = svc.CachedResults(ctx, result.names)
			result.client, result.version, result.dependencyErr = agy.Ready(ctx, m.options.Binary)
			result.history = result.store.HistoryManager(result.preferences.History, result.version)
		}
		return result
	})
}

func (m manager) clock() tea.Cmd {
	return tea.Tick(time.Second, func(now time.Time) tea.Msg { return tick(now) })
}

func (m manager) change(form panel, name string) tea.Cmd {
	if m.schedule != nil {
		for _, p := range m.schedule.Profiles {
			if p.Name == m.target || (form == removePrompt && p.Name == name) {
				p.Generation++
				if p.Cancel != nil {
					p.Cancel()
				}
				p.InProgress = false
				p.Pending = -1
			}
		}
	}
	return m.job(m.options.Timeout, func(ctx context.Context) tea.Msg {
		var err error
		switch form {
		case addForm:
			err = m.svc.Add(ctx, name)
		case renameForm:
			err = m.svc.Rename(ctx, m.target, name)
		case removePrompt:
			err = m.svc.RemoveWithHistory(ctx, name, m.retainHistory)
		}
		var row profiles.Result
		if err == nil && form != removePrompt {
			var rows []profiles.Result
			rows, err = m.svc.CachedResults(ctx, []string{name})
			if len(rows) > 0 {
				row = rows[0]
			}
		}
		return accountChange{form: form, name: name, err: err, result: row}
	})
}

func (m manager) savePreferences() tea.Cmd {
	return m.job(m.options.Timeout, func(ctx context.Context) tea.Msg {
		if err := m.svc.SaveDashboardSettings(ctx, m.draft); err != nil {
			return preferencesSaved{err: err}
		}
		_ = m.svc.CloseHistory()
		return preferencesSaved{history: m.svc.Store.HistoryManager(m.draft.History, m.providerVersion)}
	})
}

func (m manager) ready() bool { return m.providerVersion != "" }

func (m manager) account() (profiles.Result, bool) {
	if m.selected < 0 || m.selected >= len(m.rows) {
		return profiles.Result{}, false
	}
	return m.rows[m.selected], true
}

func (m manager) matching() []int {
	filter := strings.ToLower(strings.TrimSpace(m.search.Value()))
	matches := make([]int, 0, len(m.rows))
	for i, row := range m.rows {
		if strings.Contains(strings.ToLower(row.Name), filter) {
			matches = append(matches, i)
		}
	}
	return matches
}

func (m *manager) selectName(name string) {
	m.selected = -1
	for _, i := range m.matching() {
		if m.selected < 0 || m.rows[i].Name == name {
			m.selected = i
		}
		if m.rows[i].Name == name {
			return
		}
	}
}

func (m manager) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	metadataNavigation := false
	switch msg.(type) {
	case tea.KeyMsg, tea.MouseMsg:
		metadataNavigation = localPanel(m.panel) || localPanel(next.panel)
	}
	switch msg.(type) {
	case tick, tea.KeyMsg, tea.MouseMsg, tea.FocusMsg, tea.BlurMsg, setupResult, loaded, refreshed, accountChange, preferencesSaved, signInEvent:
		if !metadataNavigation {
			cmd = tea.Batch(cmd, next.dispatch())
		}
	}
	if m.busy == "" && next.busy != "" {
		cmd = tea.Batch(cmd, next.spinner.Tick)
	}
	return next, cmd
}

func (m manager) update(msg tea.Msg) (manager, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.FocusMsg:
		m.syncSchedule()
		wasUnfocused := m.schedule.Unfocused
		m.schedule.Unfocused = false
		if wasUnfocused && m.preferences.Mode == "adaptive" {
			if r, ok := m.account(); ok {
				p := m.schedule.Profiles[resultID(r)]
				if p != nil && !p.InProgress && m.now.Sub(p.lastSuccess()) >= 30*time.Second {
					p.NextRefreshAt = m.now
					p.Pending = 2
					p.QueuedAt = m.now
				}
			}
		}
	case tea.BlurMsg:
		m.syncSchedule()
		m.schedule.Unfocused = true
	case refreshed:
		if m.schedule != nil && m.schedule.complete(msg) {
			p := m.schedule.Profiles[msg.Request.ID]
			m.rows = slices.Clone(m.rows)
			for i, r := range m.rows {
				if resultID(r) == p.ID {
					m.rows[i] = p.Result
					break
				}
			}
			return m, m.evaluateAlertsCmd(m.rows)
		}
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.sizeInputs()
	case tea.KeyMsg:
		return m.key(msg)
	case tea.MouseMsg:
		return m.mouse(msg)
	case spinner.TickMsg:
		if m.busy != "" {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
	case tick:
		m.now = time.Time(msg)
		if m.panel == analyticsPanel && !m.analytics.loading && m.svc.History != nil && m.svc.History.Health().Written != m.analytics.lastWritten {
			return m, tea.Batch(m.clock(), m.loadAnalytics())
		}
		return m, m.clock()
	case analyticsLoaded:
		if msg.generation == m.analytics.generation {
			m.analytics.loading = false
			if msg.err != nil {
				switch {
				case errors.Is(msg.err, history.ErrTruncated):
					m.analytics.issue = "History query reached its safety limit; choose a smaller range."
				case errors.Is(msg.err, context.DeadlineExceeded):
					m.analytics.issue = "History query timed out; choose a smaller range."
				case errors.Is(msg.err, context.Canceled):
					m.analytics.issue = "History query canceled."
				default:
					m.analytics.issue = "Local history could not be read; check storage or run maintenance."
				}
			} else {
				cancel := m.analytics.cancel
				page, offset, control := m.analytics.page, m.analytics.offset, m.analytics.control
				notice := m.analytics.notice
				m.analytics = msg.state
				m.analytics.page, m.analytics.offset, m.analytics.control = page, offset, control
				m.analytics.notice = notice
				m.analytics.loading = false
				m.analytics.cancel = cancel
			}
		}
	case historyStatsLoaded:
		if msg.err == nil {
			m.analytics.stats = &msg.stats
		}
	case historyExported:
		if msg.err != nil {
			m.analytics.notice = "Export failed; existing files were preserved."
		} else {
			m.analytics.notice = "Exported locally: " + msg.path
		}
	case historyCleared:
		m.busy = ""
		m.panel = analyticsPanel
		m.analytics.reports = nil
		if msg.err != nil {
			m.analytics.issue = "History could not be cleared. Credentials were not changed."
			return m, nil
		}
		m.analytics.notice = "History cleared. This is logical deletion, not forensic erasure."
		return m, m.loadAnalytics()
	case setupResult:
		previous, _ := m.account()
		m.svc = profiles.Service{Store: msg.store, Client: msg.client, Timeout: m.options.Timeout, TTL: m.options.TTL, Workers: m.options.Workers, History: msg.history}
		m.storageErr, m.dependencyErr, m.providerVersion = msg.storageErr, msg.dependencyErr, msg.version
		if msg.preferences.Interval > 0 {
			m.preferences = msg.preferences
		}
		if msg.configErr != nil {
			m.notice = "Using default preferences. Open Settings to save them."
		}
		m.rows = make([]profiles.Result, 0, len(msg.names))
		m.rows = msg.rows
		targetName := previous.Name
		if targetName == "" {
			targetName = m.preferences.TrayFocus
		}
		m.selectName(targetName)
		m.busy = ""
		return m, m.evaluateAlertsCmd(m.rows)
	case alertTestResult:
		m.busy = ""
		if msg.err != nil {
			m.issue = "Test alert failed: " + msg.err.Error()
		} else {
			m.issue = ""
			m.notice = "Test notification sent."
		}
	case trayLaunchResult:
		m.busy = ""
		if msg.err != nil {
			m.issue = "Could not start system tray: " + msg.err.Error()
			return m, nil
		}
		return m, tea.Quit
	case installResult:
		m.busy = ""
		if msg.err != nil {
			m.issue = "Installation failed. Check your internet connection and try again."
		} else {
			m.panel, m.busy, m.notice = accounts, "Checking setup", "Antigravity installed."
			return m, m.setup()
		}
	case loaded:
		m.busy = ""
		if msg.err != nil {
			m.issue = "Quota could not be loaded. Press R to try again."
		} else {
			previous, _ := m.account()
			m.rows = msg.results
			m.selectName(previous.Name)
			return m, m.evaluateAlertsCmd(m.rows)
		}
	case accountChange:
		return m.changed(msg)
	case signInEvent:
		return m.updateSignIn(msg)
	case preferencesSaved:
		m.busy = ""
		if msg.err != nil {
			m.issue = "Preferences could not be saved. Try again or press Esc to go back."
		} else {
			m.preferences, m.panel, m.notice = m.draft, accounts, "Preferences saved."
			if msg.history != nil {
				m.svc.History = msg.history
			}
			if m.schedule != nil {
				for _, p := range m.schedule.Profiles {
					p.Pending = -1
					p.NextRefreshAt = m.now.Add(m.preferences.Interval)
				}
			}
		}
	default:
		return m.updateInput(msg)
	}
	return m, nil
}

func (m manager) changed(msg accountChange) (manager, tea.Cmd) {
	m.busy = ""
	if msg.err != nil {
		switch {
		case strings.Contains(msg.err.Error(), "already exists"):
			m.issue = "That name is already in use. Choose another."
		case strings.Contains(msg.err.Error(), "profile names"):
			m.issue = "Start with a letter or number and use up to 32 characters."
		default:
			m.issue = "The profile could not be changed. Try again or press Esc to go back."
		}
		return m, nil
	}
	m.panel, m.quotaOffset = accounts, 0
	m.rows = slices.Clone(m.rows)
	switch msg.form {
	case addForm:
		row := msg.result
		if row.Name == "" {
			row = profiles.Result{Name: msg.name, Status: profiles.Unavailable, NeedsLogin: true}
		}
		m.rows = append(m.rows, row)
		m.sortProfiles()
		m.search.SetValue("")
		m.selectName(msg.name)
		m.panel, m.target = signInPrompt, msg.name
		return m, nil
	case renameForm:
		m.rows[m.selected].Name = msg.name
		m.search.SetValue("")
		m.sortProfiles()
		m.selectName(msg.name)
		m.notice = "Account renamed."
	case removePrompt:
		m.rows = slices.Delete(m.rows, m.selected, m.selected+1)
		m.selectName("")
		m.notice = "Account removed."
	}
	return m, nil
}

func (m *manager) sortProfiles() {
	slices.SortFunc(m.rows, func(a, b profiles.Result) int { return strings.Compare(a.Name, b.Name) })
}

func (m manager) evaluateAlertsCmd(rows []profiles.Result) tea.Cmd {
	if m.svc.Store.Root == "" || len(rows) == 0 || m.notifier == nil {
		return nil
	}
	snapshot := slices.Clone(rows)
	cfg := m.preferences.Alerts
	store := m.svc.Store
	notifier := m.notifier
	return m.job(15*time.Second, func(ctx context.Context) tea.Msg {
		events, err := store.EvaluateAlerts(ctx, cfg, time.Now(), snapshot)
		if err != nil || len(events) == 0 {
			return nil
		}
		title, body := alerts.FormatToast(events)
		if title != "" || body != "" {
			_ = notifier.Notify(ctx, title, body)
		}
		return nil
	})
}

func (m manager) sendTestAlert() tea.Cmd {
	notifier := m.notifier
	if notifier == nil {
		notifier = alerts.NotifierFunc(alerts.SendToast)
	}
	return m.job(15*time.Second, func(ctx context.Context) tea.Msg {
		err := notifier.Notify(ctx, "GravityQuota · Test notification", "Desktop alerts are working on this device.")
		return alertTestResult{err: err}
	})
}

func (m manager) launchTray() tea.Cmd {
	selectedName := ""
	if row, ok := m.account(); ok {
		selectedName = row.Name
	}
	opts := tray.Options{
		Root:    m.options.Root,
		Binary:  m.options.Binary,
		Account: selectedName,
		Timeout: m.options.Timeout,
		TTL:     m.options.TTL,
		Workers: m.options.Workers,
		Detach:  true,
	}
	store := m.svc.Store
	return m.job(15*time.Second, func(ctx context.Context) tea.Msg {
		if store.Root != "" {
			if settings, err := store.LoadDashboardSettings(ctx); err == nil {
				settings.TrayFocus = selectedName
				_ = store.SaveDashboardSettings(ctx, settings)
			}
			unlock, err := store.LockTray(ctx)
			if errors.Is(err, profiles.ErrTrayRunning) {
				tray.NotifyReload(store.Root)
				return trayLaunchResult{}
			}
			if err != nil {
				return trayLaunchResult{err: err}
			}
			unlock()
		}
		return trayLaunchResult{err: tray.LaunchDetached(opts)}
	})
}
