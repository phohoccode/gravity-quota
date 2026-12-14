package dashboard

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

type area struct{ x, y, width, height int }

func (a area) contains(x, y int) bool {
	return x >= a.x && x < a.x+a.width && y >= a.y && y < a.y+a.height
}

func (a area) contentWidth() int  { return frameContentWidth(a.width) }
func (a area) contentHeight() int { return frameContentHeight(a.height) }

type binding struct {
	caption, label string
	key            tea.KeyMsg
	disabled       bool
}

func action(key rune, label string) binding {
	return binding{caption: strings.ToUpper(string(key)), label: label, key: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{key}}}
}

func special(key tea.KeyType, caption, label string) binding {
	return binding{caption: caption, label: label, key: tea.KeyMsg{Type: key}}
}

func hint(caption, label string) binding {
	return binding{caption: caption, label: label}
}

func (b binding) width() int { return ansi.StringWidth(b.caption) + 1 + ansi.StringWidth(b.label) }

type screenLayout struct {
	width, height, statusY int
	body, sidebar, quota   area
	quotaGrid              quotaGrid
	footer                 [][]binding
}

func (m manager) layout() screenLayout {
	width, height := m.width, m.height
	if width <= 0 {
		width = 80
	}
	if height <= 0 {
		height = 24
	}
	var footer [][]binding
	var line []binding
	room := width - 2
	for _, b := range m.bindings() {
		if b.width() > room && len(line) != 0 {
			footer = append(footer, line)
			line, room = nil, width-2
		}
		line = append(line, b)
		room -= b.width() + 3
	}
	if len(line) > 0 {
		footer = append(footer, line)
	}
	if len(footer) > max(0, height-4) {
		footer = footer[:max(0, height-4)]
	}
	statusY := max(0, height-1-len(footer))
	bodyY := min(4, statusY)
	if m.panel == analyticsPanel {
		bodyY = min(2, statusY)
	}
	body := area{x: 0, y: bodyY, width: width, height: statusY - bodyY}
	sidebar, quota := area{}, body
	if m.panel == accounts && m.ready() && len(m.rows) > 0 && body.height >= 9 {
		if width >= 94 {
			sidebar = area{x: 0, y: body.y, width: min(36, max(25, width/4)), height: body.height}
			if width >= 140 {
				sidebar.width = 38
			}
			quota.x = sidebar.width + 1
			quota.width = min(116, quota.width-quota.x)
		} else {
			sidebar = area{x: 0, y: body.y, width: width, height: min(6, max(3, 2+len(m.rows)))}
			if m.searching || m.search.Value() != "" {
				sidebar.height = min(7, sidebar.height+1)
			}
			sidebar.height = min(sidebar.height, body.height-4)
			quota.y += sidebar.height
			quota.height -= sidebar.height
		}
	}
	return screenLayout{
		width: width, height: height, body: body, sidebar: sidebar, quota: quota,
		quotaGrid: newQuotaGrid(quota.contentWidth()), statusY: statusY, footer: footer,
	}
}

func (l screenLayout) footerKey(x, y int) (tea.KeyMsg, bool) {
	i := y - l.statusY - 1
	if i < 0 || i >= len(l.footer) {
		return tea.KeyMsg{}, false
	}
	column := 1
	for _, b := range l.footer[i] {
		if x >= column && x < column+b.width() && b.key.Type != 0 && !b.disabled {
			return b.key, true
		}
		column += b.width() + 3
	}
	return tea.KeyMsg{}, false
}

func (m manager) bindings() []binding {
	back := special(tea.KeyEsc, "Esc", "Back")
	enter := func(label string) binding { return special(tea.KeyEnter, "Enter", label) }
	quit, help := action('q', "Quit"), action('?', "Help")
	if m.searching && m.panel == accounts {
		return []binding{enter("Apply"), special(tea.KeyEsc, "Esc", "Clear"), hint("Up/Down", "Select")}
	}
	switch m.panel {
	case analyticsPanel:
		if m.analytics.page != "" {
			return []binding{special(tea.KeyEsc, "Esc", "Analytics"), hint("Up/Down", "Scroll"), hint("PgUp/PgDn", "Page"), quit}
		}
		return []binding{back, special(tea.KeyTab, "Tab", "Filter"), hint("Left/Right", "Change"), action('d', "Data Details"), help, action('e', "Export"), action('s', "Settings"), action('c', "Clear"), quit}
	case historyClearPrompt:
		return []binding{enter("Confirm"), hint("Left/Right", "Choose"), action('a', "Scope"), back}
	case installPrompt:
		y := enter("Confirm")
		y.disabled, back.disabled = m.busy != "", m.busy != ""
		return []binding{y, hint("Left/Right", "Choose"), back, quit}
	case signInPrompt:
		if m.auth.cancel != nil {
			return []binding{special(tea.KeyEsc, "Esc", "Cancel sign-in")}
		}
		return []binding{enter("Continue with Google"), back, quit}
	case removePrompt:
		y := enter("Confirm")
		y.disabled = m.busy != ""
		return []binding{y, hint("Left/Right", "Choose"), special(tea.KeyEsc, "Esc", "Keep account")}
	case addForm, renameForm:
		label := "Continue"
		if m.panel == renameForm {
			label = "Save name"
		}
		commit := enter(label)
		commit.disabled = m.busy != ""
		return []binding{commit, back}
	case settingsPanel:
		save := enter("Save")
		save.disabled = m.busy != ""
		testAlert := action('t', "Test alert")
		testAlert.disabled = m.busy != ""
		return []binding{save, hint("Up/Down", "Select"), hint("Left/Right", "Change"), testAlert, special(tea.KeyF3, "F3", "About"), back}
	case aboutPanel:
		return []binding{back, hint("Up/Down", "Scroll"), quit}
	case actionsMenu:
		return []binding{enter("Run"), hint("Up/Down", "Select"), back}
	case shortcuts, overview:
		return []binding{back, quit}
	}
	if !m.ready() {
		items := []binding{action('r', "Recheck"), help, quit}
		if m.missingDependency() {
			items = append([]binding{enter("Set up")}, items...)
		}
		return items
	}
	if len(m.rows) == 0 && !m.watchOnly {
		return []binding{enter("Add account"), action('s', "Settings"), help, quit}
	}
	refresh := action('r', "Refresh")
	refresh.disabled = m.busy != ""
	items := []binding{refresh}
	if !m.watchOnly {
		row, selected := m.account()
		if selected && row.NeedsLogin {
			signIn := action('l', "Sign in")
			signIn.disabled = m.busy != ""
			items = append(items, signIn)
		}
		menu := action('m', "Actions")
		menu.disabled = m.busy != ""
		items = append(items, menu)
	}
	items = append(items, action('o', "Overview"), special(tea.KeyF4, "F4", "Analytics"))
	if !m.watchOnly {
		trayAction := action('t', "Tray")
		trayAction.disabled = m.busy != ""
		items = append(items, trayAction, action('s', "Settings"))
	}
	items = append(items, help, quit)
	return items
}
