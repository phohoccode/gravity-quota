package profiles

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"gravityquota/internal/alerts"
)

// ErrTrayRunning reports that another gq tray instance already owns this data directory.
var ErrTrayRunning = errors.New("GravityQuota tray is already running for this data directory")

// LockTray acquires an exclusive single-instance lock for gq tray under the private store.
func (s Store) LockTray(ctx context.Context) (func(), error) {
	if err := checkACL(s.Root, true, true); err != nil {
		return nil, err
	}
	lockCtx, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
	defer cancel()
	unlock, err := lockFile(lockCtx, filepath.Join(s.Root, "lock-tray"))
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, ErrTrayRunning
		}
		return nil, err
	}
	return unlock, nil
}

// EvaluateAlerts evaluates results against the shared private alert-state.json under a
// cross-process file lock so concurrent Dashboard and Tray processes never emit duplicates.
func (s Store) EvaluateAlerts(ctx context.Context, cfg alerts.Config, now time.Time, results []Result) ([]alerts.Event, error) {
	if len(results) == 0 {
		return nil, nil
	}
	if err := checkACL(s.Root, true, true); err != nil {
		return nil, err
	}
	unlock, err := lockFile(ctx, filepath.Join(s.Root, "lock-alerts"))
	if err != nil {
		return nil, err
	}
	defer unlock()

	path := filepath.Join(s.Root, "alert-state.json")
	state := alerts.NewState()
	if err := readPrivateJSON(path, &state); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	observations := make([]alerts.Profile, 0, len(results))
	for _, r := range results {
		p := alerts.Profile{
			ID:         r.ID,
			Name:       r.Name,
			NeedsLogin: r.NeedsLogin,
			HasData:    r.Snapshot != nil && !r.NeedsLogin,
		}
		if p.ID == "" {
			p.ID = r.Name
		}
		if r.Snapshot != nil {
			for _, g := range r.Snapshot.Groups {
				for _, b := range g.Buckets {
					p.Buckets = append(p.Buckets, alerts.Bucket{
						Group:    g.Name,
						Name:     b.Name,
						Fraction: b.Fraction,
						ResetAt:  b.Reset,
						Disabled: b.Disabled,
					})
				}
			}
		}
		observations = append(observations, p)
	}

	events := alerts.Evaluate(&state, cfg, now, observations)
	if err := writePrivateJSON(path, state); err != nil {
		return nil, err
	}
	return events, nil
}
