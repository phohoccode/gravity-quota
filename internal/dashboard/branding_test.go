package dashboard

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"gravityquota/internal/buildinfo"
)

func TestBrandingResponsiveAndASCII(t *testing.T) {
	for _, ascii := range []bool{false, true} {
		for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 100, Height: 30}, {Width: 120, Height: 40}, {Width: 160, Height: 50}, {Width: 32, Height: 12}} {
			m := testManager()
			m.preferences.ASCII = ascii
			if ascii {
				m.renderer.SetColorProfile(termenv.Ascii)
			}
			m, _ = m.update(size)
			beforeRows := len(m.bindings())
			view := m.View()
			if len(strings.Split(view, "\n")) != size.Height {
				t.Fatal("height changed")
			}
			for _, line := range strings.Split(view, "\n") {
				if ansi.StringWidth(line) != size.Width {
					t.Fatal("branding overflow")
				}
			}
			if size.Width >= 80 && !strings.Contains(ansi.Strip(view), buildinfo.CopyrightNotice(ascii)) {
				t.Fatalf("missing copyright at %dx%d", size.Width, size.Height)
			}
			if beforeRows != len(m.bindings()) {
				t.Fatal("branding added footer actions")
			}
			if ascii && (strings.Contains(view, "©") || strings.Contains(view, "\x1b")) {
				t.Fatal("ASCII/no-color branding failed")
			}
		}
	}
}

func TestAboutPreservesDashboardAndDoesNotDispatch(t *testing.T) {
	m := testManager()
	m.syncSchedule()
	m.search.SetValue("profile-1")
	m.quotaOffset = 2
	originalRows := m.rows
	selected, search, offset := m.selected, m.search.Value(), m.quotaOffset
	model, cmd := m.Update(tea.KeyMsg{Type: tea.KeyF3})
	m = model.(manager)
	if m.panel != aboutPanel || cmd != nil || m.schedule.Active != 0 {
		t.Fatal("opening About dispatched work")
	}
	for range 30 {
		m, _ = m.key(tea.KeyMsg{Type: tea.KeyDown})
	}
	m.aboutOffset = 0
	if !strings.Contains(m.View(), "About "+buildinfo.ProductName) {
		t.Fatal("About not displayed")
	}
	model, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = model.(manager)
	if cmd != nil || m.panel != accounts || m.selected != selected || m.search.Value() != search || m.quotaOffset != offset || !reflect.DeepEqual(originalRows, m.rows) || m.schedule.Active != 0 {
		t.Fatal("About modified dashboard or dispatched refresh")
	}
	m.panel = settingsPanel
	model, _ = m.Update(tea.KeyMsg{Type: tea.KeyF3})
	m = model.(manager)
	model, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if model.(manager).panel != settingsPanel {
		t.Fatal("About did not return to Settings")
	}
}

func TestBrandingPreviewArtifacts(t *testing.T) {
	dir := os.Getenv("GQ_BRANDING_PREVIEW_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 100, Height: 30}, {Width: 120, Height: 40}, {Width: 160, Height: 50}} {
		m := testManager()
		m, _ = m.update(size)
		for _, view := range []string{"dashboard", "about"} {
			if view == "about" {
				m.panel = aboutPanel
			}
			name := fmt.Sprintf("%s-%dx%d", view, size.Width, size.Height)
			if err := os.WriteFile(filepath.Join(dir, name+".ansi"), []byte(m.View()), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, name+".txt"), []byte(ansi.Strip(m.View())), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestBrandingNoColorEnvironment(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	t.Setenv("CLICOLOR_FORCE", "")
	t.Setenv("FORCE_COLOR", "")
	m := testManager()
	output := termenv.NewOutput(io.Discard)
	m.renderer.SetColorProfile(output.EnvColorProfile())
	if strings.Contains(m.View(), "\x1b") {
		t.Fatal("NO_COLOR produced ANSI escapes")
	}
	m.panel = aboutPanel
	if strings.Contains(m.View(), "\x1b") {
		t.Fatal("NO_COLOR About produced ANSI escapes")
	}
}
