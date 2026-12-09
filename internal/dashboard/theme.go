package dashboard

import (
	"os"
	"runtime"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

const (
	mochaBackground = "#1e1e2e"
	mochaSurface    = "#313244"
	mochaHover      = "#45475a"
	mochaBorder     = "#585b70"
	mochaText       = "#cdd6f4"
	mochaSecondary  = "#bac2de"
	mochaMuted      = "#9399b2"
	mochaBrand      = "#cba6f7"
	mochaSuccess    = "#a6e3a1"
	mochaWarning    = "#f9e2af"
	mochaError      = "#f38ba8"
	mochaInfo       = "#89b4fa"
)

type theme struct {
	text, strong, brand, success, warning, danger, info, muted, secondary lipgloss.Style
	border, selected, logo, key, strip                                    lipgloss.Style
	ascii                                                                 bool
	profile                                                               termenv.Profile
}

func newTheme(r *lipgloss.Renderer, ascii bool) theme {
	color := func(rgb, ansi256, ansi16 string) lipgloss.CompleteColor {
		return lipgloss.CompleteColor{TrueColor: rgb, ANSI256: ansi256, ANSI: ansi16}
	}
	base := color(mochaBackground, "235", "0")
	surface := color(mochaSurface, "237", "8")
	text := color(mochaText, "189", "15")
	brand := color(mochaBrand, "183", "13")
	foreground := func(c lipgloss.CompleteColor) lipgloss.Style { return r.NewStyle().Foreground(c) }
	plain := foreground(text)
	return theme{
		text: plain, strong: plain.Bold(true), brand: foreground(brand).Bold(true),
		success: foreground(color(mochaSuccess, "151", "10")), warning: foreground(color(mochaWarning, "223", "11")),
		danger: foreground(color(mochaError, "211", "9")), info: foreground(color(mochaInfo, "111", "12")),
		muted: foreground(color(mochaMuted, "103", "7")), border: foreground(color(mochaBorder, "60", "8")),
		secondary: foreground(color(mochaSecondary, "146", "7")),
		selected:  plain.Background(surface).Bold(true), logo: foreground(base).Background(brand).Bold(true),
		key: foreground(brand).Background(surface).Bold(true), strip: plain.Background(base), ascii: ascii, profile: r.ColorProfile(),
	}
}

func (t theme) confirmation() *huh.Theme {
	styled := huh.ThemeBase()
	styled.Focused.FocusedButton = t.logo.Padding(0, 1).MarginRight(1).Underline(true)
	styled.Focused.BlurredButton = t.secondary.Background(lipgloss.Color(mochaHover)).Padding(0, 1).MarginRight(1)
	styled.Focused.Title = t.strong
	styled.Focused.Description = t.secondary
	return styled
}

func asciiTerminal() bool {
	// Windows Terminal supports Unicode independently of the inherited TERM value.
	if runtime.GOOS == "windows" && os.Getenv("WT_SESSION") != "" {
		return false
	}
	if strings.EqualFold(os.Getenv("TERM"), "dumb") {
		return true
	}
	if runtime.GOOS != "windows" {
		for _, key := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
			if locale := os.Getenv(key); locale != "" {
				return locale == "C" || locale == "POSIX"
			}
		}
	}
	return false
}

func (t theme) glyph(unicode, ascii string) string {
	if t.ascii {
		return ascii
	}
	return unicode
}

func frameContentWidth(width int) int   { return max(0, width-4) }
func frameContentHeight(height int) int { return max(0, height-2) }

func fit(s string, width int, tail string) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(s) <= width {
		return s
	}
	if ansi.StringWidth(tail) >= width {
		tail = ""
	}
	return ansi.Truncate(s, width, tail)
}

func pad(s string, width int) string {
	cells := ansi.StringWidth(s)
	if cells > width {
		s = fit(s, width, "")
		cells = ansi.StringWidth(s)
	}
	return s + strings.Repeat(" ", max(0, width-cells))
}

func splitLine(left, right string, width int, tail string) string {
	if right == "" || ansi.StringWidth(right)+4 > width {
		return pad(fit(left, width, tail), width)
	}
	room := width - ansi.StringWidth(right) - 2
	return pad(fit(left, room, tail), room) + "  " + right
}

func (t theme) frame(title string, lines []string, width, height int, focused bool) []string {
	if width < 5 || height < 3 {
		return nil
	}
	horizontal := t.glyph("─", "-")
	vertical := t.border.Render(t.glyph("│", "|"))
	contentWidth := frameContentWidth(width)
	lineColor := t.border
	if focused {
		lineColor = t.brand
	}
	label := fit(" "+title+" ", contentWidth, t.glyph("…", "..."))
	linesOut := make([]string, 0, height)
	linesOut = append(linesOut, lineColor.Render(t.glyph("╭", "+")+horizontal)+t.strong.Render(label)+
		lineColor.Render(strings.Repeat(horizontal, width-3-ansi.StringWidth(label))+t.glyph("╮", "+")))
	for i := range frameContentHeight(height) {
		line := ""
		if i < len(lines) {
			line = fit(lines[i], contentWidth, t.glyph("…", "..."))
		}
		linesOut = append(linesOut, vertical+" "+pad(line, contentWidth)+" "+vertical)
	}
	return append(linesOut, t.border.Render(t.glyph("╰", "+")+strings.Repeat(horizontal, width-2)+t.glyph("╯", "+")))
}
