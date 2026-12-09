package profiles

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// MigrateFrom verifies every new profile before making the batch visible.
func (s Service) MigrateFrom(ctx context.Context, source Store, names []string) (err error) {
	from, to := strings.ToLower(source.Root), strings.ToLower(s.Root)
	if from == to || strings.HasPrefix(from, to+string(filepath.Separator)) || strings.HasPrefix(to, from+string(filepath.Separator)) {
		return errors.New("migration requires separate source and destination directories")
	}
	if err := validateMigrationNames(names); err != nil {
		return err
	}
	names = slices.Clone(names)
	slices.Sort(names)
	release, err := s.lockMigration(ctx)
	if err != nil {
		return err
	}
	defer release()
	if err := s.recoverMigration(ctx); err != nil {
		return err
	}

	// Sort roots and names so simultaneous migrations take the same locks in the same order.
	stores := []Store{source, s.Store}
	if from > to {
		stores[0], stores[1] = stores[1], stores[0]
	}
	for _, store := range stores {
		for _, name := range names {
			_, release, err := store.locked(ctx, name)
			if err != nil {
				return err
			}
			defer release()
		}
	}

	origin := fmt.Sprintf("%x", sha256.Sum256([]byte(from)))
	journal := migrationJournal{ID: rand.Text()}
	for _, name := range names {
		if err := source.checkPending(name); err != nil {
			return fmt.Errorf("source profile %s: %w", name, err)
		}
		original, _ := source.profile(name)
		destination, _ := s.Store.profile(name)
		stage, err := s.stageImport(ctx, original, destination, origin, journal.ID)
		if err != nil {
			return fmt.Errorf("profile %s: %w", name, err)
		}
		if stage.Path != "" {
			journal.Names = append(journal.Names, name)
			defer func() { err = errors.Join(err, stage.cleanup()) }()
		}
	}
	if len(journal.Names) == 0 {
		return nil
	}
	return s.publishMigration(ctx, journal)
}

func (s Service) stageImport(ctx context.Context, original, destination Profile, origin, batch string) (Profile, error) {
	if _, err := os.Lstat(destination.Path); err == nil {
		if err := destination.Check(); err != nil {
			return Profile{}, err
		}
		state, err := destination.Load()
		if err != nil {
			return Profile{}, err
		}
		if state.ImportedFrom == origin {
			_, err := destination.CheckSession()
			return Profile{}, err
		}
		return Profile{}, errors.New("destination profile already exists")
	} else if !errors.Is(err, os.ErrNotExist) {
		return Profile{}, err
	}

	if err := original.Check(); err != nil {
		return Profile{}, err
	}
	state, err := original.Load()
	if err != nil {
		return Profile{}, err
	}
	stamp, err := original.CheckSession()
	if err != nil {
		return Profile{}, err
	}
	if stamp != "" && state.Binding == "" {
		return Profile{}, errors.New("source session has no verified account binding; sign in at the source first")
	}

	stage, err := destination.stage("migrate")
	if err != nil {
		return Profile{}, err
	}
	imported := State{Binding: state.Binding, ImportedFrom: origin, MigrationID: batch}
	if err := s.verifyImport(ctx, original, stage, stamp, &imported); err != nil {
		return Profile{}, errors.Join(err, stage.cleanup())
	}
	return stage, nil
}

func (s Service) verifyImport(ctx context.Context, source, stage Profile, stamp string, state *State) error {
	if stamp == "" {
		return stage.Save(*state)
	}
	if err := copySession(source, stage); err != nil {
		return err
	}
	if current, err := source.CheckSession(); err != nil || current != stamp {
		return errors.Join(errors.New("source session changed during migration; retry"), err)
	}
	query, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	if _, err := s.fetch(query, stage, state, false); err != nil {
		return fmt.Errorf("verify copied session: %w", err)
	}
	return nil
}

// The caller holds the profile lock. A retry can clean up its own interrupted stage.
func (p Profile) stage(operation string) (Profile, error) {
	stage := Profile{Name: p.Name, Path: p.stagePath(operation)}
	err := createPrivateDir(stage.Path)
	if errors.Is(err, os.ErrExist) {
		if err := stage.Check(); err != nil {
			return Profile{}, err
		}
		if err := stage.cleanup(); err != nil {
			return Profile{}, err
		}
		err = createPrivateDir(stage.Path)
	}
	if err != nil {
		return Profile{}, err
	}
	return stage, stage.Check()
}

func (p Profile) stagePath(operation string) string {
	return filepath.Join(filepath.Dir(p.Path), "."+operation+"-"+p.Name)
}

func (p Profile) cleanup() error {
	if err := os.RemoveAll(p.Path); err != nil {
		return fmt.Errorf("clean up private staging directory: %w", err)
	}
	return nil
}

func (p Profile) ensureSessionDir() error {
	for _, dir := range []string{filepath.Dir(p.configDir()), p.configDir()} {
		if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
		if err := checkACL(dir, true, false); err != nil {
			return err
		}
	}
	return nil
}

// Copy the runtime's session as an opaque file. Destination permissions are inherited.
func copySession(source, destination Profile) error {
	if err := destination.ensureSessionDir(); err != nil {
		return err
	}
	in, err := openPrivateRead(source.sessionPath())
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(destination.sessionPath(), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	if copyErr == nil {
		copyErr = out.Sync()
	}
	return errors.Join(copyErr, out.Close())
}
