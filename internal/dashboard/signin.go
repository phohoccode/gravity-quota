package dashboard

import (
	"context"
	"errors"
	"slices"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"gravityquota/internal/agy"
	"gravityquota/internal/profiles"
)

type authPhase uint8

const (
	authIdle authPhase = iota
	authenticating
	verifying
	refreshing
	authSuccess
	authCancelled
	authTimeout
	authFailed
)

type authentication struct {
	phase  authPhase
	ctx    context.Context
	cancel context.CancelFunc
	events <-chan signInEvent
	focus  func()
}

type signInEvent struct {
	phase  authPhase
	result profiles.Result
	err    error
}

func (m manager) startSignIn() (manager, tea.Cmd) {
	if m.schedule != nil {
		for _, p := range m.schedule.Profiles {
			if p.Name == m.target {
				p.Generation++
				if p.Cancel != nil {
					p.Cancel()
				}
				p.InProgress = false
				p.Pending = -1
			}
		}
	}
	ctx, cancel := context.WithTimeout(m.ctx, 10*time.Minute)
	events := make(chan signInEvent, 3)
	m.auth = authentication{phase: authenticating, ctx: ctx, cancel: cancel, events: events, focus: captureTerminalFocus()}
	m.busy, m.issue, m.notice = "Waiting for Google sign-in", "", ""
	run := func() tea.Msg {
		m.jobs.Lock()
		defer m.jobs.Unlock()
		result, err := m.svc.SignIn(ctx, m.target, func(phase profiles.SignInPhase) {
			next := verifying
			if phase == profiles.RefreshingQuota {
				next = refreshing
			}
			events <- signInEvent{phase: next}
		})
		events <- signInEvent{phase: authOutcome(err), result: result, err: err}
		return nil
	}
	return m, tea.Batch(run, m.awaitSignInEvent())
}

func (m manager) awaitSignInEvent() tea.Cmd {
	return func() tea.Msg { return <-m.auth.events }
}

func (m manager) updateSignIn(event signInEvent) (manager, tea.Cmd) {
	switch event.phase {
	case verifying, refreshing:
		m.auth.phase = event.phase
		if m.auth.ctx.Err() == nil {
			m.busy = "Verifying Google account"
			if event.phase == refreshing {
				m.busy = "Fetching live quota"
			}
		}
		return m, m.awaitSignInEvent()
	}
	m.auth.cancel()
	focus := m.auth.focus
	m.auth = authentication{phase: event.phase}
	m.panel, m.busy = accounts, ""
	var restore tea.Cmd
	if focus != nil {
		restore = func() tea.Msg { focus(); return nil }
	}
	if event.err != nil {
		m.issue = signInMessage(event.phase, event.err)
		return m, restore
	}
	result := event.result
	if m.schedule != nil {
		for _, p := range m.schedule.Profiles {
			if p.Name == result.Name {
				p.Result = result
				p.LastAttemptAt = m.now
				p.NextRefreshAt = m.now.Add(p.Interval)
			}
		}
	}
	m.rows = slices.Clone(m.rows)
	for i := range m.rows {
		if m.rows[i].Name == result.Name {
			m.rows[i] = result
			break
		}
	}
	m.search.SetValue("")
	m.selectName(result.Name)
	m.quotaFocus, m.quotaOffset = false, 0
	m.notice = "Signed in to " + result.Name + "."
	if result.Error != "" {
		m.notice = "Signed in to " + result.Name + ". Quota refresh failed."
	}
	return m, restore
}

func authOutcome(err error) authPhase {
	switch {
	case err == nil:
		return authSuccess
	case errors.Is(err, context.Canceled):
		return authCancelled
	case errors.Is(err, context.DeadlineExceeded):
		return authTimeout
	default:
		return authFailed
	}
}

func signInMessage(phase authPhase, err error) string {
	switch {
	case phase == authCancelled:
		return "Sign-in cancelled. Press L to try again."
	case phase == authTimeout:
		return "Sign-in timed out. Press L to try again."
	case errors.Is(err, profiles.ErrAccountChanged):
		return "Google account does not match this profile. Press L to try again."
	case errors.Is(err, agy.ErrLoginUnsupported):
		return "Browser sign-in is unavailable. Update Antigravity and try again."
	case errors.Is(err, agy.ErrLoginProcess):
		return "Antigravity closed during sign-in. Press L to try again."
	case errors.Is(err, agy.ErrNetwork):
		return "Google sign-in could not connect. Check your network and try again."
	case errors.Is(err, agy.ErrIsolation):
		return "The Google session could not be verified. Press L to try again."
	default:
		return "Google sign-in was not completed. Press L to try again."
	}
}
