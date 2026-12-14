package dashboard

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"

	"gravityquota/internal/agy"
	"gravityquota/internal/alerts"
	"gravityquota/internal/profiles"
)

func (m manager) key(key tea.KeyMsg) (manager, tea.Cmd) {
	name := key.String()
	if m.auth.cancel != nil {
		if name == "esc" || name == "ctrl+c" {
			m.auth.cancel()
			m.busy = "Cancelling sign-in"
		}
		return m, nil
	}
	if name == "ctrl+c" {
		return m, tea.Quit
	}
	if m.panel == addForm || m.panel == renameForm {
		return m.formKey(key)
	}
	if m.searching && m.panel == accounts {
		return m.searchKey(key)
	}
	if name == "q" {
		return m, tea.Quit
	}
	if name == "f4" && (m.panel == accounts || m.panel == settingsPanel || m.panel == shortcuts) {
		return m.openAnalytics()
	}
	if name == "f3" && (m.panel == accounts || m.panel == settingsPanel || m.panel == shortcuts) {
		m.aboutReturn = m.panel
		m.panel = aboutPanel
		m.aboutOffset = 0
		return m, nil
	}
	if m.panel != accounts {
		return m.dialogKey(name)
	}

	switch name {
	case "o":
		if len(m.rows) > 0 {
			m.panel, m.overviewOffset = overview, 0
			return m, nil
		}
	case "?", "f1":
		m.panel = shortcuts
		return m, nil
	case "s", "f2":
		if !m.watchOnly && m.storageErr == nil && m.svc.Root != "" {
			m.panel, m.draft, m.settingIndex, m.issue = settingsPanel, m.preferences, 0, ""
			return m, m.loadHistoryStats()
		}
		return m, nil
	case "t":
		if !m.watchOnly && m.busy == "" && m.storageErr == nil && m.svc.Root != "" {
			m.busy, m.issue = "Starting system tray", ""
			return m, m.launchTray()
		}
		return m, nil
	case "m":
		if !m.watchOnly && m.busy == "" && m.ready() && len(m.rows) > 0 {
			m.panel, m.actionIndex, m.issue = actionsMenu, 0, ""
		}
		return m, nil
	case "tab", "shift+tab":
		m.quotaFocus = !m.quotaFocus
		return m, nil
	case "/":
		if len(m.rows) > 0 {
			m.searching, m.quotaFocus = true, false
			m.sizeInputs()
			cmd := m.search.Focus()
			return m, cmd
		}
	case "esc":
		if m.watchOnly && m.search.Value() == "" {
			return m, tea.Quit
		}
		m.search.SetValue("")
		previous, _ := m.account()
		m.selectName(previous.Name)
	case "up", "k", "down", "j", "pgup", "pgdown":
		step := 1
		if name == "up" || name == "k" || name == "pgup" {
			step = -1
		}
		if name == "pgup" || name == "pgdown" {
			step *= max(1, m.layout().quota.contentHeight()-2)
		}
		if m.quotaFocus || name == "pgup" || name == "pgdown" {
			m.scrollQuota(step)
		} else {
			m.moveSelection(step)
		}
		return m, nil
	}

	if m.busy != "" {
		return m, nil
	}
	if !m.ready() {
		if name == "r" {
			m.busy, m.issue = "Checking setup", ""
			return m, m.setup()
		}
		if (name == "enter" || name == "i") && m.storageErr == nil && errors.Is(m.dependencyErr, agy.ErrNotInstalled) {
			return m.beginConfirmation(installPrompt, "Install")
		}
		return m, nil
	}
	if (name == "r" || name == "R") && len(m.rows) > 0 {
		return m.manualRefresh(name == "R")
	}
	if m.watchOnly {
		return m, nil
	}
	row, selected := m.account()
	switch name {
	case "a":
		return m.beginForm(addForm, "")
	case "enter", "l":
		if len(m.rows) == 0 {
			return m.beginForm(addForm, "")
		}
		if selected {
			m.panel, m.target, m.issue = signInPrompt, row.Name, ""
		}
	case "n":
		if selected {
			return m.beginForm(renameForm, row.Name)
		}
	case "d", "delete":
		if selected {
			m.target = row.Name
			return m.beginConfirmation(removePrompt, "Remove")
		}
	}
	return m, nil
}

