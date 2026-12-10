package dashboard

import (
	"context"
	"fmt"
	"io"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"gravityquota/internal/history"
)

type historyStatsLoaded struct {
	stats history.Statistics
	err   error
}
type historyExported struct {
	path string
	err  error
}

func (m manager) loadHistoryStats() tea.Cmd {
	if m.svc.History == nil {
		return nil
	}
	return func() tea.Msg {
		parent := m.ctx
		if parent == nil {
			parent = context.Background()
		}
		ctx, cancel := context.WithTimeout(parent, 5*time.Second)
		defer cancel()
		repo, err := m.svc.History.Repository(ctx)
		if err != nil {
			return historyStatsLoaded{err: err}
		}
		stats, err := repo.Stats(ctx)
		return historyStatsLoaded{stats, err}
	}
}
func (m manager) clearHistory() tea.Cmd {
	if m.analytics.cancel != nil {
		m.analytics.cancel()
	}
	return func() tea.Msg {
		if m.svc.History == nil {
			return historyCleared{err: fmt.Errorf("history unavailable")}
		}
		parent := m.ctx
		if parent == nil {
			parent = context.Background()
		}
		ctx, cancel := context.WithTimeout(parent, 10*time.Second)
		defer cancel()
		id := m.analytics.profileID
		if m.clearAllHistory {
			id = ""
		} else if id == "" {
			return historyCleared{err: fmt.Errorf("select an account or explicitly choose all history")}
		}
		return historyCleared{err: m.svc.History.Clear(ctx, id)}
	}
}
func (m manager) exportSelectedHistory() tea.Cmd {
	if len(m.analytics.reports) == 0 || m.svc.History == nil {
		return nil
	}
	report := m.analytics.reports[0]
	return func() tea.Msg {
		parent := m.ctx
		if parent == nil {
			parent = context.Background()
		}
		ctx, cancel := context.WithTimeout(parent, 30*time.Second)
		defer cancel()
		repo, err := m.svc.History.Repository(ctx)
		if err != nil {
			return historyExported{err: err}
		}
		filter := history.Filter{ProfileID: report.ProfileID, GroupID: report.GroupID, BucketID: report.BucketID, From: report.From, Until: report.Until}
		name := "history-" + time.Now().UTC().Format("20060102-150405.000000000") + ".csv"
		path, err := m.svc.Store.ExportFile(ctx, name, false, func(w io.Writer) error { return history.Export(ctx, repo, filter, "csv", w) })
		return historyExported{path, err}
	}
}
