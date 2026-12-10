package profiles

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"gravityquota/internal/history"
)

// HistoryPath uses the same private root and audited ACL helpers as profiles.
// All SQLite-created files inherit the protected data directory ACL.
func (s Store) HistoryPath(ctx context.Context) (string, func() error, error) {
	unlock, err := s.lockMigration(ctx)
	if err != nil {
		return "", nil, err
	}
	defer unlock()
	if err := checkACL(s.Root, true, true); err != nil {
		return "", nil, err
	}
	directory := filepath.Join(s.Root, "data")
	if err := checkACL(directory, true, true); errors.Is(err, os.ErrNotExist) {
		if err := createPrivateDir(directory); err != nil && !errors.Is(err, os.ErrExist) {
			return "", nil, err
		}
	} else if err != nil {
		return "", nil, err
	}
	guard := func() error {
		if err := checkACL(s.Root, true, true); err != nil {
			return err
		}
		if err := checkACL(directory, true, true); err != nil {
			return err
		}
		for _, name := range []string{"history.db", "history.db-wal", "history.db-shm", "history.db-journal"} {
			if err := checkACL(filepath.Join(directory, name), false, false); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
		return nil
	}
	if err := guard(); err != nil {
		return "", nil, err
	}
	return filepath.Join(directory, "history.db"), guard, nil
}
func (s Store) HistoryManager(config history.Config, providerVersion string) *history.Manager {
	return history.NewManager(config, history.ManagerOptions{
		ProviderVersion: providerVersion,
		Open: func(ctx context.Context) (*history.Store, error) {
			path, guard, err := s.HistoryPath(ctx)
			if err != nil {
				return nil, err
			}
			return history.Open(ctx, path, history.Options{Guard: guard})
		},
		Exists: func() bool { _, err := os.Lstat(filepath.Join(s.Root, "data", "history.db")); return err == nil },
		Current: func(ctx context.Context, o history.Observation, persist func(history.Observation) error) error {
			// Re-read the shared preference before each commit. Another process can
			// disable collection without waiting for this TUI to restart.
			preferences, err := s.LoadDashboardSettings(ctx)
			if err != nil {
				return err
			}
			if !preferences.History.Enabled {
				return history.ErrDisabled
			}
			matchedID := false
			try := func(name string) error {
				return s.With(ctx, name, func(p Profile) error {
					state, err := p.Load()
					if err != nil {
						return err
					}
					matchedID = state.ID == o.ProfileID
					if state.ID != o.ProfileID || state.HistoryGeneration != o.Generation || state.NeedsLogin || state.Binding == "" {
						return history.ErrObsolete
					}
					stamp, err := p.CheckSession()
					if err != nil {
						return err
					}
					if stamp == "" || stamp != state.SessionStamp {
						return history.ErrObsolete
					}
					o.ProfileName = p.Name
					return persist(o)
				})
			}
			if err := try(o.ProfileName); matchedID || err == nil {
				return err
			}
			// A rename can happen between enqueue and commit. Find the same stable ID;
			// the current profile lock remains held through the transactional write.
			names, err := s.List(ctx)
			if err != nil {
				return err
			}
			for _, name := range names {
				if name == o.ProfileName {
					continue
				}
				matched := false
				err := s.With(ctx, name, func(p Profile) error {
					state, err := p.Load()
					if err != nil {
						return err
					}
					matched = state.ID == o.ProfileID
					return nil
				})
				if err != nil {
					return err
				}
				if matched {
					return try(name)
				}
			}
			return history.ErrObsolete
		},
	})
}
func (s Service) CloseHistory() error {
	if s.History == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.History.Close(ctx)
}

func (s Service) Rename(ctx context.Context, oldName, newName string) error {
	if err := s.Store.Rename(ctx, oldName, newName); err != nil {
		return err
	}
	if s.History == nil {
		return nil
	}
	var id string
	if err := s.With(ctx, newName, func(p Profile) error {
		state, err := p.Load()
		if err != nil {
			return err
		}
		id = state.ID
		return nil
	}); err != nil {
		return err
	}
	// Never acquire the database writer while holding a profile lock.
	if err := s.History.Lifecycle(ctx, id, newName, false, false); err != nil {
		return errors.New("profile renamed; history label update failed")
	}
	return nil
}
func (s Service) Remove(ctx context.Context, name string) error {
	return s.RemoveWithHistory(ctx, name, false)
}
func (s Service) RemoveWithHistory(ctx context.Context, name string, retain bool) error {
	var id string
	if s.History != nil {
		if err := s.With(ctx, name, func(p Profile) error {
			state, err := p.Load()
			if err != nil {
				return err
			}
			id = state.ID
			return nil
		}); err != nil {
			return err
		}
		if err := s.History.Lifecycle(ctx, id, name, true, retain); err != nil {
			return errors.New("history could not be removed/archived; profile and credentials were retained")
		}
	}
	if err := s.Store.removeID(ctx, name, id); err != nil {
		if s.History != nil {
			return errors.Join(errors.New("history was removed/archived; profile removal did not complete"), err)
		}
		return err
	}
	return nil
}