func (m manager) dialogKey(key string) (manager, tea.Cmd) {
	if m.panel == analyticsPanel {
		return m.analyticsKey(key)
	}
	if m.panel == historyClearPrompt && key == "a" {
		m.clearAllHistory = !m.clearAllHistory
		return m, nil
	}
	if m.panel == aboutPanel {
		switch key {
		case "esc":
			m.panel = m.aboutReturn
		case "up", "k", "pgup":
			m.aboutOffset = max(0, m.aboutOffset-1)
		case "down", "j", "pgdown":
			m.aboutOffset = min(max(0, len(m.aboutLines())-max(1, m.layout().body.height-4)), m.aboutOffset+1)
		}
		return m, nil
	}

	if key == "esc" || (key == "n" && (m.panel == installPrompt || m.panel == removePrompt || m.panel == historyClearPrompt)) {
		if m.panel == historyClearPrompt {
			m.panel = analyticsPanel
			return m, nil
		}
		if m.busy == "" || m.busy == "Refreshing quota" || m.panel == shortcuts {
			m.panel, m.issue = accounts, ""
		}
		return m, nil
	}
	if m.busy != "" {
		return m, nil
	}
	if m.confirmation != nil && (m.panel == installPrompt || m.panel == removePrompt || m.panel == historyClearPrompt) {
		switch key {
		case "left", "right", "tab", "shift+tab", " ":
			m.confirmation.Update(tea.KeyMsg{Type: tea.KeyLeft})
			return m, nil
		case "enter":
			if value, _ := m.confirmation.GetValue().(bool); !value {
				destination := accounts
				if m.panel == historyClearPrompt {
					destination = analyticsPanel
				}
				m.panel, m.confirmation = destination, nil
				return m, nil
			}
			key = "y"
		}
	}
	switch m.panel {
	case actionsMenu:
		items := m.actionItems()
		if len(items) == 0 {
			m.panel = accounts
			return m, nil
		}
		switch key {
		case "up", "k", "shift+tab":
			m.actionIndex = (m.actionIndex + len(items) - 1) % len(items)
			return m, nil
		case "down", "j", "tab":
			m.actionIndex = (m.actionIndex + 1) % len(items)
			return m, nil
		case "enter", " ":
			if m.actionIndex >= 0 && m.actionIndex < len(items) {
				return m.runMenuAction(items[m.actionIndex].key)
			}
		case "R", "/", "a", "l", "n", "d":
			return m.runMenuAction(key)
		}
		return m, nil
	case historyClearPrompt:
		if key == "y" {
			if m.analytics.profileID == "" && !m.clearAllHistory {
				m.issue = "Select an account or explicitly choose All history."
				return m, nil
			}
			m.busy = "Clearing history"
			return m, m.clearHistory()
		}
	case overview:
		switch key {
		case "down", "j", "pgdown":
			m.overviewOffset = min(m.overviewOffset+1, max(0, len(m.rows)-1))
		case "up", "k", "pgup":
			m.overviewOffset = max(0, m.overviewOffset-1)
		}
	case installPrompt:
		if key == "y" {
			m.busy, m.issue = "Downloading Antigravity", ""
			return m, m.job(15*time.Minute, func(ctx context.Context) tea.Msg { return installResult{err: agy.Install(ctx)} })
		}
	case signInPrompt:
		if key == "enter" {
			return m.startSignIn()
		}
	case removePrompt:
		if key == "h" {
			m.retainHistory = !m.retainHistory
			return m, nil
		}
		if key == "y" {
			m.busy, m.issue = "Removing account", ""
			return m, m.change(removePrompt, m.target)
		}
	case settingsPanel:
		const totalSettings = 13
		switch key {
		case "up", "shift+tab":
			m.settingIndex = (m.settingIndex + totalSettings - 1) % totalSettings
		case "down", "tab":
			m.settingIndex = (m.settingIndex + 1) % totalSettings
		case "left", "right", " ":
			step := 1
			if key == "left" {
				step = -1
			}
			switch m.settingIndex {
			case 0:
				modes := []string{"adaptive", "fixed", "manual"}
				i := slices.Index(modes, m.draft.Mode)
				m.draft.Mode = modes[(max(i, 0)+step+3)%3]
			case 2:
				m.draft.SkipInitial = !m.draft.SkipInitial
			case 3:
				m.draft.ASCII = !m.draft.ASCII
			case 4:
				m.draft.Monochrome = !m.draft.Monochrome
			case 5:
				m.draft.History.Enabled = !m.draft.History.Enabled
			case 6:
				options := []int{7, 30, 90, 180, 365, 0}
				i := max(0, slices.Index(options, m.draft.History.RetentionDays))
				m.draft.History.RetentionDays = options[(i+step+len(options))%len(options)]
			case 7:
				i := max(0, slices.Index(historyRanges, m.draft.History.DefaultRange))
				m.draft.History.DefaultRange = historyRanges[(i+step+len(historyRanges))%len(historyRanges)]
			case 8:
				m.draft.History.Forecast = !m.draft.History.Forecast
			case 9:
				if m.draft.Alerts.IsMuted(m.now) {
					m.draft.Alerts.MutedUntil = time.Time{}
				} else {
					m.draft.Alerts.Enabled = !m.draft.Alerts.Enabled
				}
			case 10:
				options := alerts.ThresholdOptions
				i := max(0, slices.Index(options, m.draft.Alerts.LowThreshold))
				m.draft.Alerts.LowThreshold = options[(i+step+len(options))%len(options)]
			case 11:
				m.draft.Alerts.NotifyReset = !m.draft.Alerts.NotifyReset
			case 12:
				m.draft.Alerts.NotifyAuth = !m.draft.Alerts.NotifyAuth
			default:
				m.cycleInterval(key == "left")
			}
		case "enter":
			m.busy, m.issue = "Saving preferences", ""
			return m, m.savePreferences()
		case "t":
			m.busy, m.issue = "Sending test alert", ""
			return m, m.sendTestAlert()
		case "c":
			if m.analytics.profileID == "" {
				if row, ok := m.account(); ok {
					m.analytics.profileID = resultID(row)
				}
			}
			return m.beginConfirmation(historyClearPrompt, "Clear history")
		}
	}
	return m, nil
}

