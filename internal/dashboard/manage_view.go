package dashboard

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"gravityquota/internal/agy"
	"gravityquota/internal/buildinfo"
	"gravityquota/internal/profiles"
)

func (m manager) palette() theme {
	settings := m.preferences
	if m.panel == settingsPanel {
		settings = m.draft
	}
	renderer := m.renderer
	if settings.Monochrome {
		renderer = m.monochrome
	}
	return newTheme(renderer, settings.ASCII || m.plainTerminal)
}

func (m manager) View() string {
	layout, t := m.layout(), m.palette()
	canvas := make([]string, layout.height)
	place := func(y int, line string) {
		if y >= 0 && y < len(canvas) {
			canvas[y] = line
		}
	}
	place(0, m.header(t, layout.width))
	if layout.statusY > 1 {
		place(1, t.border.Render(strings.Repeat(t.glyph("─", "-"), layout.width)))
	}
	if layout.statusY > 2 && m.ready() && m.panel != analyticsPanel {
		place(2, m.summary(t))
	}
	if m.panel == analyticsPanel {
		for i, line := range m.analyticsView(t, layout.body) {
			place(layout.body.y+i, line)
		}
	} else if m.panel == overview {
		body := m.overviewView(t, layout.body)
		for i, line := range body {
			place(layout.body.y+i, line)
		}
	} else if m.panel != accounts || !m.ready() || len(m.rows) == 0 {
		title, content := m.dialog(t)
		top, lines := centeredDialog(t, layout.body, title, content)
		for i, line := range lines {
			place(top+i, line)
		}
	} else {
		drawDashboard(m, t, layout, canvas)
	}
	status := m.status(t, layout.width-2)
	place(layout.statusY, t.strip.Render(pad(" "+status, layout.width)))
	for row, bindings := range layout.footer {
		var pieces []string
		for _, b := range bindings {
			if b.disabled {
				pieces = append(pieces, t.muted.Render(b.caption+" "+b.label))
			} else {
				pieces = append(pieces, t.key.Render(b.caption)+" "+t.text.Render(b.label))
			}
		}
		line := " " + strings.Join(pieces, "   ")
		if row == len(layout.footer)-1 && layout.width < 80 {
			brand := t.muted.Render(buildinfo.CopyrightNotice(t.ascii))
			if ansi.StringWidth(line)+ansi.StringWidth(brand)+3 <= layout.width {
				line = splitLine(line, brand+" ", layout.width, "...")
			}
		}
		place(layout.statusY+1+row, line)
	}
	for i, line := range canvas {
		canvas[i] = pad(line, layout.width)
	}
	return strings.Join(canvas, "\n")
}

func (m manager) header(t theme, width int) string {
	left := " " + t.logo.Render(" GQ ") + "  " + t.strong.Render(buildinfo.ProductName)
	left += " " + t.muted.Render("v"+buildinfo.Current().Version)
	if width >= 80 {
		left += "  " + t.muted.Render(buildinfo.CopyrightNotice(t.ascii))
	}
	var right string
	indicator := t.glyph("●", "*") + " "
	switch {
	case m.storageErr != nil:
		right = t.danger.Render(indicator + "Storage unavailable")
	case m.ready():
		right = t.success.Render(indicator + "Antigravity " + m.providerVersion)
		for _, row := range m.rows {
			if row.Status == profiles.Live && width >= 100 {
				right += "  " + t.secondary.Render("Connected")
				break
			}
		}
	case m.dependencyErr != nil:
		right = t.warning.Render(indicator + "Setup required")
	default:
		right = t.info.Render(indicator + "Checking setup")
	}
	return splitLine(left, right+" ", width, t.glyph("…", "..."))
}

