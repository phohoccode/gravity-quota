package profiles

import (
	"context"
)

// CachedResults reads only validated local state. It never starts the provider.
func (s Service) CachedResults(ctx context.Context, names []string) ([]Result, error) {
	rows := make([]Result, 0, len(names))
	for _, name := range names {
		row := Result{Name: name, Status: Unavailable}
		err := s.With(ctx, name, func(p Profile) error {
			state, err := p.Load()
			if err != nil {
				return err
			}
			row.ID, row.Failures = state.ID, state.Failures
			stamp, err := p.CheckSession()
			if err != nil {
				return err
			}
			row.NeedsLogin = stamp == "" || state.Binding == "" || (state.NeedsLogin && stamp == state.SessionStamp)
			if !row.NeedsLogin && stamp == state.SessionStamp && state.Snapshot != nil {
				row.Snapshot = state.Snapshot
				row.Status = Cached
				if s.now().Sub(state.Snapshot.FetchedAt) > s.TTL || state.LastError != "" {
					row.Status = Stale
				}
			}
			row.Error = state.LastError
			if !state.RetryAfter.IsZero() {
				t := state.RetryAfter
				row.RetryAfter = &t
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}