func (m manager) beginConfirmation(screen panel, label string) (manager, tea.Cmd) {
	if screen == historyClearPrompt {
		m.clearAllHistory = false
	}
	if screen == removePrompt {
		m.retainHistory = false
	}
	m.panel, m.issue = screen, ""
	confirm := huh.NewConfirm().Affirmative(label).Negative("Cancel")
	confirm.WithKeyMap(huh.NewDefaultKeyMap())
	confirm.WithTheme(m.palette().confirmation())
	m.confirmation = confirm
	cmd := m.confirmation.Focus()
	return m, cmd
}

func (m *manager) cycleInterval(backwards bool) {
	options := [...]time.Duration{15 * time.Second, 30 * time.Second, time.Minute, 2 * time.Minute, 5 * time.Minute, 10 * time.Minute, 15 * time.Minute}
	i := slices.Index(options[:], m.draft.Interval)
	if i < 0 {
		m.draft.Interval = profiles.DefaultRefreshInterval
		return
	}
	step := 1
	if backwards {
		step = -1
	}
	m.draft.Interval = options[(i+step+len(options))%len(options)]
}

func (m manager) beginForm(form panel, target string) (manager, tea.Cmd) {
	m.panel, m.target, m.issue = form, target, ""
	m.input.Placeholder = "e.g. work"
	if form == addForm && len(m.rows) == 0 {
		m.input.Placeholder = "personal"
	}
	m.input.SetValue(target)
	m.input.CursorEnd()
	m.sizeInputs()
	cmd := m.input.Focus()
	return m, cmd
}

func (m manager) formKey(key tea.KeyMsg) (manager, tea.Cmd) {
	switch key.String() {
	case "esc":
		if m.busy == "" || m.busy == "Refreshing quota" {
			m.input.Blur()
			m.panel, m.issue = accounts, ""
		}
		return m, nil
	case "enter":
		if m.busy != "" {
			return m, nil
		}
		name := m.input.Value()
		if m.panel == addForm && name == "" && len(m.rows) == 0 {
			name = "personal"
		}
		if m.input.Err != nil {
			m.issue = m.input.Err.Error()
			return m, nil
		}
		if name == "" || strings.HasPrefix(name, "-") {
			m.issue = "Start the name with a letter or number."
			return m, nil
		}
		m.busy, m.issue = "Saving account", ""
		return m, m.change(m.panel, name)
	}
	if m.busy != "" && m.busy != "Refreshing quota" {
		return m, nil
	}
	if key.Type == tea.KeyRunes {
		key.Runes = []rune(strings.ToLower(string(key.Runes)))
	}
	m.issue = ""
	return m.updateInput(key)
}

func (m manager) searchKey(key tea.KeyMsg) (manager, tea.Cmd) {
	switch key.String() {
	case "esc", "enter", "tab":
		if key.String() == "esc" {
			m.search.SetValue("")
			current, _ := m.account()
			m.selectName(current.Name)
		}
		m.search.Blur()
		m.searching = false
		return m, nil
	case "up", "down":
		step := 1
		if key.String() == "up" {
			step = -1
		}
		m.moveSelection(step)
		return m, nil
	default:
		return m.updateInput(key)
	}
}