func (m manager) summary(t theme) string {
	var active, signIn, low int
	for _, row := range m.rows {
		switch {
		case row.NeedsLogin:
			signIn++
		case row.Snapshot != nil:
			active++
		}
		if fraction, ok := lowestQuota(row); ok && fraction < .30 {
			low++
		}
	}
	var alertsBadge string
	switch {
	case !m.preferences.Alerts.Enabled:
		alertsBadge = t.muted.Render("Alerts off")
	case m.preferences.Alerts.IsMuted(m.now):
		alertsBadge = t.warning.Render("Alerts muted")
	default:
		alertsBadge = t.success.Render("Alerts on")
	}
	return fmt.Sprintf(" %s accounts    %s active    %s need sign-in    %s low quota    %s",
		t.strong.Render(fmt.Sprint(len(m.rows))), t.success.Render(fmt.Sprint(active)), t.warning.Render(fmt.Sprint(signIn)), t.warning.Render(fmt.Sprint(low)), alertsBadge)
}

func (m manager) status(t theme, width int) string {
	var left, right string
	row, selected := m.account()
	switch {
	case m.busy != "":
		left = t.info.Render(m.spinner.View() + "  " + m.busy + "...")
	case m.issue != "":
		left = t.danger.Render(m.issue)
	case m.notice != "":
		left = t.success.Render(m.notice)
	case m.storageErr != nil:
		left = t.danger.Render("Data folder unavailable")
	case m.dependencyErr != nil:
		left = t.warning.Render("Waiting for Antigravity")
	case m.searching:
		left = "Filter accounts by profile name"
	case selected && row.NeedsLogin:
		left = t.warning.Render("Google sign-in needed")
	case selected && row.Error != "":
		left = t.warning.Render("Last quota refresh did not complete")
	default:
		left = "Ready"
		if m.svc.History != nil {
			health := m.svc.History.Health()
			if health.State == "degraded" {
				left = t.warning.Render(fmt.Sprintf("History degraded (%d missed)", health.Missed))
			}
		}
	}
	if selected {
		dataStatus, style := m.rowStatus(t, row)
		right = style.Render(dataStatus)
		if row.Snapshot != nil {
			right += "  " + t.muted.Render(row.Snapshot.FetchedAt.Local().Format("15:04:05"))
		}
	}
	if width >= 98 && selected && m.schedule != nil && m.ready() && m.busy == "" {
		if right != "" {
			right += "  " + t.muted.Render(t.glyph("│", "|")) + "  "
		}
		if p := m.schedule.Profiles[resultID(row)]; p != nil && m.preferences.Mode != "manual" && !row.NeedsLogin {
			right += t.muted.Render("Next refresh " + p.NextRefreshAt.Local().Format("15:04:05"))
		}
	}
	return splitLine(left, right, width, t.glyph("…", "..."))
}

func drawDashboard(m manager, t theme, l screenLayout, canvas []string) {
	var sidebar []string
	if l.sidebar.width > 0 {
		title := fmt.Sprintf("Accounts  %d", len(m.rows))
		if m.searching || m.search.Value() != "" {
			title = fmt.Sprintf("Accounts  %d/%d", len(m.matching()), len(m.rows))
		}
		if !m.quotaFocus {
			title = t.glyph("◆ ", "* ") + title
		}
		sidebar = t.frame(title, m.sidebarRows(t, l.sidebar), l.sidebar.width, l.sidebar.height, !m.quotaFocus)
	}
	q := l.quota
	rows := m.quotaRows(t, l.quotaGrid)
	visible := q.contentHeight()
	start := min(m.quotaOffset, max(0, len(rows)-visible))
	title := "Quota"
	if len(rows) > visible && visible > 0 {
		title += fmt.Sprintf("  %d-%d/%d", start+1, min(len(rows), start+visible), len(rows))
	}
	if m.quotaFocus {
		title = t.glyph("◆ ", "* ") + title
	}
	quota := t.frame(title, rows[start:], q.width, q.height, m.quotaFocus || l.sidebar.width == 0)
	for i, line := range sidebar {
		canvas[l.sidebar.y+i] = line
	}
	for i, line := range quota {
		y := q.y + i
		canvas[y] = pad(canvas[y], q.x) + line
	}
}

