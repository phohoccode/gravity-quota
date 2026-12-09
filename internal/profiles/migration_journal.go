package profiles

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

type migrationJournal struct {
	ID    string   `json:"id"`
	Names []string `json:"profiles"`
}

func (j migrationJournal) contains(name string) bool { return slices.Contains(j.Names, name) }

func (s Store) lockMigration(ctx context.Context) (func(), error) {
	if err := checkACL(s.Root, true, true); err != nil {
		return nil, err
	}
	return lockFile(ctx, filepath.Join(s.Root, ".migration.lock"))
}

func (s Store) migrationPath() string { return filepath.Join(s.Root, ".migration-pending.json") }

func (s Store) pendingMigration() (migrationJournal, error) {
	var journal migrationJournal
	if err := readPrivateJSON(s.migrationPath(), &journal); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return migrationJournal{}, nil
		}
		return migrationJournal{}, err
	}
	if journal.ID == "" || validateMigrationNames(journal.Names) != nil {
		return migrationJournal{}, errors.New("invalid migration journal")
	}
	return journal, nil
}

func (s Store) checkPending(name string) error {
	journal, err := s.pendingMigration()
	if err == nil && journal.contains(name) {
		return errors.New("profile belongs to an interrupted migration; retry gq migrate in this destination")
	}
	return err
}

func validateMigrationNames(names []string) error {
	if len(names) == 0 {
		return errors.New("at least one profile is required for migration")
	}
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		if !profileName.MatchString(name) {
			return errors.New("invalid migration profile name")
		}
		if seen[name] {
			return fmt.Errorf("profile %s was supplied more than once", name)
		}
		seen[name] = true
	}
	return nil
}

func (s Store) publishMigration(ctx context.Context, journal migrationJournal) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := writePrivateJSON(s.migrationPath(), journal); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, s.rollbackMigration(journal))
		}
	}()
	for _, name := range journal.Names {
		if err := ctx.Err(); err != nil {
			return err
		}
		profile, _ := s.profile(name)
		if err := movePrivatePath(profile.stagePath("migrate"), profile.Path, false); err != nil {
			return fmt.Errorf("publish profile %s: %w", name, err)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	committed := filepath.Join(s.Root, ".migration-committed.json")
	if err := movePrivatePath(s.migrationPath(), committed, true); err != nil {
		return fmt.Errorf("commit migration: %w", err)
	}
	_ = os.Remove(committed)
	return nil
}

func (s Store) recoverMigration(ctx context.Context) error {
	journal, err := s.pendingMigration()
	if err != nil || len(journal.Names) == 0 {
		return err
	}
	slices.Sort(journal.Names)
	for _, name := range journal.Names {
		_, release, err := s.locked(ctx, name)
		if err != nil {
			return err
		}
		defer release()
	}
	return s.rollbackMigration(journal)
}

func (s Store) rollbackMigration(journal migrationJournal) error {
	for _, name := range journal.Names {
		profile, _ := s.profile(name)
		if err := profile.Check(); !errors.Is(err, os.ErrNotExist) {
			if err != nil {
				return err
			}
			state, err := profile.Load()
			if err != nil {
				return err
			}
			if state.MigrationID == journal.ID {
				if err := profile.cleanup(); err != nil {
					return err
				}
			}
		}
		stage := Profile{Path: profile.stagePath("migrate")}
		if err := stage.Check(); !errors.Is(err, os.ErrNotExist) {
			if err != nil {
				return err
			}
			if err := stage.cleanup(); err != nil {
				return err
			}
		}
	}
	return os.Remove(s.migrationPath())
}