func (m manager) updateInput(msg tea.Msg) (manager, tea.Cmd) {
	var cmd tea.Cmd
	if m.searching {
		previous, _ := m.account()
		old := m.search.Value()
		m.search, cmd = m.search.Update(msg)
		if m.search.Value() != old {
			m.selectName(previous.Name)
			m.quotaOffset = 0
		}
	} else if m.panel == addForm || m.panel == renameForm {
		m.input, cmd = m.input.Update(msg)
	}
	return m, cmd
}

func (m *manager) sizeInputs() {
	layout := m.layout()
	m.input.Width = max(6, min(36, layout.width-14))
	m.search.Width = max(4, layout.sidebar.width-13)
}

func (m *manager) moveSelection(step int) {
	matches := m.matching()
	if len(matches) > 0 {
		current := max(0, slices.Index(matches, m.selected))
		m.selected, m.quotaOffset = matches[min(max(0, current+step), len(matches)-1)], 0
	}
}

func (m *manager) scrollQuota(step int) {
	layout := m.layout()
	rows := m.quotaRows(m.palette(), layout.quotaGrid)
	m.quotaOffset = min(max(0, m.quotaOffset+step), max(0, len(rows)-layout.quota.contentHeight()))
}

func (m manager) mouse(msg tea.MouseMsg) (manager, tea.Cmd) {
	mouse := tea.MouseEvent(msg)
	layout := m.layout()
	switch mouse.Button {
	case tea.MouseButtonWheelUp, tea.MouseButtonWheelDown:
		if m.panel != accounts {
			return m, nil
		}
		step := 1
		if mouse.Button == tea.MouseButtonWheelUp {
			step = -1
		}
		if layout.sidebar.contains(mouse.X, mouse.Y) {
			m.quotaFocus = false
			m.moveSelection(step)
		} else if layout.quota.contains(mouse.X, mouse.Y) {
			m.quotaFocus = true
			m.scrollQuota(step * 3)
		}
	case tea.MouseButtonLeft:
		if mouse.Action != tea.MouseActionPress {
			return m, nil
		}
		if key, ok := layout.footerKey(mouse.X, mouse.Y); ok {
			if m.searching && key.String() == "esc" {
				return m.searchKey(key)
			}
			return m.key(key)
		}
		if m.panel == accounts && layout.sidebar.contains(mouse.X, mouse.Y) {
			m.quotaFocus = false
			index := mouse.Y - layout.sidebar.y - 1
			if m.searching || m.search.Value() != "" {
				index--
			}
			list := m.sidebarAccounts(layout.sidebar.height)
			if index >= 0 && index < len(list) {
				m.selected, m.quotaOffset = list[index], 0
			}
		} else if m.panel == accounts && layout.quota.contains(mouse.X, mouse.Y) {
			m.quotaFocus = true
		}
	}
	return m, nil
}

type menuAction struct {
	key, shortcut, label string
}

func (m manager) actionItems() []menuAction {
	items := []menuAction{
		{key: "R", shortcut: "Shift+R", label: "Refresh all accounts"},
		{key: "/", shortcut: "/", label: "Find account"},
		{key: "a", shortcut: "A", label: "Add account"},
	}
	if _, selected := m.account(); selected {
		items = append(items,
			menuAction{key: "l", shortcut: "L", label: "Sign in / re-authenticate"},
			menuAction{key: "n", shortcut: "N", label: "Rename account"},
			menuAction{key: "d", shortcut: "D", label: "Remove account"},
		)
	}
	return items
}

func (m manager) runMenuAction(actionKey string) (manager, tea.Cmd) {
	m.panel = accounts
	row, selected := m.account()
	switch actionKey {
	case "R":
		if len(m.rows) > 0 {
			return m.manualRefresh(true)
		}
	case "/":
		if len(m.rows) > 0 {
			m.searching, m.quotaFocus = true, false
			m.sizeInputs()
			return m, m.search.Focus()
		}
	case "a":
		return m.beginForm(addForm, "")
	case "l":
		if selected {
			m.panel, m.target, m.issue = signInPrompt, row.Name, ""
		}
	case "n":
		if selected {
			return m.beginForm(renameForm, row.Name)
		}
	case "d":
		if selected {
			m.target = row.Name
			return m.beginConfirmation(removePrompt, "Remove")
		}
	}
	return m, nil
}