func (m manager) sidebarAccounts(height int) []int {
	matches := m.matching()
	room := frameContentHeight(height)
	if m.searching || m.search.Value() != "" {
		room--
	}
	if room <= 0 {
		return nil
	}
	selected := max(0, slices.Index(matches, m.selected))
	start := min(max(0, selected-room+1), max(0, len(matches)-room))
	return matches[start:min(len(matches), start+room)]
}

func (m manager) sidebarRows(t theme, rect area) []string {
	width := rect.contentWidth()
	var result []string
	if m.searching {
		input := m.search
		input.Prompt = t.key.Render("/ ")
		input.TextStyle, input.PlaceholderStyle = t.text, t.muted
		input.Cursor.Style = t.brand
		result = append(result, input.View())
	} else if filter := m.search.Value(); filter != "" {
		result = append(result, t.muted.Render("/ "+filter))
	}
	visible := m.sidebarAccounts(rect.height)
	if len(visible) == 0 {
		return append(result, t.muted.Render("No matching accounts"))
	}
	for _, i := range visible {
		row := m.rows[i]
		label, style := m.rowStatus(t, row)
		if row.NeedsLogin {
			label, style = "Sign in", t.warning
		}
		if i == m.selected {
			line := splitLine(t.glyph("▌ ", "[*] ")+row.Name, label, width, t.glyph("…", "..."))
			result = append(result, t.selected.Render(line))
		} else {
			line := splitLine(t.glyph("  ", "    ")+t.text.Render(row.Name), style.Render(label), width, t.glyph("…", "..."))
			result = append(result, line)
		}
	}
	return result
}

func statusLabel(t theme, row profiles.Result) (string, lipgloss.Style) {
	switch {
	case row.NeedsLogin:
		return "Need Sign-in", t.warning
	case row.Error == agy.ErrRateLimited.Error():
		return "Rate Limited", t.warning
	case row.Status == profiles.Live:
		return "Live", t.success
	case row.Status == profiles.Cached:
		return "Cached", t.info
	case row.Status == profiles.Stale:
		return "Stale", t.warning
	case row.Status == profiles.Unavailable || row.NeedsLogin:
		return "Unavailable", t.danger
	default:
		return "Checking", t.muted
	}
}

func (m manager) missingDependency() bool {
	return m.storageErr == nil && errors.Is(m.dependencyErr, agy.ErrNotInstalled)
}

func centeredDialog(t theme, body area, title string, content []string) (int, []string) {
	width := min(body.width, 64)
	var wrapped []string
	for _, line := range content {
		wrapped = append(wrapped, strings.Split(ansi.Wrap(line, max(1, frameContentWidth(width)), ""), "\n")...)
	}
	height := min(body.height, len(wrapped)+4)
	top := body.y + max(0, (body.height-height)/2)
	content = append([]string{""}, wrapped...)
	lines := t.frame(title, content, width, height, true)
	margin := strings.Repeat(" ", max(0, (body.width-width)/2))
	for i := range lines {
		lines[i] = margin + lines[i]
	}
	return top, lines
}

func (m manager) dialog(t theme) (string, []string) {
	var heading string
	var body []string
	switch m.panel {
	case historyClearPrompt:
		heading = "Clear quota history"
		scope := "Selected account"
		if m.clearAllHistory {
			scope = "All accounts, including archived history"
		}
		body = []string{t.strong.Render(scope), "", t.warning.Render("Quota history will be deleted transactionally."), t.text.Render("Profiles and sign-in credentials are not changed."), t.muted.Render("Logical deletion is not secure forensic erasure."), "", t.muted.Render("A changes selected/all scope.")}
	case installPrompt:
		heading = "Install Antigravity"
		body = []string{t.strong.Render("Get the official CLI from Google"), "",
			t.text.Render("GravityQuota checks the download before installing it for your Windows account."), "",
			t.muted.Render("After installation, add an account to see its quota.")}
		if m.busy != "" {
			body = append(body, "", t.info.Render("Installation can take a few minutes."))
		}
	case addForm, renameForm:
		heading = "Add account"
		if m.panel == renameForm {
			heading = "Rename account"
		}
		input := m.input
		input.Prompt, input.TextStyle, input.PlaceholderStyle = t.key.Render(t.glyph("› ", "> ")), t.text, t.muted
		input.Cursor.Style = t.brand
		body = []string{t.strong.Render("Profile name"), input.View(), "", t.muted.Render("Use letters, numbers and hyphens.")}
		if m.panel == renameForm {
			body = append(body, t.muted.Render("Your Google session and quota stay linked."))
		}
	case signInPrompt:
		heading = "Google sign-in"
		body = []string{t.strong.Render("Sign in to " + m.target), ""}
		if m.auth.cancel != nil {
			body = append(body, t.info.Render(m.spinner.View()+" "+m.busy))
			if m.auth.phase == authenticating {
				body = append(body, t.text.Render("Choose your Google account in the browser to continue."))
			}
		} else {
			body = append(body, t.text.Render("Continue to sign in with Google in your browser."))
		}
	case removePrompt:
		heading = "Remove account"
		body = []string{t.strong.Render("Remove " + m.target + " from GravityQuota?"), "",
			t.danger.Render("This deletes its local sign-in and saved quota."),
			t.muted.Render("Your Google account stays active.")}
		choice := "Delete associated history"
		if m.retainHistory {
			choice = "Keep archived history"
		}
		body = append(body, "", t.text.Render("History: "+choice), t.muted.Render("H changes the history choice."))
	case settingsPanel:
		heading = "Settings"
		glyphs := "Automatic"
		if m.draft.ASCII {
			glyphs = "ASCII"
		}
		color := "Automatic"
		if m.draft.Monochrome {
			color = "Monochrome"
		}
		initial := "On"
		if m.draft.SkipInitial {
			initial = "Off"
		}
		settings := []string{"Automatic refresh    " + refreshModeLabel(m.draft.Mode), "Fixed interval       " + m.draft.Interval.String(), "Initial refresh      " + initial, "Terminal characters  " + glyphs, "Color mode           " + color}
		enabled := "Disabled"
		if m.draft.History.Enabled {
			enabled = "Enabled"
		}
		retention := fmt.Sprintf("%d days", m.draft.History.RetentionDays)
		if m.draft.History.RetentionDays == 0 {
			retention = "Unlimited (explicit choice)"
		}
		forecast := "Disabled"
		if m.draft.History.Forecast {
			forecast = "Enabled"
		}
		settings = append(settings,
			"History collection   "+enabled,
			"History retention    "+retention,
			"History default range "+m.draft.History.DefaultRange.String(),
			"Quota forecast       "+forecast,
			"Desktop alerts       "+m.draft.Alerts.StatusLabel(m.now),
			fmt.Sprintf("Low quota alert      %d%%", m.draft.Alerts.LowThreshold),
			"Quota reset alerts   "+boolLabel(m.draft.Alerts.NotifyReset),
			"Sign-in alerts       "+boolLabel(m.draft.Alerts.NotifyAuth),
		)
		maxVisible := len(settings)
		if m.height > 0 && m.height < 26 {
			maxVisible = max(5, m.height-13)
		}
		start := 0
		if len(settings) > maxVisible {
			start = max(0, min(m.settingIndex-maxVisible/2, len(settings)-maxVisible))
		}
		end := min(len(settings), start+maxVisible)
		for i := start; i < end; i++ {
			line := settings[i]
			if i == m.settingIndex {
				body = append(body, t.selected.Render(pad(t.glyph("▌ ", "> ")+line, 40)))
			} else {
				body = append(body, t.text.Render("  "+line))
			}
		}
		if len(settings) > maxVisible {
			body = append(body, t.muted.Render(fmt.Sprintf("  Showing %d-%d of %d (Up/Down)", start+1, end, len(settings))))
		}
		body = append(body, "", t.muted.Render("Automatic uses the best character set for your terminal."))
		if m.analytics.stats != nil {
			stats := m.analytics.stats
			body = append(body, t.muted.Render(fmt.Sprintf("History: %d observations; %.1f MB incl. WAL", stats.Observations, float64(stats.DatabaseBytes+stats.WALBytes)/(1<<20))))
		}
		body = append(body, t.muted.Render("T Test alert   F4 Analytics / Export   C Clear history"))
	case aboutPanel:
		heading = "About " + buildinfo.ProductName
		lines := m.aboutLines()
		start := min(m.aboutOffset, max(0, len(lines)-1))
		body = lines[start:]
	case actionsMenu:
		heading = "Actions"
		if row, ok := m.account(); ok {
			body = append(body, t.muted.Render("Selected account: "+row.Name), "")
		}
		for i, item := range m.actionItems() {
			line := fmt.Sprintf("%-8s %s", item.shortcut, item.label)
			if i == m.actionIndex {
				body = append(body, t.selected.Render(pad(t.glyph("▌ ", "> ")+line, 38)))
			} else {
				body = append(body, t.text.Render("  "+line))
			}
		}
	case shortcuts:
		heading = "Keyboard shortcuts"
		body = []string{"Up / Down      Select an account or scroll the focused pane",
			"Tab            Switch pane focus",
			"Page Up/Down   Scroll quota details",
			"/              Find an account",
			"O              Open all accounts overview",
			"R              Refresh selected account",
			"Shift+R        Refresh all accounts",
			"F3             About GravityQuota",
			"F4             Local quota history and analytics",
			"Q              Quit"}
		if !m.watchOnly {
			body = append(body, "M              Actions menu (Refresh All, Find, Add, Sign in, Rename, Remove)",
				"A / L          Add an account or sign in",
				"N / D          Rename or remove an account",
				"S              Settings (refresh, history, alerts)",
				"T              Minimize to Windows System Tray")
		}
	default:
		return m.landing(t)
	}
	if m.confirmation != nil && m.busy == "" && (m.panel == installPrompt || m.panel == removePrompt || m.panel == historyClearPrompt) {
		body = append(body, strings.Split(strings.TrimSpace(m.confirmation.View()), "\n")...)
	}
	if m.issue != "" {
		body = append(body, "", t.danger.Render(m.issue))
	}
	return heading, body
}

func (m manager) landing(t theme) (string, []string) {
	switch {
	case m.storageErr != nil:
		return "Data unavailable", []string{t.danger.Render("GravityQuota couldn't open its data folder."), "",
			t.text.Render("Check access to the folder, then press R to recheck.")}
	case m.missingDependency():
		return "Get started", []string{t.strong.Render("Set up Antigravity"), "",
			t.text.Render("Install the official CLI to sign in with Google and see your quota."), t.muted.Render("The setup takes care of the installation folder.")}
	case m.dependencyErr != nil:
		return "Antigravity unavailable", []string{t.danger.Render("GravityQuota couldn't start Antigravity."), "",
			t.text.Render("Open a working installation of Antigravity, then press R to recheck.")}
	case !m.ready():
		return "Starting GravityQuota", []string{t.text.Render("Opening your accounts and checking for Antigravity.")}
	case m.watchOnly:
		if m.busy != "" {
			return "Loading quota", []string{t.text.Render("Checking the selected accounts.")}
		}
		return "No accounts", []string{t.text.Render("Open GravityQuota to add an account.")}
	default:
		return "Your accounts", []string{t.strong.Render("Add your first account"), "",
			t.text.Render("Sign in with Google to see your remaining quota and when it resets.")}
	}
}

func boolLabel(v bool) string {
	if v {
		return "Enabled"
	}
	return "Disabled"
}
